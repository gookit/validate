// Package validators holds the internal, RV-native implementations of the
// stateless built-in validators. They consume the cached value carrier
// (*fieldval.FieldValue) so the same value is not repeatedly re-reflected
// (reflect.ValueOf) inside each validator.
//
// Dependency direction is one-way: root -> internal/validators ->
// internal/fieldval, internal/reflectx (and goutil). This package never imports
// the validate root package.
package validators

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	"github.com/gookit/goutil/comdef"
	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/strutil"

	"github.com/gookit/validate/v2/internal/fieldval"
)

// Predeclared (concrete) reflect.Types used to gate compareRV's box-free fast
// paths. Only fields whose dynamic type is *exactly* one of these may skip the
// rv.Interface() boxing, because that is precisely the set of types for which
// mathutil.Compare (goutil) and the box-free path are provably equivalent —
// named types (type MyInt int, etc.) fall to compareAny, see compareRV.
var (
	stringType  = reflect.TypeOf("")
	float64Type = reflect.TypeOf(float64(0))
	float32Type = reflect.TypeOf(float32(0))

	intType   = reflect.TypeOf(int(0))
	int8Type  = reflect.TypeOf(int8(0))
	int16Type = reflect.TypeOf(int16(0))
	int32Type = reflect.TypeOf(int32(0))
	int64Type = reflect.TypeOf(int64(0))

	uintType   = reflect.TypeOf(uint(0))
	uint8Type  = reflect.TypeOf(uint8(0))
	uint16Type = reflect.TypeOf(uint16(0))
	uint32Type = reflect.TypeOf(uint32(0))
	uint64Type = reflect.TypeOf(uint64(0))

	// mathutil converts a type with one of these by calling the method
	int64ableType   = reflect.TypeOf((*comdef.Int64able)(nil)).Elem()
	float64ableType = reflect.TypeOf((*comdef.Float64able)(nil)).Elem()
)

// compareAny is the exact pre-refactor behavior of valueCompare's non-pointer
// branch: a concrete-type string goes through strutil.Compare, everything else
// is handed to mathutil.Compare. Both the pointer branch of valueCompare and
// compareRV's fallback reuse it so results stay byte-for-byte identical.
func compareAny(srcVal, dstVal any, op string) bool {
	if str1, ok := srcVal.(string); ok {
		str2, err := strutil.ToString(dstVal)
		if err != nil {
			return false
		}
		return strutil.Compare(str1, str2, op)
	}
	return mathutil.Compare(srcVal, dstVal, op)
}

// valueCompare reuses fl's cached RV() to avoid the second reflect.ValueOf done
// inside reflectx.ValueCompare's IndirectValue. The pointer-deref / string
// branch / numeric branch semantics are kept byte-for-byte identical to
// reflectx.ValueCompare, except for an integer value with a fractional bound, for
// a float32 value with a string bound, and for a value of a defined type, which is
// compared as its underlying type.
func valueCompare(fl *fieldval.FieldValue, dstVal any, op string) bool {
	rv := fl.RV()
	if mayBeDefined(rv.Type()) {
		rv = underlyingRV(rv)
	}
	switch dstVal.(type) {
	case nil, string, int, int64, float64: // the common bounds, skip the reflection
	default:
		dstVal = underlyingBound(dstVal)
	}

	// parse a string bound with the precision of a float32 value, like the eq rule
	// does, so a float32 0.3 is within "max:0.3"
	if s, ok := dstVal.(string); ok && isFloat32(rv) {
		if f, err := strconv.ParseFloat(strings.TrimSpace(s), 32); err == nil {
			dstVal = f
		}
	}

	if isLargeUint(rv) || isLargeBound(dstVal) {
		if n, ok := compareLarge(rv, dstVal); ok {
			return mathutil.CompInt64(int64(n), 0, op)
		}
	}

	// an integer value with a bound that has a fraction, eg. "1.5" of "gt:1.5":
	// mathutil.ToInt64 rounds such a string ("1.5" -> 2) and truncates a float
	// (1.5 -> 1), so compare both as float64 instead. Only the bound forms that
	// can carry a fraction are looked at (the same set fractionalBound handles).
	switch dstVal.(type) {
	case string, float32, float64, *float64, comdef.Float64able:
		if n, ok := intAsFloat(rv); ok {
			if f, ok := fractionalBound(dstVal); ok {
				return mathutil.CompFloat(n, f, op)
			}
		}
	}

	if rv.Kind() == reflect.Ptr {
		// pointer field (not on the bench / 0-alloc hot path): keep the exact
		// pre-refactor boxing behavior via compareAny.
		ev := reflect.Indirect(rv)
		var sv any
		if ev.IsValid() {
			sv = ev.Interface()
		}
		return compareAny(sv, dstVal, op)
	}

	// non-pointer: stay box-free for the provably-equivalent concrete forms,
	// otherwise fall back to compareAny (boxing, exact behavior).
	return compareRV(rv, dstVal, op)
}

