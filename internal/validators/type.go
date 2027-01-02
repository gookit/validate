package validators

import (
	"math"
	"reflect"
	"unicode/utf8"

	"github.com/gookit/goutil/mathutil"

	"github.com/gookit/validate/v2/internal/fieldval"
)

// IsSlice check value is slice type. RV 版,复用载体缓存 RV() 免二次 reflect.ValueOf。
//
// 原 = if val == nil return false; reflect.Indirect(reflect.ValueOf(val)).Kind() == Slice
func IsSlice(fl *fieldval.FieldValue) bool {
	if fl.Src() == nil {
		return false
	}
	return reflect.Indirect(fl.RV()).Kind() == reflect.Slice
}

// IsInt check, and support length check. RV 版。
//
// 原 = if val == nil return false; val = IndirectValue(val); mathutil.StrictInt(val);
// 然后按 minAndMax 个数做长度判定。nil 判定在 Indirect 之前(与原函数顺序一致)。
//
// A float holding an integral value is an integer too, see IntegralFloat.
func IsInt(fl *fieldval.FieldValue, minAndMax ...int64) bool {
	if fl.Src() == nil {
		return false
	}

	val := IntegralFloat(Underlying(fl.Indirect()))
	intVal, valid := mathutil.StrictInt(val)
	if !valid {
		return false
	}

	argLn := len(minAndMax)
	if argLn == 0 { // only check type
		return true
	}

	// StrictInt converts unsigned values above MaxInt64 to negative numbers.
	// Such a value exceeds every int64 minimum and every int64 maximum.
	if intVal < 0 && reflect.ValueOf(val).CanUint() {
		return argLn == 1
	}

	// value check
	minVal := minAndMax[0]
	if argLn == 1 { // only min length check.
		return intVal >= minVal
	}

	// min and max length check
	return intVal >= minVal && intVal <= minAndMax[1]
}

// IntegralFloat returns a float32 or float64 holding an integral value as an int64: a JSON
// number decodes into a float64, so the 5 of {"age": 5} has to pass the int and uint rules.
// Any other value is returned as is, including a float with a fraction, NaN and a float that
// does not fit in an int64.
func IntegralFloat(val any) any {
	var f float64
	switch n := val.(type) {
	case float64:
		f = n
	case float32:
		f = float64(n)
	default:
		return val
	}

	// 2^63 is not representable as an int64, so the upper bound is exclusive.
	if f == math.Trunc(f) && f >= -maxInt64AsFloat && f < maxInt64AsFloat {
		return int64(f)
	}
	return val
}

// IsString check and support length check. RV 版。
//
// 原 = val = IndirectValue(val); if val == nil return false; str,isStr := val.(string);
// 然后按 minAndMaxLen 个数做长度判定。nil 判定在 Indirect 之后(与原函数顺序一致)。
func IsString(fl *fieldval.FieldValue, minAndMaxLen ...int) bool {
	v := Underlying(fl.Indirect())
	if v == nil {
		return false
	}

	argLn := len(minAndMaxLen)
	str, isStr := v.(string)

	// only check type
	if argLn == 0 {
		return isStr
	}

	if !isStr {
		return false
	}

	// length check
	strLen := utf8.RuneCountInString(str)
	minLen := minAndMaxLen[0]

	// only min length check.
	if argLn == 1 {
		return strLen >= minLen
	}

	// min and max length check
	return strLen >= minLen && strLen <= minAndMaxLen[1]
}
