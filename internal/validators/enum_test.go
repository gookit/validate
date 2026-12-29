package validators

import (
	"testing"

	"github.com/gookit/goutil/x/assert"

	"github.com/gookit/validate/v2/internal/fieldval"
)

func TestEnumStringChoices(t *testing.T) {
	type Language string
	type Languages []string
	for _, choices := range []any{
		[]Language{"go", "php"},
		Languages{"go", "php"},
		[2]string{"go", "php"},
	} {
		hit := fieldval.New("language", Language("go"))
		miss := fieldval.New("language", Language("rust"))
		assert.True(t, Enum(hit, choices))
		assert.False(t, NotIn(hit, choices))
		assert.False(t, Enum(miss, choices))
		assert.True(t, NotIn(miss, choices))
	}
	assert.False(t, Enum(fieldval.New("language", "1"), []int{1}))
}

func TestEnumSliceValue(t *testing.T) {
	enum := []string{"go", "php"}

	tests := []struct {
		name  string
		val   any
		in    bool
		notIn bool
	}{
		// scalar values keep the old semantics: not_in is the inverse of in
		{name: "scalar hit", val: "go", in: true, notIn: false},
		{name: "scalar miss", val: "java", in: false, notIn: true},
		// a slice is "in" when every element is in the enum
		{name: "slice all in", val: []string{"go", "php"}, in: true, notIn: false},
		{name: "slice one in", val: []string{"go"}, in: true, notIn: false},
		{name: "slice one out", val: []string{"go", "java"}, in: false, notIn: false},
		{name: "slice all out", val: []string{"java", "rust"}, in: false, notIn: true},
		{name: "empty slice", val: []string{}, in: true, notIn: true},
		{name: "array all in", val: [2]string{"go", "php"}, in: true, notIn: false},
		{name: "array one out", val: [2]string{"go", "java"}, in: false, notIn: false},
		{name: "slice with nil pointer", val: []*string{nil, ptrOf("go")}, in: true, notIn: false},
		{name: "slice with pointer hit", val: []*string{ptrOf("php")}, in: true, notIn: false},
		{name: "slice with pointer miss", val: []*string{ptrOf("java")}, in: false, notIn: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := fieldval.New("tags", tt.val)
			assert.Eq(t, tt.in, Enum(fl, enum))
			assert.Eq(t, tt.notIn, NotIn(fl, enum))
		})
	}

	// numeric slices go through the int64 path
	intEnum := []string{"1", "2"}
	assert.True(t, Enum(fieldval.New("ids", []int{1, 2}), intEnum))
	assert.False(t, Enum(fieldval.New("ids", []int{1, 3}), intEnum))
	assert.True(t, Enum(fieldval.New("ids", []uint8{2}), intEnum))
	assert.False(t, NotIn(fieldval.New("ids", []int{2, 3}), intEnum))
	assert.True(t, NotIn(fieldval.New("ids", []int{3, 4}), intEnum))
}

func ptrOf(s string) *string { return &s }

func TestEnumUnsignedRange(t *testing.T) {
	const max = ^uint64(0)
	type id uint64
	bigID := id(max)
	tests := []struct {
		name    string
		value   any
		choices any
		want    bool
	}{
		{"max is not negative", max, []int64{-1}, false},
		{"negative is not max", int64(-1), []uint64{max}, false},
		{"first unsigned-only value", uint64(1) << 63, []int64{-1 << 63}, false},
		{"signed limit", uint64(1)<<63 - 1, []int64{1<<63 - 1}, true},
		{"mixed choices", max, []any{int64(-1), bigID}, true},
		{"decimal rule", &bigID, []string{"18446744073709551615"}, true},
		{"unsigned slice", []uint64{max, 1}, []uint64{1, max}, true},
		{"mixed range", 1, []string{"18446744073709551615", "1"}, true},
		{"invalid choice", 1, []string{"1", "18446744073709551616"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fl := fieldval.New("id", tt.value)
			assert.Eq(t, tt.want, Enum(fl, tt.choices))
			assert.Eq(t, !tt.want, NotIn(fl, tt.choices))
		})
	}
}

func TestEnumNumericChoicesDefinedAndFractional(t *testing.T) {
	type level int
	type score float64
	type label string

	// Defined numeric choice types compare like their underlying types,
	// as defined string and unsigned choices already do.
	assert.True(t, Enum(fieldval.New("level", 1), []level{1, 2}))
	assert.False(t, NotIn(fieldval.New("level", 1), []level{1, 2}))
	assert.False(t, Enum(fieldval.New("level", 3), []level{1, 2}))
	assert.True(t, NotIn(fieldval.New("level", 3), []level{1, 2}))
	assert.True(t, Enum(fieldval.New("score", 1), []score{1, 2}))
	assert.True(t, Enum(fieldval.New("n", 1), []label{"1", "2"}))

	// A fractional choice is malformed: it must not be truncated (float)
	// or rounded (string) into a different integer.
	assert.False(t, Enum(fieldval.New("n", 1), []float64{1.5}))
	assert.True(t, NotIn(fieldval.New("n", 1), []float64{1.5}))
	assert.False(t, Enum(fieldval.New("n", 2), []string{"1.5"}))
	assert.True(t, NotIn(fieldval.New("n", 2), []string{"1.5"}))
	assert.False(t, Enum(fieldval.New("n", 1), []any{1, 1.5}))

	// Integral float and string choices keep working.
	assert.True(t, Enum(fieldval.New("n", 1), []float64{1}))
	assert.True(t, Enum(fieldval.New("n", 1), []string{"1.0"}))
}
