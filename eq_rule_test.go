package validate_test

import (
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