// mayBeDefined reports whether typ can be a defined type (eg. type Age int), or a
// pointer to one. It is a cheap reject for the predeclared types of the hot path.
func mayBeDefined(typ reflect.Type) bool {
	switch typ {
	case stringType, intType, int64Type, float64Type:
		return false
	}
	return true
}

// underlyingRV converts a number or string of a defined type (eg. type Age int),
// or a non-nil pointer to one, to its predeclared type: mathutil and strutil only
// know the predeclared ones. Any other value is returned as is, and so is a type
// that has its own conversion for mathutil, eg. json.Number.
func underlyingRV(rv reflect.Value) reflect.Value {
	ev := rv
	if rv.Kind() == reflect.Ptr {
		ev = rv.Elem()
	}

	typ := predeclaredType(ev.Kind())
	if typ == nil || ev.Type() == typ {
		return rv
	}
	if ev.Type().Implements(int64ableType) || ev.Type().Implements(float64ableType) {
		return rv
	}
	return ev.Convert(typ)
}

// Underlying returns a number, string or bool of a defined type (eg. type Age int)
// as its predeclared type, for the type rules that check the dynamic type. Any other
// value, including json.Number and pointers, is returned as is.
func Underlying(val any) any {
	switch val.(type) {
	case nil, string, bool, int, int64, float64: // the common types, skip the reflection
		return val
	}

	rv := reflect.ValueOf(val)
	if rv.Kind() == reflect.Ptr {
		return val
	}
	if rv.Kind() == reflect.Bool {
		return rv.Bool()
	}
	return underlyingRV(rv).Interface()
}

// underlyingBound is underlyingRV for the bound of a rule: it has a defined type
// when it is the value of another field, eg. in "gtField:Min".
func underlyingBound(dstVal any) any {
	rv := reflect.ValueOf(dstVal)
	if rv.Kind() == reflect.Ptr {
		return dstVal
	}
	return underlyingRV(rv).Interface()
}

// predeclaredType returns the predeclared type of a number or string kind, nil for
// any other kind.
func predeclaredType(k reflect.Kind) reflect.Type {
	switch k {
	case reflect.String:
		return stringType
	case reflect.Float64:
		return float64Type
	case reflect.Float32:
		return float32Type
	case reflect.Int:
		return intType
	case reflect.Int8:
		return int8Type
	case reflect.Int16:
		return int16Type
	case reflect.Int32:
		return int32Type
	case reflect.Int64:
		return int64Type
	case reflect.Uint:
		return uintType
	case reflect.Uint8:
		return uint8Type
	case reflect.Uint16:
		return uint16Type
	case reflect.Uint32:
		return uint32Type
	case reflect.Uint64:
		return uint64Type
	}
	return nil
}

// isFloat32 reports whether rv is, or points to, a float32.
func isFloat32(rv reflect.Value) bool {
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	return rv.Kind() == reflect.Float32
}

// isLargeUint reports whether rv is, or points to, an unsigned integer above
// MaxInt64. mathutil compares integers as int64, which cannot hold it.
func isLargeUint(rv reflect.Value) bool {
	if rv.Kind() == reflect.Ptr {
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Uint, reflect.Uint64:
		return rv.Uint() > math.MaxInt64
	}
	return false
}

