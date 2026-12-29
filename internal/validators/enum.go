package validators

import (
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/mathutil"

	"github.com/gookit/validate/v2/internal/fieldval"
	"github.com/gookit/validate/v2/internal/reflectx"
)

// Enum value(int(X),string) should be in the given enum(strings, ints, uints). RV 版。
//
// A slice or array value (eg. a multi-select field) is in the enum when every
// element is in it, so `in:go,php` accepts ["go","php"] and rejects ["go","java"].
func Enum(fl *fieldval.FieldValue, enum any) bool {
	if fl.Src() == nil || enum == nil {
		return false
	}

	return eachBasicValue(fl, func(v any) bool { return enumHas(enum, v) })
}

// NotIn value should be not in the given enum(strings, ints, uints). RV 版。
//
// For a slice or array value, no element may be in the enum, so `not_in:go,php`
// rejects ["go","java"] but accepts ["java","rust"].
func NotIn(fl *fieldval.FieldValue, enum any) bool {
	if fl.Src() == nil || enum == nil {
		return false
	}

	return eachBasicValue(fl, func(v any) bool { return !enumHas(enum, v) })
}

// EnumUnsupportedKind reports the kind the enum rules cannot compare, when the value (or one
// of its slice elements) has one: only a map is reported, because it has nothing to compare
// with the given list and used to fail with the rule message, which reads like the value is
// simply not in the list. Any other value stays with the old behaviour, including a struct
// reached through a nil nested pointer, which the rules already treat as an unset value.
func EnumUnsupportedKind(rv reflect.Value) (reflect.Kind, bool) {
	rv = derefRV(rv)
	if !rv.IsValid() {
		return reflect.Invalid, false
	}

	if kind := rv.Kind(); kind != reflect.Slice && kind != reflect.Array {
		return kind, kind == reflect.Map
	}

	for i := 0; i < rv.Len(); i++ {
		if ev := derefRV(rv.Index(i)); ev.IsValid() && ev.Kind() == reflect.Map {
			return reflect.Map, true
		}
	}
	return reflect.Invalid, false
}

// derefRV unwraps pointer/interface values, an invalid Value is returned for a nil one.
func derefRV(rv reflect.Value) reflect.Value {
	for rv.IsValid() && (rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return reflect.Value{}
		}
		rv = rv.Elem()
	}
	return rv
}

// eachBasicValue calls fn with the basic value of the field: the value itself for a
// scalar field, or every element for a slice/array field. It stops and returns false
// as soon as fn returns false, or when a value cannot be converted to a basic type.
func eachBasicValue(fl *fieldval.FieldValue, fn func(v any) bool) bool {
	rv := fl.RV()
	// A pointer to a collection needs the same per-element checks as its value.
	items := reflect.Indirect(rv)
	if kind := items.Kind(); kind != reflect.Slice && kind != reflect.Array {
		v, err := convEnumValue(rv)
		if err != nil {
			return false
		}
		return fn(v)
	}

	for i := 0; i < items.Len(); i++ {
		// JSON arrays hold their elements in interfaces. Unwrap those as well
		// as pointers; nil elements have no value to check.
		ev := derefRV(items.Index(i))
		if !ev.IsValid() {
			continue
		}

		v, err := convEnumValue(ev)
		if err != nil {
			return false
		}
		if !fn(v) {
			return false
		}
	}
	return true
}

// convEnumValue converts a field value (or one of its elements) to the basic type the enum
// rules compare against: a string, int64 or uint64. A float holding an integral value is
// converted as well, because a JSON number decodes into a float64: `in:1,2` accepts [1]
// but rejects [1.5]. Any other value cannot be compared and reports the conversion error.
func convEnumValue(rv reflect.Value) (any, error) {
	if n := reflect.Indirect(rv); n.CanUint() && n.Kind() != reflect.Uintptr {
		return enumUnsigned(n.Uint()), nil
	}
	if v, err := reflectx.ConvToBasicTypeRV(rv); err == nil {
		return v, nil
	}

	if kind := rv.Kind(); kind == reflect.Float32 || kind == reflect.Float64 {
		f := rv.Float()
		// 2^63 is not representable as an int64, so the upper bound is exclusive.
		if f == math.Trunc(f) && f >= -maxInt64AsFloat && f < maxInt64AsFloat {
			return int64(f), nil
		}
	}

	return nil, reflectx.ErrConvertFail
}

// maxInt64AsFloat is 2^63, the first float64 value that no longer fits in an int64.
const maxInt64AsFloat = float64(1 << 63)

// enumHas reports whether the basic value is in the given enum.
func enumHas(enum any, v any) bool {
	strVal, isString := v.(string)
	if isString {
		if ss, ok := enum.([]string); ok {
			return arrutil.StringsContains(ss, strVal)
		}
	}

	choices := reflect.ValueOf(enum)
	if choices.Kind() != reflect.Slice && choices.Kind() != reflect.Array {
		return false
	}
	if isString {
		if choices.Type().Elem().Kind() != reflect.String {
			return false
		}
		for i := 0; i < choices.Len(); i++ {
			if choices.Index(i).String() == strVal {
				return true
			}
		}
		return false
	}
	// A malformed choice invalidates the list even after a match.
	found := false
	for i := 0; i < choices.Len(); i++ {
		n, err := enumNumber(choices.Index(i).Interface())
		if err != nil {
			return false
		}
		found = found || n == v
	}
	return found
}

// Keep integers above MaxInt64 unsigned on both sides of the comparison.
func enumUnsigned(u uint64) any {
	if u > math.MaxInt64 {
		return u
	}
	return int64(u)
}

func enumNumber(choice any) (any, error) {
	// A fractional choice must not be truncated or rounded into a
	// different integer by the conversion below.
	if HasFraction(choice) {
		return nil, reflectx.ErrConvertFail
	}
	rv := reflect.ValueOf(choice)
	if rv.CanUint() && rv.Kind() != reflect.Uintptr {
		return enumUnsigned(rv.Uint()), nil
	}
	// Defined signed and float types convert like their underlying types,
	// as defined string and unsigned choices already do. A float choice
	// only matches when it holds an integral value in int64 range, the
	// same rule convEnumValue applies to the field value.
	if rv.CanInt() {
		return rv.Int(), nil
	}
	if rv.CanFloat() {
		f := rv.Float()
		if f == math.Trunc(f) && f >= -maxInt64AsFloat && f < maxInt64AsFloat {
			return int64(f), nil
		}
		return nil, reflectx.ErrConvertFail
	}
	if rv.Kind() == reflect.String {
		// Parse decimal rules exactly before mathutil falls back to float64.
		// A defined string type parses like a string.
		s := strings.TrimSpace(rv.String())
		n, err := strconv.ParseInt(s, 10, 64)
		if err == nil {
			return n, nil
		}
		if errors.Is(err, strconv.ErrRange) {
			return strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 64)
		}
	}
	return mathutil.Int64(choice)
}
