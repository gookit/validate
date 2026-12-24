package validate

import (
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// Numbers above MaxInt64 used to fail every compare rule, as they have no int64 form.
func TestCompareLargeUint(t *testing.T) {
	large := uint64(math.MaxInt64) + 6 // 9223372036854775813
	for _, tt := range []struct {
		val  any
		rule string
		want bool
	}{
		{large, "min:1", true},
		{large, "gt:-1", true},
		{large, "max:100", false},
		{large, "lt:100", false},
		{large, "between:1,18446744073709551615", true},
		{large, "between:1,100", false},
		{&large, "min:1", true},
		{uint(large), "min:1", true},
		// both sides are large and differ by one
		{large, "gte:9223372036854775813", true},
		{large, "gt:9223372036854775813", false},
		{large, "gt:9223372036854775812", true},
		{large, "lte:9223372036854775812", false},
		{large, "lt:9223372036854775814", true},
		// only the bound is large
		{1, "max:18446744073709551615", true},
		{-1, "lt:9223372036854775808", true},
		{uint8(1), "min:9223372036854775808", false},
		{uint64(math.MaxInt64), "lt:9223372036854775808", true},
		// not a number
		{large, "min:abc", false},
		{large, "max:abc", false},
	} {
		v := Map(map[string]any{"id": tt.val})
		v.StringRule("id", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), tt.rule)
	}

	assert.True(t, Gt(large, 1.0))
	assert.True(t, Lt(large, 1e19))
	assert.True(t, Lt(1, large))
	assert.False(t, Gt(large, nil))
	assert.False(t, Lt(large, math.NaN()))

	type window struct {
		From uint64 `validate:"required|min:1"`
		To   uint64 `validate:"gtField:From"`
	}
	assert.True(t, Struct(&window{From: large, To: large + 1}).Validate())
	assert.False(t, Struct(&window{From: large + 1, To: large}).Validate())
	assert.False(t, Struct(&window{From: large, To: 1}).Validate())
}
