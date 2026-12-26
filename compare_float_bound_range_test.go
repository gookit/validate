package validate

import (
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// TestCompareFloatBoundBeyondInt64 checks an integer value against an integral
// float bound that int64 cannot hold. The bound used to be converted to int64,
// which wrapped or saturated depending on the platform, so `Max(5, 1e19)` failed
// and `Gt(5, 1e19)` could pass.
func TestCompareFloatBoundBeyondInt64(t *testing.T) {
	big, neg := 1e19, -1e19

	assert.True(t, Lt(5, big))
	assert.True(t, Lte(5, big))
	assert.True(t, Max(5, big))
	assert.False(t, Gt(5, big))
	assert.False(t, Gte(5, big))
	assert.False(t, Min(5, big))
	assert.True(t, Between(5, 0, big))
	assert.True(t, Between(5, neg, 10))

	assert.True(t, Gt(5, neg))
	assert.False(t, Lt(5, neg))
	assert.True(t, Gt(int64(math.MinInt64), neg))

	assert.True(t, Lt(5, float32(1e30)))
	assert.True(t, Lt(5, math.Inf(1)))
	assert.False(t, Lt(5, math.Inf(-1)))
	assert.False(t, Lt(5, math.NaN()))

	// MaxInt64 is 2^63-1, one below the float64 2^63
	assert.True(t, Lt(int64(math.MaxInt64), float64(1<<63)))
	assert.False(t, Gte(int64(math.MaxInt64), float64(1<<63)))
	assert.True(t, Lt(uint64(math.MaxUint64), 1e20))

	v := Map(map[string]any{"n": 5, "limit": big})
	v.StringRule("n", "ltField:limit")
	assert.True(t, v.Validate())
}
