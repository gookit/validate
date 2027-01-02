package validate

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/gookit/goutil/maputil"
	"github.com/gookit/goutil/reflects"
	"github.com/gookit/goutil/strutil"
	"github.com/gookit/validate/v2/internal/reflectx"
)

const (
	// from user setting, unmarshal JSON
	sourceMap uint8 = iota + 1
	// from URL.Values, PostForm. contains Files data
	sourceForm
	// from user setting
	sourceStruct
)

// 0: top level field
// 1: field at anonymous struct
// 2: field at non-anonymous struct
const (
	fieldAtTopStruct int8 = iota
	fieldAtAnonymous
	fieldAtSubStruct
)

// data (Un)marshal func
var (
	Marshal   MarshalFunc   = json.Marshal
	Unmarshal UnmarshalFunc = json.Unmarshal
)

type (
	// MarshalFunc define
	MarshalFunc func(v any) ([]byte, error)
	// UnmarshalFunc define
	UnmarshalFunc func(data []byte, ptr any) error
)

// DataFace data source interface definition
//
// Current has three data source:
//   - map
//   - form
//   - struct
type DataFace interface {
	Type() uint8
	Src() any
	Get(key string) (val any, exist bool)
	// TryGet value by key.
	// if source data is struct, will return zero check
	TryGet(key string) (val any, exist, zero bool)
	Set(field string, val any) (any, error)
	// Create validation instance create func
	Create(err ...error) *Validation
	Validation(err ...error) *Validation
}

/*************************************************************
 * Map Data
 *************************************************************/

// MapData definition
type MapData struct {
	// Map the source map data
	Map map[string]any
	// from reflect Map
	value reflect.Value
	// bodyJSON from the original JSON bytes/string.
	// available for FromJSONBytes(), FormJSON().
	bodyJSON []byte
	// TODO map field value cache by key path
	// cache map[string]any
}

/*************************************************************
 * Map data operate
 *************************************************************/

// Src get
func (d *MapData) Src() any { return d.Map }

// Type get
func (d *MapData) Type() uint8 { return sourceMap }

// Set value by key
func (d *MapData) Set(field string, val any) (any, error) {
	d.Map[field] = val
	return val, nil
}

// Get value by key. support get value by path.
func (d *MapData) Get(field string) (any, bool) {
	// if fv, ok := d.fields[field]; ok {
	// 	return fv, true
	// }
	return maputil.GetByPath(field, d.Map)
}

// TryGet value by key
func (d *MapData) TryGet(field string) (val any, exist, zero bool) {
	val, exist = maputil.GetByPath(field, d.Map)
	return
}

// Create a Validation from data
func (d *MapData) Create(err ...error) *Validation { return d.Validation(err...) }

// Validation creates from data
func (d *MapData) Validation(err ...error) *Validation {
	if len(err) > 0 {
		return NewValidation(d).WithError(err[0])
	}
	return NewValidation(d)
}

// BindJSON binds v to the JSON data in the request body.
// It calls json.Unmarshal and sets the value of v.
func (d *MapData) BindJSON(ptr any) error {
	if len(d.bodyJSON) == 0 {
		return nil
	}
	return Unmarshal(d.bodyJSON, ptr)
}

/*************************************************************
 * Struct Data
 *************************************************************/

// ConfigValidationFace definition. you can do something on create Validation.
type ConfigValidationFace interface {
	ConfigValidation(v *Validation)
}

// FieldTranslatorFace definition. you can custom field translates.
// Usage:
//
//	type User struct {
//		Name string `json:"name" validate:"required|minLen:5"`
//	}
//
//	func (u *User) Translates() map[string]string {
//		return MS{
//			"Name": "Username",
//		}
//	}
type FieldTranslatorFace interface {
	Translates() map[string]string
}

// CustomMessagesFace definition. you can custom validator error messages.
// Usage:
//
//	type User struct {
//		Name string `json:"name" validate:"required|minLen:5"`
//	}
//
//	func (u *User) Messages() map[string]string {
//		return MS{
//			"Name.required": "oh! Username is required",
//		}
//	}
type CustomMessagesFace interface {
	Messages() map[string]string
}

