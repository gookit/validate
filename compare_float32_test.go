package validate

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// TestCompareRulesFloat32Field checks the gt/min/lt/max/between rules on a float32
// field with an argument that float32 cannot hold exactly, eg. "max:0.3". The argument
// used to be parsed as a float64, which is slightly below the float32 0.3.
func TestCompareRulesFloat32Field(t *testing.T) {
	type rate float32
	val := float32(0.3)

	tests := []struct {
		val  any
		rule string
		want bool
	}{
		{val, "max:0.3", true},
		{val, "lte:0.3", true},
		{val, "min:0.3", true},
		{val, "gte:0.3", true},
		{val, "gt:0.3", false},
		{val, "lt:0.3", false},
		{val, "between:0.1,0.3", true},
		{val, "range:0.3,0.5", true},
		// float32 0.7 is below the float64 0.7
		{float32(0.7), "min:0.7", true},
		{float32(0.7), "lt:0.7", false},
		{float32(-0.3), "min:-0.3", true},
		{&val, "max:0.3", true},
		{rate(0.3), "max:0.3", true},
		// other values and arguments are compared as before
		{float32(0.31), "max:0.3", false},
		{float32(0.29), "min:0.3", false},
		{float32(1.5), "gt:1", true},
		{float32(1.5), "max:1e39", true},
		{float32(1.5), "max:abc", false},
		{0.3, "max:0.3", true},
	}

	for _, tt := range tests {
		v := Map(map[string]any{"num": tt.val})
		v.StringRule("num", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), fmt.Sprintf("%s on %T(%v)", tt.rule, tt.val, tt.val))
		assert.Eq(t, tt.want, Val(tt.val, tt.rule) == nil, fmt.Sprintf("Val: %s on %T(%v)", tt.rule, tt.val, tt.val))
	}

	// struct field with the rule in a tag
	type item struct {
		Discount float32 `validate:"max:0.3"`
	}
	assert.True(t, Struct(&item{Discount: 0.3}).Validate())
	assert.False(t, Struct(&item{Discount: 0.31}).Validate())
}
