package validate

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gookit/goutil/x/assert"
)

// definedState has its own String(), which the number and numeric rules check.
type definedState int

func (s definedState) String() string {
	if s == 1 {
		return "active"
	}
	return "42"
}

// The int_eq, number and numeric rules used to fail for a value of a defined type
// (eg. type Age int), as they only converted the predeclared types.
func TestNumberRules_DefinedTypeValue(t *testing.T) {
	i, s := definedInt(18), definedStr("18")
	var nilInt *definedInt

	for _, tt := range []struct {
		val  any
		rule string
		want bool
	}{
		{i, "int_eq:18", true},
		{&i, "int_eq:18", true},
		{i, "int_eq:19", false},
		{definedInt(0), "int_eq:0", true},
		{definedInt8(-3), "int_eq:-3", true},
		{definedUint64(3), "int_eq:3", true},
		{definedUint64(1 << 63), "int_eq:0", false},
		{s, "int_eq:18", true},
		{definedStr("abc"), "int_eq:0", false},
		{definedFloat64(18), "int_eq:18", true},
		{definedFloat64(18.9), "int_eq:18", false},
		{definedFloat32(18.5), "int_eq:18", false},
		{definedStr("17.5"), "int_eq:18", false},
		{definedBool(true), "int_eq:1", false},
		{nilInt, "int_eq:18", false},

		{i, "number", true},
		{&i, "number", true},
		{definedInt(0), "number", true},
		{definedUint64(3), "number", true},
		{definedInt(-1), "number", false},
		{definedFloat64(18), "number", true},
		{definedFloat64(1.5), "number", false},
		{s, "number", true},
		{definedStr("1a"), "number", false},
		{definedBool(true), "number", false},
		{nilInt, "number", false},

		{i, "numeric", true},
		{&i, "numeric", true},
		{definedInt(0), "numeric", true},
		{definedUint64(3), "numeric", true},
		{definedInt(-1), "numeric", false},
		{definedFloat64(18), "numeric", true},
		{definedFloat64(1.5), "numeric", false},
		{s, "numeric", true},
		{definedStr("1a"), "numeric", false},
		{definedBool(true), "numeric", false},
		{nilInt, "numeric", false},

		// int_eq compares the number of a type with its own String()
		{definedState(1), "int_eq:1", true},
		{definedState(1), "int_eq:42", false},
		// number and numeric check its text, as before
		{definedState(1), "number", false},
		{definedState(1), "numeric", false},
		{definedState(-1), "number", true},
		{definedState(-1), "numeric", true},
		// a type with its own Int64() is left as is
		{centAmount(1850), "number", false},
		{centAmount(1850), "numeric", false},
		{json.Number("18"), "int_eq:18", true},
		{json.Number("18"), "number", true},
		{json.Number("18"), "numeric", true},
		{centAmount(1850), "int_eq:1850", true},
		{18 * time.Nanosecond, "int_eq:18", true},
		{18 * time.Nanosecond, "number", true},
	} {
		assert.Eq(t, tt.want, Val(tt.val, tt.rule) == nil, "%T(%v) %s", tt.val, tt.val, tt.rule)
	}
}

func TestNumberRules_DefinedTypeStruct(t *testing.T) {
	type User struct {
		Status definedInt    `validate:"required|int_eq:2"`
		Level  definedUint64 `validate:"number"`
		Code   *definedStr   `validate:"required|numeric"`
	}

	code := definedStr("0042")
	v := Struct(&User{Status: 2, Level: 1, Code: &code})
	assert.True(t, v.Validate(), v.Errors.String())

	code = "42x"
	v = Struct(&User{Status: 3, Level: 1, Code: &code})
	v.StopOnError = false
	assert.False(t, v.Validate())
	assert.True(t, v.Errors.HasField("Status"))
	assert.False(t, v.Errors.HasField("Level"))
	assert.True(t, v.Errors.HasField("Code"))
}

func TestNumberRules_DefinedTypeList(t *testing.T) {
	for _, rule := range []string{"int_eq:18", "number", "numeric"} {
		v := Map(map[string]any{"list": []definedInt{18, 18}})
		v.StringRule("list.*", rule)
		assert.True(t, v.Validate(), rule)

		v = Map(map[string]any{"list": []definedInt{18, -1}})
		v.StringRule("list.*", rule)
		assert.False(t, v.Validate(), rule)
	}
}

func TestNumberFuncs_DefinedTypeValue(t *testing.T) {
	assert.True(t, IntEqual(definedInt(5), 5))
	assert.False(t, IntEqual(definedInt(5), 6))
	assert.True(t, IsNumber(definedInt(5)))
	assert.True(t, IsNumeric(definedInt(5)))
}
