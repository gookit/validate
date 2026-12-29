package validate

import (
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gookit/goutil/fsutil"
	"github.com/gookit/goutil/mathutil"
	"github.com/gookit/goutil/strutil"
	"github.com/gookit/validate/v2/internal/fieldval"
	"github.com/gookit/validate/v2/internal/reflectx"
	ivalidators "github.com/gookit/validate/v2/internal/validators"
)

/*************************************************************
 * region global: filesystem validators
 *************************************************************/

// PathExists reports whether the named file or directory exists.
func PathExists(path string) bool { return fsutil.PathExists(path) }

// IsFilePath path is a local filepath
func IsFilePath(path string) bool { return fsutil.IsFile(path) }

// IsDirPath path is a local dir path
func IsDirPath(path string) bool { return fsutil.IsDir(path) }

// IsWinPath string
func IsWinPath(s string) bool {
	return s != "" && rxWinPath.MatchString(s)
}

// IsUnixPath string
func IsUnixPath(s string) bool {
	return s != "" && rxUnixPath.MatchString(s)
}

/*************************************************************
 * global: compare validators
 *************************************************************/

// IsEqual check two value is equals. Don't compare func, struct
//
// Support:
//
//	bool, int(X), uint(X), string, float(X) AND slice, array, map
func IsEqual(val, wantVal any) bool {
	// check is nil
	if val == nil || wantVal == nil {
		return val == wantVal
	}

	sv := reflectx.RemoveValuePtr(reflect.ValueOf(val))
	wv := reflectx.RemoveValuePtr(reflect.ValueOf(wantVal))

	// don't compare func, struct
	if sv.Kind() == reflect.Func || sv.Kind() == reflect.Struct {
		return false
	}
	if wv.Kind() == reflect.Func || wv.Kind() == reflect.Struct {
		return false
	}

	// compare basic type: bool, int(X), uint(X), string, float(X)
	equal, err := eq(sv, wv)

	// is not a basic type, eg: slice, array, map ...
	if err != nil {
		expBt, ok := val.([]byte)
		if !ok {
			return reflect.DeepEqual(val, wantVal)
		}

		actBt, ok := wantVal.([]byte)
		if !ok {
			return false
		}
		if expBt == nil || actBt == nil {
			return expBt == nil && actBt == nil
		}

		return bytes.Equal(expBt, actBt)
	}

	return equal
}

// NotEqual check
func NotEqual(val, wantVal any) bool { return !IsEqual(val, wantVal) }

// eqRuleArg converts the string argument of the eq/ne rules (eg. "18" of "eq:18")
// to the kind of the field value, so an int, uint, float or bool value can equal it.
// The argument is returned unchanged when it is not a string or does not parse.
func eqRuleArg(val, arg any) any {
	s, ok := arg.(string)
	if !ok || val == nil {
		return arg
	}

	var (
		want any
		err  error
	)
	rv := reflectx.RemoveValuePtr(reflect.ValueOf(val))
	switch rv.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		want, err = strconv.ParseInt(s, 10, 64)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		want, err = strconv.ParseUint(s, 10, 64)
	case reflect.Float32, reflect.Float64:
		// parse with the precision of the value, so a float32 0.1 equals "0.1"
		want, err = strconv.ParseFloat(s, rv.Type().Bits())
	case reflect.Bool:
		want, err = strconv.ParseBool(s)
	default:
		return arg
	}

	if err != nil {
		return arg
	}
	return want
}

// containsRuleArg reports whether a list has an element, or a map a key, equal to the
// argument of the contains/not_contains rules. A string argument (eg. "2" of
// "contains:2") is converted to the kind of each element first, as in eqRuleArg.
func containsRuleArg(list, arg any) bool {
	if Contains(list, arg) {
		return true
	}

	rv := reflect.ValueOf(list)
	switch rv.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			item := rv.Index(i).Interface()
			if IsEqual(item, eqRuleArg(item, arg)) {
				return true
			}
		}
	case reflect.Map:
		for _, key := range rv.MapKeys() {
			k := key.Interface()
			if IsEqual(k, eqRuleArg(k, arg)) {
				return true
			}
		}
	}
	return false
}

// IntEqual check
func IntEqual(val any, wantVal int64) bool {
	// mathutil.Int64 only knows the predeclared types, not eg. type Age int
	val = ivalidators.Underlying(val)

	switch v := val.(type) {
	case float32, float64:
		// IsEqual checks the range and the exact value before converting to int64.
		return IsEqual(v, wantVal)
	case string:
		// A float64 round trip can lose a fraction or change an integer above 2^53.
		s := strings.TrimSpace(v)
		if s == "" {
			break // keep mathutil.Int64's handling of empty strings
		}
		whole, frac, decimal := strings.Cut(s, ".")
		if decimal {
			if frac == "" || strings.Trim(frac, "0") != "" {
				return false
			}
			if whole == "" || whole == "+" || whole == "-" {
				return wantVal == 0 // .0, +.0, -.0
			}
		}
		n, err := strconv.ParseInt(whole, 10, 64)
		return err == nil && n == wantVal
	}

	intVal, err := mathutil.Int64(val)
	if err != nil {
		return false
	}

	return intVal == wantVal
}