// StructData definition.
//
// more struct tags define please see GlobalOption
type StructData struct {
	// source struct data, from user setting
	src any
	// max depth for parse sub-struct. TODO WIP ...
	// depth int

	// reflect.Value of the source struct
	value reflect.Value
	// reflect.Type of the source struct
	valueTyp reflect.Type
	// cached type-level metadata (field index/tags/Implements). Built once per
	// type via getTypeMeta; nil only when FromStruct failed (invalid data).
	meta *typeMeta
	// field names in the src struct
	// 0:common field 1:anonymous field 2:nonAnonymous field
	fieldNames map[string]int8
	// cache field reflect value info. key is path. eg: top.sub
	fieldValues map[string]reflect.Value
	// FilterTag name in the struct tags.
	//
	// see GlobalOption.FilterTag
	FilterTag string
	// ValidateTag name in the struct tags.
	//
	// see GlobalOption.ValidateTag
	ValidateTag string
}

// StructOption definition
// type StructOption struct {
// 	// ValidateTag in the struct tags.
// 	ValidateTag string
// 	// MethodName  string
// }

var (
	cmFaceType = reflect.TypeOf(new(CustomMessagesFace)).Elem()
	ftFaceType = reflect.TypeOf(new(FieldTranslatorFace)).Elem()
	cvFaceType = reflect.TypeOf(new(ConfigValidationFace)).Elem()
	timeType   = reflect.TypeOf(time.Time{})
)

// Src get
func (d *StructData) Src() any { return d.src }

// Type get
func (d *StructData) Type() uint8 { return sourceStruct }

// reset unbinds the source object and clears the per-source caches, KEEPING any
// already-allocated maps (fieldNames/fieldValues) for reuse. Used by the pooled
// path: resetForReuse() calls it when a pooled instance is recycled (so the pool
// does not pin the last validated struct), and fromStruct() calls it before
// refilling. Safe on a fresh zero-value d (clear of a nil map is a no-op).
func (d *StructData) reset() {
	d.src = nil
	d.value = reflect.Value{}
	d.valueTyp = nil
	d.meta = nil
	d.ValidateTag = ""
	d.FilterTag = ""
	clear(d.fieldNames)
	clear(d.fieldValues)
}

// Validation creates a Validation from the StructData
func (d *StructData) Validation(err ...error) *Validation { return d.Create(err...) }

// Create from the StructData
//
//nolint:forcetypeassert
func (d *StructData) Create(err ...error) *Validation {
	return d.createInto(NewValidation(d), err...)
}

// createInto assembles the StructData rules/config onto the GIVEN Validation
// instance (which must already have v.data == d). Split out from Create so the
// opt-in Factory can assemble onto a pooled instance, while the default path
// (Create -> NewValidation) stays byte-for-byte identical.
//
//nolint:forcetypeassert
func (d *StructData) createInto(v *Validation, err ...error) *Validation {
	if len(err) > 0 && err[0] != nil {
		return v.WithError(err[0])
	}

	// collect field filter/validate rules from struct tags.
	// For STATIC types (rule set is value-independent) reuse a cached, pre-built
	// template snapshot and clone it into v (zero reflect over the value tree).
	// DYNAMIC types (ptr-to-struct / slice·map-of-struct, whose element paths
	// depend on the concrete value) keep the original per-value parse path.
	if d.meta != nil && d.meta.isStatic {
		d.instantiateStatic(v)
	} else {
		d.parseRulesFromTag(v)
	}

	// reuse one-shot Implements results from cached type meta (avoids three
	// per-instance reflect Implements calls). Fall back to live checks if meta
	// is absent (e.g. a manually-built StructData).
	implConfig, implTranslates, implMessages := d.implFaces()

	// has custom config func
	if implConfig {
		fv := d.value.MethodByName("ConfigValidation")
		fv.Call([]reflect.Value{reflect.ValueOf(v)})
	}

	// collect custom field translates config
	if implTranslates {
		fv := d.value.MethodByName("Translates")
		vs := fv.Call(nil)
		v.WithTranslates(vs[0].Interface().(map[string]string))
	}

	// collect custom error messages config
	if implMessages {
		fv := d.value.MethodByName("Messages")
		vs := fv.Call(nil)
		v.WithMessages(vs[0].Interface().(map[string]string))
	}

	// for struct, default update source value
	v.UpdateSource = true
	return v
}