// isLargeBound is isLargeUint for the bound of a rule, which can be a string too.
func isLargeBound(dstVal any) bool {
	switch val := dstVal.(type) {
	case uint:
		return uint64(val) > math.MaxInt64
	case uint64:
		return val > math.MaxInt64
	case string:
		if len(val) < 19 { // MaxInt64 has 19 digits
			return false
		}
		n, err := strconv.ParseUint(val, 10, 64)
		return err == nil && n > math.MaxInt64
	case float64:
		return outsideInt64(val)
	case float32:
		return outsideInt64(float64(val))
	}
	return false
}

// outsideInt64 reports whether f is a number, or an infinity, that int64 cannot
// hold: below -2^63 or from 2^63 on. A float64 of that size has no fraction, so
// the fractional-bound path leaves it to the integer comparison, which cannot
// convert it either.
func outsideInt64(f float64) bool {
	return f >= 1<<63 || f < -(1<<63)
}

// compareLarge compares an integer field, or a pointer to one, with a bound
// without going through int64. It returns -1, 0 or 1, and false when the field is
// not a plain integer or the bound is not a number.
func compareLarge(rv reflect.Value, dstVal any) (int, bool) {
	if _, ok := intAsFloat(rv); !ok {
		return 0, false
	}
	src, _ := exactNumber(reflect.Indirect(rv))
	dst, ok := exactNumber(reflect.ValueOf(dstVal))
	if !ok {
		return 0, false
	}
	return src.Cmp(dst), true
}

// exactNumber converts a number, or a string holding one, without losing precision:
// 64 bits of mantissa are enough for every (u)int64 and float64.
func exactNumber(rv reflect.Value) (*big.Float, bool) {
	f := new(big.Float).SetPrec(64)
	switch {
	case !rv.IsValid():
		return nil, false
	case rv.CanInt():
		return f.SetInt64(rv.Int()), true
	case rv.CanUint():
		return f.SetUint64(rv.Uint()), true
	case rv.CanFloat() && !math.IsNaN(rv.Float()):
		return f.SetFloat64(rv.Float()), true
	case rv.Kind() == reflect.String:
		return f.SetString(strings.TrimSpace(rv.String()))
	}
	return nil, false
}

// intAsFloat returns the value of an int(X) or uint(X) field, or of a pointer to
// one, as a float64. Only the types mathutil compares as int64 are accepted.
func intAsFloat(rv reflect.Value) (float64, bool) {
	if k := rv.Kind(); k != reflect.Ptr {
		// cheap reject: a float / string / bool / struct field is not on this path
		// at all, so the type switch below is not even entered for it
		if k < reflect.Int || k > reflect.Uint64 {
			return 0, false
		}
	} else {
		rv = reflect.Indirect(rv)
		if !rv.IsValid() {
			return 0, false
		}
	}

	// the type switch (not rv.Kind()) keeps a named int type out, exactly like
	// compareRV: mathutil compares a named int via ToInt64, which does not convert.
	switch rv.Type() {
	case intType, int8Type, int16Type, int32Type, int64Type:
		return float64(rv.Int()), true
	case uintType, uint8Type, uint16Type, uint32Type, uint64Type:
		return float64(rv.Uint()), true
	}
	return 0, false
}

// fractionalBound returns the bound as a float64 when it is a number with a
// fraction. Such a float is below 2^52 in magnitude, so an integer converted to
// float64 compares with it the same way as the integer itself.
//
// Only the types that can carry a fraction are converted, so the hot path of an
// integer field with an integral bound (eg. "max:100") is rejected on the type,
// or on the absence of '.'/'e' in a string, without calling mathutil.ToFloat —
// that one allocates a ConvOption on every call.
func fractionalBound(dstVal any) (float64, bool) {
	var f float64

	switch val := dstVal.(type) {
	case float64:
		f = val
	case float32:
		f = float64(val)
	case *float64:
		if val == nil {
			return 0, false
		}
		f = *val
	case string:
		if !hasFractionMark(val) { // never fractional, skip the parse
			return 0, false
		}
		fVal, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
		if err != nil {
			return 0, false
		}
		f = fVal
	case comdef.Float64able: // eg. json.Number
		fVal, err := val.Float64()
		if err != nil {
			return 0, false
		}
		f = fVal
	default:
		// intX/uintX/nil/bool/...: mathutil.ToInt64 either yields an integer or an
		// error, so there is no fraction to keep.
		return 0, false
	}

	if math.IsNaN(f) || math.IsInf(f, 0) || f == math.Trunc(f) {
		return 0, false
	}
	return f, true
}

