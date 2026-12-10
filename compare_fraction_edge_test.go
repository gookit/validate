package validate

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// namedInt is not one of the concrete types the compare fast path accepts, so it
// must keep the pre-existing behaviour (mathutil cannot convert it at all).
type namedInt int

// TestCompareRulesFractionalBoundEdge covers the bound forms around the
// fractional-bound path of gt/gte/lt/lte/between: which ones it has to recognize
// and which ones must stay on the integer comparison.
func TestCompareRulesFractionalBoundEdge(t *testing.T) {
	// whitespace around a fractional rule argument
	v := Map(map[string]any{"num": 2})
	v.StringRule("num", "gt: 1.5 ")
	assert.True(t, v.Validate())

	// a float32 / json.Number bound carries a fraction too
	assert.True(t, Gt(2, float32(1.5)))
	assert.True(t, Gt(2, json.Number("1.5")))
	assert.False(t, Min(1, json.Number("1.5")))

	// an integral float bound is compared as an integer, as before
	assert.True(t, Max(2, 2.0))
	assert.False(t, Max(3, 2.5))

	// an exponent bound is still not understood by mathutil.ToInt64, and the
	// fractional path does not change that (1e3 has no fraction to keep)
	assert.False(t, Max(999, "1e3"))
	assert.True(t, Max(999, 1e3))

	// a named int type stays on the old path, where the comparison yields false
	assert.False(t, Gt(namedInt(2), "1.5"))

	// a uint64 above MaxInt64 has no int64 form, so an integral bound still gives
	// false (goutil v0.10.0 reports the overflow); a fractional bound is compared
	// as a float and does answer
	assert.False(t, Gt(uint64(math.MaxUint64), "1"))
	assert.True(t, Gt(uint64(math.MaxUint64), "1.5"))
}