// implFaces returns the one-shot optional-interface implements results. Uses
// the cached type meta when available; otherwise falls back to live checks on
// valueTyp (kept identical to the original per-instance behavior).
func (d *StructData) implFaces() (implConfig, implTranslates, implMessages bool) {
	if d.meta != nil {
		return d.meta.implConfig, d.meta.implTranslates, d.meta.implMessages
	}
	return d.valueTyp.Implements(cvFaceType),
		d.valueTyp.Implements(ftFaceType),
		d.valueTyp.Implements(cmFaceType)
}

// topFieldMeta returns the cached meta for a top-level field that can be safely
// accessed via reflect.Value.FieldByIndex. It returns nil (caller falls back to
// FieldByName) when: meta is absent, the field is unknown, it is not a direct
// top-level field (multi-segment Index), or it is unexported — FieldByIndex
// panics on unexported fields while FieldByName handles them.
func (d *StructData) topFieldMeta(field string) *fieldMeta {
	if d.meta == nil {
		return nil
	}
	fm, ok := d.meta.byName[field]
	if !ok || len(fm.Index) != 1 {
		return nil
	}
	if c := fm.Name[0]; c >= 'a' && c <= 'z' {
		return nil
	}
	return fm
}

/*
 **************************************************************
 * Struct data operate
 **************************************************************
 */

// Get value by field name. support get sub-value by path.
func (d *StructData) Get(field string) (val any, exist bool) {
	val, exist, _ = d.TryGet(field)
	return
}

// ensureFieldValues lazily allocates the field-value cache. Like the other
// lazy maps, callers must invoke this before any write; reads stay nil-safe.
func (d *StructData) ensureFieldValues() {
	if d.fieldValues == nil {
		d.fieldValues = make(map[string]reflect.Value)
	}
}

// TryGet value by field name. support get sub-value by path.
//
// Delegates the whole resolve logic to tryGetRV (single source of truth) and
// only boxes the resolved reflect.Value via Interface() when the field exists.
// exist=true already implies CanInterface() (tryGetRV returns exist=true only
// in that case), so fv.Interface() below is always safe.
func (d *StructData) TryGet(field string) (val any, exist, zero bool) {
	fv, exist, zero := d.tryGetRV(field)
	if !exist {
		return nil, false, false
	}
	return fv.Interface(), true, zero
}

// findFieldFold returns the struct field name that matches name ignoring case, so a rule or
// a getter can use "md5" for the field MD5. The first declared field wins. Only the first
// segment of a path is matched, the rest is kept as-is.
func (d *StructData) findFieldFold(name string) (string, bool) {
	if d.valueTyp == nil || d.valueTyp.Kind() != reflect.Struct {
		return "", false
	}

	first, rest, hasRest := strings.Cut(name, ".")
	for i := 0; i < d.valueTyp.NumField(); i++ {
		sf := d.valueTyp.Field(i)
		// An unexported field is never readable, so it must not shadow a promoted
		// exported field that matches the name ignoring case (#360).
		if !sf.IsExported() {
			continue
		}
		fName := sf.Name
		if fName == "" || !strings.EqualFold(fName, first) {
			continue
		}
		if hasRest {
			return fName + "." + rest, true
		}
		return fName, true
	}
	return "", false
}

