package validate

import (
	"fmt"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// TestCompareRulesIntFieldFractionalArg checks the gt/min/lt/max/between rules on an
// integer field with a rule argument that has a fraction, eg. "gt:1.5". The argument
// used to be converted to an int64 first, which rounds "1.5" to 2.
func TestCompareRulesIntFieldFractionalArg(t *testing.T) {
	two := 2
	tests := []struct {
		val  any
		rule string
		want bool
	}{
		{2, "gt:1.5", true},
		{1, "gt:1.5", false},
		{2, "min:1.5", true},
		{1, "min:1.4", false},
		{1, "lt:1.4", true},
		{2, "lt:1.5", false},
		{1, "max:1.5", true},
		{2, "max:1.5", false},
		{-2, "lt:-1.5", true},
		{-1, "min:-0.5", false},
		{1, "between:0.5,1.5", true},
		{2, "between:0.5,1.5", false},
		{int8(2), "gt:1.5", true},
		{int64(2), "max:1.5", false},
		{uint(2), "gt:1.5", true},
		{uint32(2), "max:1.5", false},
		{&two, "gt:1.5", true},
		{&two, "max:1.5", false},
		// integer arguments are compared as before
		{2, "gt:1", true},
		{2, "max:2", true},
		{2, "max:1", false},
	}

	for _, tt := range tests {
		v := Map(map[string]any{"num": tt.val})
		v.StringRule("num", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), fmt.Sprintf("%s on %T(%v)", tt.rule, tt.val, tt.val))
	}

	// the same for the functions, with a float argument (it used to be truncated)
	assert.False(t, Min(1, 1.5))
	assert.True(t, Lt(1, 1.5))
	assert.True(t, Gte(2, 1.5))
	assert.False(t, Lte(2, 1.5))
	assert.True(t, Between(1, 0.5, 1.5))

	// struct field with the rule in a tag
	type item struct {
		Qty int `validate:"max:2.5"`
	}
	assert.True(t, Struct(&item{Qty: 2}).Validate())
	assert.False(t, Struct(&item{Qty: 3}).Validate())
}