// Gt check value greater dst value.
//
// only check for: int(X), uint(X), float(X), string.
func Gt(val, minVal any) bool { return ivalidators.Gt(fieldval.New("", val), minVal) }

// Gte check value greater or equal dst value
// only check for: int(X), uint(X), float(X), string.
func Gte(val, minVal any) bool { return ivalidators.Gte(fieldval.New("", val), minVal) }

// Min check value greater or equal dst value, alias Gte()
// only check for: int(X), uint(X), float(X), string.
func Min(val, minVal any) bool { return ivalidators.Min(fieldval.New("", val), minVal) }

// Lt less than dst value.
// only check for: int(X), uint(X), float(X).
func Lt(val, maxVal any) bool { return ivalidators.Lt(fieldval.New("", val), maxVal) }

// Lte less than or equal dst value.
// only check for: int(X), uint(X), float(X).
func Lte(val, maxVal any) bool { return ivalidators.Lte(fieldval.New("", val), maxVal) }

// Max less than or equal dst value, alias Lte()
// only check for: int(X), uint(X), float(X).
func Max(val, maxVal any) bool { return ivalidators.Max(fieldval.New("", val), maxVal) }

// Between value in the given range (inclusive).
// only check for: int(X), uint(X), float(X), string.
func Between(val, minVal, maxVal any) bool {
	return ivalidators.Between(fieldval.New("", val), minVal, maxVal)
}

/*************************************************************
 * region global: array, slice, map validators
 *************************************************************/

// Enum value(int(X),string) should be in the given enum(strings, ints, uints).
func Enum(val, enum any) bool { return ivalidators.Enum(fieldval.New("", val), enum) }

// NotIn value should be not in the given enum(strings, ints, uints).
func NotIn(val, enum any) bool { return ivalidators.NotIn(fieldval.New("", val), enum) }

/*************************************************************
 * region global: length validators
 *************************************************************/

// Length equal check for string, array, slice, map
func Length(val any, wantLen int) bool { return ivalidators.Length(fieldval.New("", val), wantLen) }

// MinLength check for string, array, slice, map
func MinLength(val any, minLen int) bool {
	return ivalidators.MinLength(fieldval.New("", val), minLen)
}

// MaxLength check for string, array, slice, map
func MaxLength(val any, maxLen int) bool {
	return ivalidators.MaxLength(fieldval.New("", val), maxLen)
}

// ByteLength check string's length
func ByteLength(str string, minLen int, maxLen ...int) bool {
	strLen := len(str)

	// only min length check.
	if len(maxLen) == 0 {
		return strLen >= minLen
	}

	// min and max length check
	return strLen >= minLen && strLen <= maxLen[0]
}

// RuneLength check string's length (including multibyte strings)
func RuneLength(val any, minLen int, maxLen ...int) bool {
	str, isString := val.(string)
	if !isString {
		rv := reflectx.RemoveValuePtr(reflect.ValueOf(val))
		if rv.Kind() != reflect.String {
			return false
		}
		str = rv.String()
	}

	// strLen := len([]rune(str))
	strLen := utf8.RuneCountInString(str)

	// only min length check.
	if len(maxLen) == 0 {
		return strLen >= minLen
	}

	// min and max length check
	return strLen >= minLen && strLen <= maxLen[0]
}

// StringLength check string's length (including multibyte strings)
func StringLength(val any, minLen int, maxLen ...int) bool {
	return RuneLength(val, minLen, maxLen...)
}

/*************************************************************
 * global: date/time validators
 *************************************************************/

// IsDate check value is an date string.
func IsDate(srcDate string, layouts ...string) bool {
	_, err := strutil.ToTime(srcDate, layouts...)
	return err == nil
}

// DateFormat check
func DateFormat(s string, layout string) bool {
	_, err := time.Parse(layout, s)
	return err == nil
}

// DateEquals check.
// Usage:
// 	DateEquals(val, "2017-05-12")
// func DateEquals(srcDate, dstDate string) bool {
// 	return false
// }

// BeforeDate check
func BeforeDate(srcDate, dstDate string) bool {
	st, err := strutil.ToTime(srcDate)
	if err != nil {
		return false
	}

	dt, err := strutil.ToTime(dstDate)
	if err != nil {
		return false
	}

	return st.Before(dt)
}

// BeforeOrEqualDate check
func BeforeOrEqualDate(srcDate, dstDate string) bool {
	st, err := strutil.ToTime(srcDate)
	if err != nil {
		return false
	}

	dt, err := strutil.ToTime(dstDate)
	if err != nil {
		return false
	}

	return st.Before(dt) || st.Equal(dt)
}

// AfterOrEqualDate check
func AfterOrEqualDate(srcDate, dstDate string) bool {
	st, err := strutil.ToTime(srcDate)
	if err != nil {
		return false
	}

	dt, err := strutil.ToTime(dstDate)
	if err != nil {
		return false
	}

	return st.After(dt) || st.Equal(dt)
}

// AfterDate check
func AfterDate(srcDate, dstDate string) bool {
	st, err := strutil.ToTime(srcDate)
	if err != nil {
		return false
	}

	dt, err := strutil.ToTime(dstDate)
	if err != nil {
		return false
	}

	return st.After(dt)
}