// tryGetRV resolves a field value by name (supports sub-path) and returns the
// underlying reflect.Value WITHOUT boxing via Interface(). It is the value
// resolve primitive shared by TryGet: same exist/zero semantics, the only
// difference is that the caller decides whether/when to box.
//
// On hit: exist=true, zero=fv.IsZero(). On any early return (field missing /
// type mismatch / nil pointer / invalid / !CanInterface): fv is the zero
// reflect.Value, exist=false, zero=false.
func (d *StructData) tryGetRV(field string) (fv reflect.Value, exist, zero bool) {
	// Only uppercase if the field is not already registered with its original casing.
	// This allows private/unexported embedded struct fields to be accessed correctly
	// when ValidatePrivateFields is enabled (e.g., "foo.Field1" must not become "Foo.Field1").
	if _, ok := d.fieldNames[field]; !ok {
		field = strutil.UpperFirst(field)
		if _, ok := d.fieldNames[field]; !ok {
			// UpperFirst only fixes the first letter, so a name of an acronym-style field
			// ("md5" for MD5, "url" for URL) still misses. Fall back to a case-insensitive
			// match over the struct fields (#347).
			if realName, found := d.findFieldFold(field); found {
				field = realName
			}
		}
	}
	// read from cache. only populated by Set() (e.g. default-value / filter
	// writes), so a later read here reflects the updated field value. tryGetRV
	// itself no longer caches — see the note at the resolve-and-return below.
	if fv, ok := d.fieldValues[field]; ok {
		return fv, true, fv.IsZero()
	}

	// var isPtr bool
	// want to get sub struct field.
	if strings.IndexByte(field, '.') > 0 {
		fieldNodes := strings.Split(field, ".")
		topLevelField, ok := d.valueTyp.FieldByName(fieldNodes[0])
		if !ok {
			return
		}

		kind := removeTypePtr(topLevelField.Type).Kind()
		if kind != reflect.Struct && kind != reflect.Array && kind != reflect.Slice && kind != reflect.Map {
			return
		}

		fv = reflectx.RemoveValuePtr(d.value.FieldByName(fieldNodes[0]))
		if !fv.IsValid() {
			return
		}

		fieldNodes = fieldNodes[1:]
		// lastIndex := len(fieldNodes) - 1

		// last key is wildcard, return all sub-value
		if len(fieldNodes) == 1 && fieldNodes[0] == maputil.Wildcard {
			return fv, true, fv.IsZero()
		}

		kind = fv.Type().Kind()
		lastIdx := len(fieldNodes) - 1
		for i, fieldNode := range fieldNodes {
			// fieldNode = strings.ReplaceAll(fieldNode, "\"", "") // for strings as keys
			switch kind {
			case reflect.Array, reflect.Slice:
				index, err := strconv.Atoi(fieldNode)
				if err != nil || index < 0 || index >= fv.Len() {
					return reflect.Value{}, false, false
				}
				fv = fv.Index(index)
			case reflect.Map:
				fv = structMapValue(fv, fieldNode)
			case reflect.Struct:
				fv = fv.FieldByName(fieldNode)
			default: // no sub-value, should never have happened
				return
			}

			if !fv.IsValid() {
				return
			}

			// leaf node: keep a non-nil pointer as-is, mirroring the top-level path.
			// dereferencing here turned a *bool->false (or any *T pointing to a zero
			// value) into its zero value, which `required` then wrongly flagged as
			// empty — so nested fields were "evaluated differently" from top-level
			// ones (#217). a nil leaf pointer still counts as not-exist.
			if i == lastIdx {
				if fv.Kind() == reflect.Ptr && fv.IsNil() {
					return
				}
				break
			}

			// intermediate node: dereference to navigate into the next node.
			fv = reflectx.RemoveValuePtr(fv)
			if !fv.IsValid() {
				return
			}

			kind = fv.Type().Kind()
			// if IsZero(fv) || (fv.Kind() == reflect.Ptr && fv.IsNil()) {
			if fv.Kind() == reflect.Ptr && fv.IsNil() {
				return
			}
		}

		d.fieldNames[field] = fieldAtSubStruct
	} else {
		// field at top struct.
		// perf: use cached FieldByIndex (O(1)) when the field is a known
		// exported top-level field; otherwise fall back to FieldByName.
		// Restrict FieldByIndex to exported fields — it panics on unexported
		// ones, whereas FieldByName returns them safely (relevant under
		// ValidatePrivateFields).
		if fm := d.topFieldMeta(field); fm != nil {
			fv = d.value.FieldByIndex(fm.Index)
		} else {
			fv = d.value.FieldByName(field)
		}
		if !fv.IsValid() { // field not exists
			return
		}

		// is it a pointer
		if fv.Kind() == reflect.Pointer {
			if fv.IsNil() { // fix: top-field is nil
				return
			}
			// fv = reflectx.RemoveValuePtr(fv)
		}
	}

	// check can interface
	if fv.CanInterface() {
		// TIP: if is zero value, as not exist.
		// - bool as exists.
		// if fv.Kind() != reflect.Bool && IsZero(fv) {
		// 	return fv.Interface(), false
		// 	// return nil, false
		// }

		// perf: do NOT cache the resolved value here. The cache saved only the
		// reflect lookup (top-level FieldByIndex via cached index is already
		// alloc-free), while fv.Interface() below still boxes on every read — so
		// the value cache was net alloc-negative (the map + entries cost more
		// than they ever saved). Dropping the write removes ~2 allocs and ~10%
		// time per struct validation. Set() still caches its own writes.
		//
		// NOTE: returning exist=true ONLY inside this CanInterface() guard is the
		// one subtle point preserved from the original TryGet: a valid but
		// non-interfaceable fv still yields exist=false (falls through to the
		// bare return below).
		return fv, true, fv.IsZero()
	}
	return
}

