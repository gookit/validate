package validate_test

import (
	"math"
	"testing"

	"github.com/gookit/validate/v2"
)

func TestEqRulesCompareWithFieldType(t *testing.T) {
	tests := []struct {
		value any
		rule  string
		want  bool
	}{
		{18, "eq:18", true},
		{17, "eq:18", false},
		{int8(18), "eq:18", true},
		{uint(3), "eq:3", true},
		{float64(18), "eq:18", true}, // a JSON number
		{1.5, "eq:1.5", true},
		{float32(0.1), "eq:0.1", true},
		{2, "eq:1.5", false},
		{true, "eq:true", true},
		{"tom", "eq:tom", true},
		{18, "ne:18", false},
		{17, "ne:18", true},
		{1.5, "ne:1.5", false},
		{true, "ne:true", false},
		{"tom", "ne:tom", false},
	}

	for _, tt := range tests {
		v := validate.Map(map[string]any{"value": tt.value})
		v.StringRule("value", tt.rule)
		if got := v.Validate(); got != tt.want {
			t.Errorf("%s on %T(%v): got %v, want %v", tt.rule, tt.value, tt.value, got, tt.want)
		}
	}

	type user struct {
		Age  int  `validate:"eq:18"`
		Role *int `validate:"ne:2"`
	}
	role := 1
	if v := validate.Struct(&user{Age: 18, Role: &role}); !v.Validate() {
		t.Errorf("struct with Age 18 and Role 1: %s", v.Errors)
	}
	role = 2
	if v := validate.Struct(&user{Age: 18, Role: &role}); v.Validate() {
		t.Error("ne:2 passed for a Role of 2")
	}
}

// JSON decodes a number to a float64, so it has to equal an integer argument.
func TestEqualIntAndFloat(t *testing.T) {
	tests := []struct {
		a, b any
		want bool
	}{
		{float64(5), 5, true},
		{float64(5), uint8(5), true},
		{float32(-5), int64(-5), true},
		{5.5, 5, false},
		{5.5, uint(5), false},
		{float64(-5), uint(5), false},
		{float64(1 << 53), int64(1<<53 + 1), false},
		{float64(1 << 63), int64(math.MaxInt64), false},
		{float64(1 << 63), uint64(1 << 63), true},
		{float64(1 << 63), uint64(math.MaxUint64), false},
		{math.Inf(1), uint64(math.MaxUint64), false},
		{math.NaN(), 0, false},
	}
	for _, tt := range tests {
		if got := validate.IsEqual(tt.a, tt.b); got != tt.want {
			t.Errorf("IsEqual(%T(%v), %T(%v)): got %v, want %v", tt.a, tt.a, tt.b, tt.b, got, tt.want)
		}
		if got := validate.IsEqual(tt.b, tt.a); got != tt.want {
			t.Errorf("IsEqual(%T(%v), %T(%v)): got %v, want %v", tt.b, tt.b, tt.a, tt.a, got, tt.want)
		}
	}

	data, err := validate.FromJSON(`{"age": 5}`)
	if err != nil {
		t.Fatal(err)
	}
	v := data.Create()
	v.AddRule("age", "eq", 5)
	if !v.Validate() {
		t.Errorf("eq 5 on the JSON number 5: %s", v.Errors)
	}
	v = data.Create()
	v.AddRule("age", "ne", 5)
	if v.Validate() {
		t.Error("ne 5 passed for the JSON number 5")
	}

	type order struct {
		Paid  float64
		Total int `validate:"eq_field:Paid"`
	}
	if v := validate.Struct(&order{Paid: 5, Total: 5}); !v.Validate() {
		t.Errorf("eq_field on an int and a float64 of 5: %s", v.Errors)
	}
}
