package validate

import (
	"encoding/json"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

type definedBool bool

// The int, uint, float, string and bool rules used to fail for every value of a
// defined type, as they only matched the predeclared types.
func TestTypeRules_DefinedTypeValue(t *testing.T) {
	i, f, s, b := definedInt(18), definedFloat64(9.5), definedStr("golang"), definedBool(false)
	var nilInt *definedInt

	for _, tt := range []struct {
		val  any
		rule string
		want bool
	}{
		{i, "int", true},
		{&i, "int", true},
		{definedInt8(-3), "int", true},
		{definedUint64(3), "int", true},
		{i, "int:18", true},
		{i, "int:19", false},
		{i, "int:1,18", true},
		{i, "int:1,17", false},
		{f, "int", false},
		{s, "int", false},

		{i, "uint", true},
		{&i, "uint", true},
		{definedUint64(3), "uint", true},
		{definedInt(-1), "uint", false},
		{definedStr("12"), "uint", true},
		{definedStr("-12"), "uint", false},

		{f, "float", true},
		{&f, "float", true},
		{definedFloat32(1.5), "float", true},
		{definedStr("1.5"), "float", true},
		{definedStr("1.x"), "float", false},
		{i, "float", false},

		{s, "string", true},
		{&s, "string", true},
		{s, "string:6", true},
		{s, "string:7", false},
		{s, "string:1,6", true},
		{s, "string:1,5", false},
		{i, "string", false},

		{definedBool(true), "bool", true},
		{&b, "bool", true},
		{definedStr("yes"), "bool", true},
		{definedStr("maybe"), "bool", false},
		{i, "bool", false},

		{nilInt, "int", false},
		// a type with its own Int64() and Float64() is not a plain string
		{json.Number("12"), "string", false},
		{json.Number("12"), "int", false},
	} {
		assert.Eq(t, tt.want, Val(tt.val, tt.rule) == nil, "%T(%v) %s", tt.val, tt.val, tt.rule)
	}
}

func TestTypeRules_DefinedTypeStruct(t *testing.T) {
	type User struct {
		Status definedInt    `validate:"required|int:1,3"`
		Level  definedUint64 `validate:"uint"`
		Role   *definedStr   `validate:"required|string:2,5"`
		Active definedBool   `validate:"bool"`
	}

	role := definedStr("admin")
	v := Struct(&User{Status: 2, Level: 1, Role: &role})
	assert.True(t, v.Validate(), v.Errors.String())

	v = Struct(&User{Status: 4, Level: 1, Role: &role})
	assert.False(t, v.Validate())
	assert.True(t, v.Errors.HasField("Status"))
}

func TestTypeFuncs_DefinedTypeValue(t *testing.T) {
	assert.True(t, IsInt(definedInt(5), 1, 5))
	assert.True(t, IsUint(definedInt(5)))
	assert.True(t, IsFloat(definedFloat64(1)))
	assert.True(t, IsString(definedStr("ab"), 1, 2))
	assert.True(t, IsBool(definedBool(false)))
}