// structMapValue resolves a string or integer path segment using the map's
// actual key type, including defined types. Keep string lookups into compatible
// interface-keyed maps. Respect integer widths so invalid or overflowing
// segments cannot accidentally select a different entry.
func structMapValue(value reflect.Value, segment string) reflect.Value {
	keyType := value.Type().Key()
	key := reflect.ValueOf(segment)
	if key.Type().AssignableTo(keyType) {
		return value.MapIndex(key)
	}
	key = reflect.New(keyType).Elem()
	switch keyType.Kind() {
	case reflect.String:
		key.SetString(segment)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, err := strconv.ParseInt(segment, 10, keyType.Bits())
		if err != nil {
			return reflect.Value{}
		}
		key.SetInt(number)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, err := strconv.ParseUint(segment, 10, keyType.Bits())
		if err != nil {
			return reflect.Value{}
		}
		key.SetUint(number)
	default:
		return reflect.Value{}
	}
	return value.MapIndex(key)
}

// Set value by field name.
//
// Notice: `StructData.src` the incoming struct must be a pointer to set the value
func (d *StructData) Set(field string, val any) (newVal any, err error) {
	// Only uppercase if the field is not already registered with its original casing.
	// This mirrors the same fix in TryGet for private embedded struct fields.
	if _, ok := d.fieldNames[field]; !ok {
		field = strutil.UpperFirst(field)
	}
	if !d.HasField(field) { // field not found
		return nil, ErrNoField
	}

	// find from cache
	fv, ok := d.fieldValues[field]
	if !ok {
		f := d.fieldNames[field]
		switch f {
		case fieldAtTopStruct:
			fv = d.value.FieldByName(field)
			// If it is a nil pointer, initialize it
			if fv.Kind() == reflect.Ptr && fv.IsNil() {
				// Create an instance of the type pointed to by the pointer
				newValue := reflect.New(fv.Type().Elem())
				// Set the field value
				d.value.FieldByName(field).Set(newValue)
				// Update fv to the newly created value
				fv = newValue
			}
		case fieldAtAnonymous:
		case fieldAtSubStruct:
			fieldNodes := strings.Split(field, ".")
			if len(fieldNodes) < 2 {
				return nil, ErrInvalidData
			}

			fv = d.value.FieldByName(fieldNodes[0])
			// If it is a nil pointer, initialize it
			if fv.Kind() == reflect.Ptr && fv.IsNil() {
				// Create an instance of the type pointed to by the pointer
				newValue := reflect.New(fv.Type().Elem())
				// Set the field value
				d.value.FieldByName(fieldNodes[0]).Set(newValue)
				// Update fv to the newly created value
				fv = newValue
			}
			fieldNodes = fieldNodes[1:]

			for _, fieldNode := range fieldNodes {
				// Handle pointer types
				if fv.Kind() == reflect.Ptr {
					if fv.IsNil() {
						// Create an instance of the type pointed to by the pointer
						newValue := reflect.New(fv.Type().Elem())
						// Set the field value
						fv.Set(newValue)
					}
					// Get the value pointed to by the pointer
					fv = fv.Elem()
				}

				switch fv.Type().Kind() {
				case reflect.Array, reflect.Slice:
					index, err := strconv.Atoi(fieldNode)
					if err != nil {
						return nil, ErrInvalidData
					}
					if index < 0 || index >= fv.Len() {
						return nil, ErrNoField
					}

					fv = fv.Index(index)
				case reflect.Map:
					fv = structMapValue(fv, fieldNode)
					if !fv.IsValid() {
						return nil, ErrNoField
					}
				default:
					fv = fv.FieldByName(fieldNode)
				}
			}
		default:
			return nil, ErrNoField
		}

		// add cache
		d.ensureFieldValues()
		d.fieldValues[field] = fv
	}

	// nil or a nil pointer has no value to convert, reset the field to its zero value.
	rftVal := reflectx.RemoveValuePtr(reflect.ValueOf(val))
	if !rftVal.IsValid() {
		// - fv is the pointed value for a pointer field that was just initialized
		if d.fieldNames[field] == fieldAtTopStruct {
			fv = d.value.FieldByName(field)
		}
		if !fv.CanSet() {
			return nil, ErrUnaddressableField
		}

		fv.SetZero()
		// - a pointer field is nil now, the next Set() must initialize it again
		delete(d.fieldValues, field)
		return
	}

	// check whether the value of v can be changed.
	fv = reflectx.RemoveValuePtr(fv)
	if !fv.CanSet() {
		return nil, ErrUnaddressableField
	}

	// Notice: need convert value type
	// - check whether you can direct convert type
	// - an integer is written as number, Convert() would use it as a code point: 65 => "A"
	if fv.Kind() == reflect.String {
		if rftVal.CanInt() {
			fv.SetString(strconv.FormatInt(rftVal.Int(), 10))
			return val, nil
		}
		if rftVal.CanUint() {
			fv.SetString(strconv.FormatUint(rftVal.Uint(), 10))
			return val, nil
		}
	}

	if rftVal.Type().ConvertibleTo(fv.Type()) {
		// - Convert() wraps a number that does not fit the field type: 300 => int8(44)
		if !numberFits(rftVal, fv) {
			return nil, fmt.Errorf("value overflow %s. val: %v", fv.Kind(), val)
		}
		fv.Set(rftVal.Convert(fv.Type()))
		return val, nil
	}

	// try manual convert type
	newRv, err1 := reflects.ValueByKind(val, fv.Kind())
	if err1 != nil {
		return nil, err1
	}

	// - the new value has a basic type, it is not assignable to a defined type: int64 => time.Duration
	newRv = newRv.Convert(fv.Type())

	// update field value
	fv.Set(newRv)

	// fix: custom func return ptr type, fv.Kind() always is real type.
	if rftVal.Kind() != fv.Kind() {
		newVal = newRv.Interface()
	}
	return
}

