package validate

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/gookit/goutil/x/assert"
)

type (
	definedInt8    int8
	definedUint64  uint64
	definedFloat32 float32
	definedFloat64 float64
)

// The compare rules used to fail for every number or string of a defined type,
// as mathutil only converts the predeclared types.
func TestCompareRules_DefinedTypeValue(t *testing.T) {
	i, f, s := definedInt(18), definedFloat64(9.5), definedStr("b")
	var nilInt *definedInt

	for _, tt := range []struct {
		val  any
		rule string
		want bool
	}{
		{i, "gt:17", true},
		{i, "gt:18", false},
		{i, "gte:18", true},
		{i, "gte:19", false},
		{i, "min:18", true},
		{i, "min:19", false},
		{i, "lt:19", true},
		{i, "lt:18", false},
		{i, "lte:18", true},
		{i, "lte:17", false},
		{i, "max:18", true},
		{i, "max:17", false},
		{i, "between:1,18", true},
		{i, "between:1,17", false},
		{i, "gt:17.5", true},
		{i, "gt:18.5", false},
		{&i, "min:18", true},
		{&i, "min:19", false},
		{definedInt8(-3), "max:-3", true},
		{definedInt8(-3), "min:-2", false},
		{definedUint64(math.MaxInt64 + 6), "gt:9223372036854775812", true},
		{definedUint64(math.MaxInt64 + 6), "max:100", false},
		{f, "min:9.5", true},
		{f, "min:9.6", false},
		{&f, "max:9.5", true},
		{&f, "max:9.4", false},
		{definedFloat32(1.5), "between:1,2", true},
		{definedFloat32(1.5), "gt:1.5", false},
		{s, "gt:a", true},
		{s, "gt:c", false},
		{&s, "lt:c", true},
		{&s, "lt:a", false},
		{i, "min:abc", false},
		// these were compared before and still are
		{time.Second, "min:1000000000", true},
		{time.Second, "gt:1000000000", false},
		{json.Number("18"), "min:18", true},
		{json.Number("18"), "min:19", false},
		{nilInt, "required|min:1", false},
	} {
		v := Map(map[string]any{"f": tt.val})
		v.StringRule("f", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), "%T %s", tt.val, tt.rule)
	}
}

func TestCompareRules_DefinedTypeStructField(t *testing.T) {
	type period struct {
		Start definedInt     `validate:"required|min:1"`
		End   definedInt     `validate:"required|gtField:Start"`
		Price definedFloat64 `validate:"gt:0|lteField:Limit"`
		Limit float64
	}

	assert.True(t, Struct(&period{Start: 1, End: 2, Price: 9.5, Limit: 9.5}).Validate())

	v := Struct(&period{Start: 0, End: 2, Price: 9.5, Limit: 10})
	assert.False(t, v.Validate())
	assert.True(t, v.Errors.HasField("Start"))

	v = Struct(&period{Start: 2, End: 2, Price: 9.5, Limit: 10})
	assert.False(t, v.Validate())
	assert.True(t, v.Errors.HasField("End"))

	v = Struct(&period{Start: 1, End: 2, Price: 9.5, Limit: 9})
	assert.False(t, v.Validate())
	assert.True(t, v.Errors.HasField("Price"))
}

func TestCompareFuncs_DefinedType(t *testing.T) {
	assert.True(t, Gt(definedInt(2), 1))
	assert.True(t, Gt(2, definedInt(1)))
	assert.False(t, Gt(definedInt(2), definedInt(2)))
	assert.True(t, Lte(definedFloat64(1.5), definedFloat64(1.5)))
	assert.False(t, Gt(definedInt(2), nil))
}
