package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestFieldCompareRulesPointerDstField(t *testing.T) {
	one, two, half := 1, 2, 1.5
	low, high := "a", "b"

	for _, tt := range []struct {
		name string
		data map[string]any
		rule string
		want bool
	}{
		{"gt_field: greater", map[string]any{"a": &one, "b": 2}, "gt_field:a", true},
		{"gt_field: equal", map[string]any{"a": &two, "b": 2}, "gt_field:a", false},
		{"gte_field: equal", map[string]any{"a": &two, "b": 2}, "gte_field:a", true},
		{"gte_field: less", map[string]any{"a": &two, "b": 1}, "gte_field:a", false},
		{"lt_field: less", map[string]any{"a": &two, "b": 1}, "lt_field:a", true},
		{"lt_field: equal", map[string]any{"a": &one, "b": 1}, "lt_field:a", false},
		{"lte_field: equal", map[string]any{"a": &one, "b": 1}, "lte_field:a", true},
		{"lte_field: greater", map[string]any{"a": &one, "b": 2}, "lte_field:a", false},

		{"both pointers", map[string]any{"a": &one, "b": &two}, "gt_field:a", true},
		{"pointer to a fraction", map[string]any{"a": &half, "b": 1}, "lt_field:a", true},
		{"pointer to a fraction, not less", map[string]any{"a": &half, "b": 2}, "lt_field:a", false},
		{"pointer to a string", map[string]any{"a": &low, "b": high}, "gt_field:a", true},
		{"nil pointer", map[string]any{"a": (*int)(nil), "b": 2}, "gt_field:a", false},
		{"nil pointer, lte", map[string]any{"a": (*int)(nil), "b": 2}, "lte_field:a", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := validate.Map(tt.data)
			v.StringRule("b", tt.rule)
			assert.Eq(t, tt.want, v.Validate())
			if !tt.want {
				assert.NotEmpty(t, v.Errors.Field("b"))
			}
		})
	}
}

func TestFieldCompareRulesPointerDstStructField(t *testing.T) {
	two := 2

	type form struct {
		Min   *int
		Max   int `validate:"gte_field:Min"`
		Below int `validate:"lt_field:Min"`
	}

	assert.True(t, validate.Struct(&form{Min: &two, Max: 2, Below: 1}).Validate())

	v := validate.Struct(&form{Min: &two, Max: 1, Below: 1})
	assert.False(t, v.Validate())
	assert.NotEmpty(t, v.Errors.Field("Max"))

	v = validate.Struct(&form{Min: &two, Max: 2, Below: 2})
	assert.False(t, v.Validate())
	assert.NotEmpty(t, v.Errors.Field("Below"))
}