// numberFits reports whether the number src can be stored in dst without wrapping around.
// The fraction of a float is not checked, it is cut when dst is an integer. A src or dst
// that is not a number always fits.
func numberFits(src, dst reflect.Value) bool {
	switch {
	case src.CanInt():
		n := src.Int()
		if dst.CanInt() {
			return !dst.OverflowInt(n)
		}
		if dst.CanUint() {
			return n >= 0 && !dst.OverflowUint(uint64(n))
		}
	case src.CanUint():
		n := src.Uint()
		if dst.CanInt() {
			return n <= math.MaxInt64 && !dst.OverflowInt(int64(n))
		}
		if dst.CanUint() {
			return !dst.OverflowUint(n)
		}
	case src.CanFloat():
		f := src.Float()
		if dst.CanFloat() {
			return !dst.OverflowFloat(f)
		}
		// NaN is in no range, so it does not fit an integer
		f = math.Trunc(f)
		if dst.CanInt() {
			return f >= -(1<<63) && f < 1<<63 && !dst.OverflowInt(int64(f))
		}
		if dst.CanUint() {
			return f >= 0 && f < 1<<64 && !dst.OverflowUint(uint64(f))
		}
	}
	return true
}

// FuncValue get func value in the src struct
func (d *StructData) FuncValue(name string) (reflect.Value, bool) {
	fv := d.value.MethodByName(strutil.UpperFirst(name))
	return fv, fv.IsValid()
}