// HasFraction reports whether val is a float, or a string holding a number, with a
// fraction. Any other type is false: one with its own Int64() is converted by it.
func HasFraction(val any) bool {
	switch val.(type) {
	case string, float32, float64:
		_, ok := fractionalBound(val)
		return ok
	}
	return false
}

// hasFractionMark reports whether a numeric string can hold a fraction: it needs
// a '.' or an exponent. Cheaper than strings.ContainsAny on this hot path.
func hasFractionMark(s string) bool {
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '.', 'e', 'E':
			return true
		}
	}
	return false
}

// compareRV compares a non-pointer field value held as reflect.Value against
// dstVal without boxing the field value for the common concrete numeric/string
// types. Correctness contract: for any rv it must return exactly the same
// result as compareAny(rv.Interface(), dstVal, op).
//
// The fast paths are gated on the *exact* concrete type (rv.Type() == predeclared
// type), NOT on rv.Kind(): goutil's mathutil.ToInt64 dispatches on the concrete
// type, so a named numeric type (e.g. type MyInt int) does NOT convert and
// mathutil.Compare returns false for it. Gating on Kind would wrongly succeed
// for named types, so named float / named string / named int|uint all fall to
// the compareAny fallback (boxing) — matching mathutil's default→ToInt64 result.
func compareRV(rv reflect.Value, dstVal any, op string) bool {
	rt := rv.Type()
	// concrete string -> strutil path (compareAny's string branch); independent
	// of dstVal==nil since strutil.ToString(nil) is handled there too.
	if rt == stringType {
		str2, err := strutil.ToString(dstVal)
		if err != nil {
			return false
		}
		return strutil.Compare(rv.String(), str2, op)
	}
	// numeric fast paths feed mathutil.Compare's branches, which short-circuits
	// to false when either operand is nil (the field rv is always non-nil here,
	// so only dstVal matters). mathutil.ToInt64(nil) would NOT error (returns 0),
	// so reproduce mathutil.Compare's nil guard explicitly to stay equivalent.
	if dstVal == nil {
		return false
	}
	switch rt {
	case float64Type: // concrete float64 -> mathutil case float64
		f2, err := mathutil.ToFloat(dstVal)
		if err != nil {
			return false
		}
		return mathutil.CompFloat(rv.Float(), f2, op)
	case float32Type: // concrete float32 -> mathutil case float32: CompFloat(float64(f), ToFloat(dst))
		f2, err := mathutil.ToFloat(dstVal)
		if err != nil {
			return false
		}
		// rv.Float() widens the float32 to its exact float64(fVal), same as mathutil.
		return mathutil.CompFloat(rv.Float(), f2, op)
	case intType, int8Type, int16Type, int32Type, int64Type:
		// concrete intX -> mathutil default: CompInt64(ToInt64(first), ToInt64(dst)).
		// ToInt64(intX) == rv.Int() for these concrete types.
		i2, err := mathutil.ToInt64(dstVal)
		if err != nil {
			return false
		}
		return mathutil.CompInt64(rv.Int(), i2, op)
	case uintType, uint8Type, uint16Type, uint32Type, uint64Type:
		// concrete uintX -> mathutil default: ToInt64(uintX) == int64(rv.Uint()),
		// and mathutil.ToInt64 reports an error for a value above MaxInt64
		// (goutil v0.9.0), which makes mathutil.Compare return false.
		i2, err := mathutil.ToInt64(dstVal)
		if err != nil {
			return false
		}
		uVal := rv.Uint()
		if uVal > math.MaxInt64 {
			return false
		}
		return mathutil.CompInt64(int64(uVal), i2, op)
	}

	// everything else (named numeric / named string / bool / NilObject / other
	// concrete types) -> exact fallback (boxing, not on the 0-alloc hot path).
	return compareAny(rv.Interface(), dstVal, op)
}
