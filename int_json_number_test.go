package validate_test

import (
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

// a JSON number decodes into a float64
func TestIntRules_JSONNumber(t *testing.T) {
	for _, tt := range []struct {
		json string
		rule string
		want bool
	}{
		{`{"n": 5}`, "int", true},
		{`{"n": 5.0}`, "int", true},
		{`{"n": -5}`, "int", true},
		{`{"n": 0}`, "required|int", true},
		{`{"n": 5.5}`, "int", false},
		{`{"n": "5"}`, "int", false},
		{`{"n": true}`, "int", false},

		{`{"n": 5}`, "int:5", true},
		{`{"n": 5}`, "int:6", false},
		{`{"n": 5}`, "int:1,5", true},
		{`{"n": 5}`, "int:1,4", false},
		{`{"n": -5}`, "int:-9,-1", true},
		{`{"n": 5.5}`, "int:1,9", false},

		{`{"n": 5}`, "uint", true},
		{`{"n": 0}`, "required|uint", true},
		{`{"n": -5}`, "uint", false},
		{`{"n": 5.5}`, "uint", false},
	} {
		t.Run(tt.rule+" "+tt.json, func(t *testing.T) {
			data, err := validate.FromJSON(tt.json)
			assert.NoErr(t, err)

			v := data.Create()
			v.StringRule("n", tt.rule)
			assert.Eq(t, tt.want, v.Validate(), v.Errors.String())
		})
	}
}

// the elements of a JSON array are checked one by one
func TestIntRules_JSONArray(t *testing.T) {
	for json, want := range map[string]bool{
		`{"ids": [1, 2, 3]}`:   true,
		`{"ids": [1, 2.5, 3]}`: false,
		`{"ids": [1, -2, 3]}`:  false,
	} {
		data, err := validate.FromJSON(json)
		assert.NoErr(t, err)

		v := data.Create()
		v.StringRule("ids.*", "uint")
		assert.Eq(t, want, v.Validate(), json)
	}
}

func TestIsIntIsUint_Float(t *testing.T) {
	type score float64
	f := 5.0

	for _, tt := range []struct {
		name     string
		val      any
		wantInt  bool
		wantUint bool
	}{
		{"float64", 5.0, true, true},
		{"float32", float32(5), true, true},
		{"negative", -5.0, true, false},
		{"zero", 0.0, true, true},
		{"defined type", score(5), true, true},
		{"defined type with a fraction", score(5.5), false, false},
		{"fraction", 5.5, false, false},
		{"float32 fraction", float32(5.5), false, false},
		{"MinInt64", float64(math.MinInt64), true, false},
		{"below MinInt64", -math.Ldexp(1, 64), false, false},
		{"2^62", math.Ldexp(1, 62), true, true},
		{"2^63, above MaxInt64", math.Ldexp(1, 63), false, false},
		{"NaN", math.NaN(), false, false},
		{"+Inf", math.Inf(1), false, false},
		{"-Inf", math.Inf(-1), false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.wantInt, validate.IsInt(tt.val), "IsInt")
			assert.Eq(t, tt.wantUint, validate.IsUint(tt.val), "IsUint")
			assert.Eq(t, tt.wantInt, validate.Val(tt.val, "int") == nil, "int rule")
			assert.Eq(t, tt.wantUint, validate.Val(tt.val, "uint") == nil, "uint rule")
		})
	}

	assert.True(t, validate.IsInt(&f))
	assert.NoErr(t, validate.Val(&f, "int:1,9"))
	assert.NoErr(t, validate.Val(&f, "uint"))
}