// HasField in the src struct
func (d *StructData) HasField(field string) bool {
	if _, ok := d.fieldNames[field]; ok {
		return true
	}

	// has field, cache it
	if _, ok := d.valueTyp.FieldByName(field); ok {
		d.fieldNames[field] = fieldAtTopStruct
		return true
	}
	return false
}

/*************************************************************
 * Form Data
 *************************************************************/

// FormData obtained from the request body or url query parameters or user custom setting.
type FormData struct {
	// Form holds any basic key-value string data
	// This includes all fields from urlencoded form,
	// and the form fields only (not files) from a multipart form
	Form url.Values
	// Files holds files from a multipart form only.
	// For any other type of request, it will always
	// be empty. Files only supports one file per key,
	// since this is by far the most common use. If you
	// need to have more than one file per key, parse the
	// files manually using r.MultipartForm.File.
	Files map[string][]*multipart.FileHeader
}

func newFormData() *FormData {
	return &FormData{
		Form:  make(map[string][]string),
		Files: make(map[string][]*multipart.FileHeader),
	}
}

//
/*************************************************************
 * Form data operate
 *************************************************************/
//

// Src data get
func (d *FormData) Src() any { return d.Form }

// Type get
func (d *FormData) Type() uint8 { return sourceForm }

// Create a Validation from data
func (d *FormData) Create(err ...error) *Validation {
	return d.Validation(err...)
}

// Validation creates from data
func (d *FormData) Validation(err ...error) *Validation {
	if len(err) > 0 && err[0] != nil {
		return NewValidation(d).WithError(err[0])
	}
	return NewValidation(d)
}

// Add adds the value to key. It appends to any existing values associated with a key.
func (d *FormData) Add(key, value string) { d.Form.Add(key, value) }

// AddValues to Data.Form
func (d *FormData) AddValues(values url.Values) {
	for key, vals := range values {
		for _, val := range vals {
			d.Form.Add(key, val)
		}
	}
}

// AddFiles adds the multipart form files to data
func (d *FormData) AddFiles(filesMap map[string][]*multipart.FileHeader) {
	for key, files := range filesMap {
		for _, file := range files {
			d.AddFile(key, file)
		}
	}
}

// AddFile adds the multipart form file to data with the given key.
func (d *FormData) AddFile(key string, files ...*multipart.FileHeader) {
	if _, ok := d.Files[key]; !ok {
		d.Files[key] = []*multipart.FileHeader{}
	}
	d.Files[key] = append(d.Files[key], files...)
}

// Del deletes the values associated with a key.
func (d *FormData) Del(key string) { d.Form.Del(key) }

// DelFile deletes the file associated with a key (if any).
// If there is no file associated with a key, it does nothing.
func (d *FormData) DelFile(key string) { delete(d.Files, key) }

// Encode encodes the values into “URL encoded” form ("bar=baz&foo=quux") sorted by key.
// Any files in d will be ignored because there is no direct way to convert a file to a
// URL encoded value.
func (d *FormData) Encode() string { return d.Form.Encode() }

// Set sets the key to value. It replaces any existing values.
func (d *FormData) Set(field string, val any) (newVal any, err error) {
	newVal = val
	switch tpVal := val.(type) {
	case string:
		d.Form.Set(field, tpVal)
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		newVal = strutil.MustString(val)
		d.Form.Set(field, newVal.(string))
	default:
		err = fmt.Errorf("set value failure for field: %s", field)
	}
	return
}

// TryGet value by key
func (d *FormData) TryGet(key string) (val any, exist, zero bool) {
	val, exist = d.Get(key)
	return
}

// Get value by key
func (d *FormData) Get(key string) (any, bool) {
	// get form value
	key, _, expectArray := strings.Cut(key, ".*")
	if vs, ok := d.Form[key]; ok && len(vs) > 0 {
		if len(vs) > 1 || expectArray {
			return vs, true
		}
		return vs[0], true
	}

	// get uploaded file
	if fh, ok := d.Files[key]; ok && len(fh) > 0 {
		if len(fh) > 1 || expectArray {
			return fh, true
		}
		return fh[0], true
	}
	return nil, false
}

