package validate_test

import (
	"testing"

	"github.com/gookit/validate/v2"
)

func TestContainsRulesCompareWithElementType(t *testing.T) {
	tests := []struct {
		value any
		rule  string
		want  bool
	}{
		{[]int{1, 2}, "contains:2", true},
		{[]int{1, 2}, "contains:3", false},
		{[2]uint8{1, 2}, "contains:2", true},
		{[]any{float64(1), "go"}, "contains:1", true}, // a JSON array
		{[]any{float64(1), "go"}, "contains:go", true},
		{[]float64{1.5}, "contains:1.5", true},
		{map[int]string{7: "a"}, "contains:7", true},
		{[]string{"1"}, "contains:1", true},
		{[]int{1, 2}, "not_contains:2", false},
		{[]int{1, 2}, "not_contains:3", true},
		{map[int]string{7: "a"}, "not_contains:7", false},
		{[]string{"go"}, "not_contains:go", false},
		{345, "not_contains:3", false}, // not a list
	}

	for _, tt := range tests {
		v := validate.Map(map[string]any{"value": tt.value})
		v.StringRule("value", tt.rule)
		if got := v.Validate(); got != tt.want {
			t.Errorf("%s on %T(%v): got %v, want %v", tt.rule, tt.value, tt.value, got, tt.want)
		}
	}
}
