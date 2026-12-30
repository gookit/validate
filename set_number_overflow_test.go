package validate

import (
	"fmt"
	"math"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestStructData_Set_numberOverflow(t *testing.T) {
	type level uint8
	type nums struct {
		I8    int8
		I64   int64
		U8    uint8
		U64   uint64
		F32   float32
		Level level
		Ptr   *int16
	}

	tests := []struct {
		field string
		val   any
		ok    bool
	}{
		{"I8", 127, true},
		{"I8", 128, false},
		{"I8", -128, true},
		{"I8", -129, false},
		{"I8", uint(128), false},
		{"I8", 127.9, true}, // the fraction is cut
		{"I8", 128.0, false},
		{"I8", -128.9, true},
		{"I64", uint64(math.MaxInt64), true},
		{"I64", uint64(math.MaxInt64) + 1, false},
		{"I64", float64(math.MinInt64), true},
		{"I64", float64(math.MaxInt64), false}, // rounded up to 1<<63
		{"I64", math.NaN(), false},
		{"I64", math.Inf(-1), false},
		{"U8", 255, true},
		{"U8", 256, false},
		{"U8", -1, false},
		{"U8", uint16(256), false},
		{"U64", -1, false},
		{"U64", int64(math.MaxInt64), true},
		{"U64", -0.5, true},
		{"U64", -1.0, false},
		{"U64", float64(math.MaxUint64), false}, // rounded up to 1<<64
		{"F32", math.MaxFloat32, true},
		{"F32", 1e39, false},
		{"F32", math.Inf(1), true},
		{"F32", int64(math.MaxInt64), true},
		{"Level", 255, true},
		{"Level", 256, false},
		{"Ptr", -32768, true},
		{"Ptr", 32768, false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s=%v", tt.field, tt.val), func(t *testing.T) {
			u := &nums{I8: 1, I64: 1, U8: 1, U64: 1, F32: 1, Level: 1, Ptr: new(int16)}
			d, err := FromStruct(u)
			assert.NoErr(t, err)

			_, err = d.Set(tt.field, tt.val)
			if tt.ok {
				assert.NoErr(t, err)
				return
			}
			assert.ErrSubMsg(t, err, "value overflow")
			// the field is left as it was
			assert.Eq(t, nums{I8: 1, I64: 1, U8: 1, U64: 1, F32: 1, Level: 1, Ptr: u.Ptr}, *u)
			assert.Eq(t, int16(0), *u.Ptr)
		})
	}
}

func TestFilter_numberOverflow(t *testing.T) {
	type user struct {
		Score int8
	}

	u := &user{Score: 100}
	v := Struct(u)
	v.AddFilter("double", func(n int8) int { return int(n) * 2 })
	v.FilterRule("Score", "double")
	v.StringRule("Score", "min:1|max:200")

	assert.False(t, v.Validate())
	assert.StrContains(t, v.Errors.String(), "value overflow int8. val: 200")
	assert.Eq(t, int8(100), u.Score)
}