// String value gets by key
func (d *FormData) String(key string) string { return d.Form.Get(key) }

// Strings value gets by key
func (d *FormData) Strings(key string) []string { return d.Form[key] }

// GetFile returns the multipart form file associated with a key, if any, as a *multipart.FileHeader.
// If there is no file associated with a key, it returns nil. If you just want the body of the
// file, use GetFileBytes.
func (d *FormData) GetFile(key string) *multipart.FileHeader {
	if fh, ok := d.Files[key]; ok && len(fh) > 0 {
		return fh[0]
	}
	return nil
}

// GetFiles returns the multipart form files associated with a key, if any, as a []*multipart.FileHeader.
func (d *FormData) GetFiles(key string) []*multipart.FileHeader { return d.Files[key] }

// Has key in the Data
func (d *FormData) Has(key string) bool {
	if vs, ok := d.Form[key]; ok && len(vs) > 0 {
		return true
	}

	if _, ok := d.Files[key]; ok {
		return true
	}
	return false
}

// HasField returns true iff data.Form[key] exists. When parsing a request body, the key
// is considered to be in existence if it was provided in the request body, even if its value
// is empty.
func (d *FormData) HasField(key string) bool {
	_, found := d.Form[key]
	return found
}

// HasFile returns true iff data.Files[key] exists. When parsing a request body, the key
// is considered to be in existence if it was provided in the request body, even if the file
// is empty.
func (d *FormData) HasFile(key string) bool {
	key, _, _ = strings.Cut(key, ".*")
	_, found := d.Files[key]
	return found
}

// Int returns the first element in data[key] converted to an int.
func (d *FormData) Int(key string) int {
	if val := d.String(key); val != "" {
		iVal, _ := strconv.Atoi(val)
		return iVal
	}
	return 0
}

// Int64 returns the first element in data[key] converted to an int64.
func (d *FormData) Int64(key string) int64 {
	if val := d.String(key); val != "" {
		i64, _ := strconv.ParseInt(val, 10, 0)
		return i64
	}
	return 0
}

// Float returns the first element in data[key] converted to a float.
func (d *FormData) Float(key string) float64 {
	if val := d.String(key); val != "" {
		result, _ := strconv.ParseFloat(val, 64)
		return result
	}
	return 0
}

// Bool returns the first element in data[key] converted to a bool.
func (d *FormData) Bool(key string) bool {
	if val := d.String(key); val != "" {
		return strutil.SafeBool(val)
	}
	return false
}

// FileBytes returns the body of the file associated with key. If there is no
// file associated with key, it returns nil (not an error). It may return an error if
// there was a problem reading the file. If you need to know whether or not the file
// exists (i.e. whether it was provided in the request), use the FileExists method.
func (d *FormData) FileBytes(field string) ([]byte, error) {
	fh := d.GetFile(field)
	if fh == nil {
		return nil, nil
	}

	file, err := fh.Open()
	if err != nil {
		return nil, err
	}

	defer file.Close()

	return io.ReadAll(file)
}

// FileMimeType get File Mime Type name. eg "image/png"
func (d *FormData) FileMimeType(field string) (mime string) {
	return d.fileMimeType(d.GetFile(field))
}

// FilesMimeType get all File Mime Type names by field.
func (d *FormData) FilesMimeType(field string) (mimes []string) {
	for _, file := range d.GetFiles(field) {
		mimes = append(mimes, d.fileMimeType(file))
	}
	return
}

func (d *FormData) fileMimeType(fh *multipart.FileHeader) (mime string) {
	if fh == nil {
		return
	}

	if file, err := fh.Open(); err == nil {
		defer file.Close()
		var buf [sniffLen]byte
		n, _ := io.ReadFull(file, buf[:])
		mime = http.DetectContentType(buf[:n])
		// strip optional parameters (e.g., "charset") from MIME type
		// "text/plain; charset=utf-8" → "text/plain"
		mime = strings.TrimSpace(strings.Split(mime, ";")[0])
	}
	return
}
