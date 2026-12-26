package validate

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// centAmount converts to cents as an integer and to units as a float.
type centAmount int64

func (c centAmount) Int64() (int64, error)     { return int64(c), nil }
func (c centAmount) Float64() (float64, error) { return float64(c) / 100, nil }

// The value of the int_eq rule used to be converted to an int64 first, which cuts
// the fraction of a float (18.9 -> 18) and rounds a numeric string ("17.5" -> 18).
func TestIntEqual_FractionalValue(t *testing.T) {
	f := 18.9
	tests := []struct {
		val  any
		rule string
		want bool
	}{
		{18.9, "int_eq:18", false},
		{18.1, "int_eq:18", false},
		{float32(18.5), "int_eq:18", false},
		{&f, "int_eq:18", false},
		{0.5, "int_eq:0", false},
		{-0.5, "int_eq:0", false},
		{-18.9, "int_eq:-18", false},
		{"17.5", "int_eq:18", false},
		{"18.4", "int_eq:18", false},
		{" 18.4 ", "int_eq:18", false},
		{"-17.5", "int_eq:-18", false},
		// a value without a fraction is compared as before
		{18, "int_eq:18", true},
		{uint8(18), "int_eq:18", true},
		{float64(18), "int_eq:18", true},
		{float32(18), "int_eq:18", true},
		{"18", "int_eq:18", true},
		{"18.0", "int_eq:18", true},
		{float64(17), "int_eq:18", false},
		{"17", "int_eq:18", false},
		{int64(9007199254740993), "int_eq:9007199254740993", true},
		{int64(9007199254740993), "int_eq:9007199254740992", false},
	}

	for _, tt := range tests {
		v := Map(map[string]any{"num": tt.val})
		v.StringRule("num", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), fmt.Sprintf("%s on %T(%v)", tt.rule, tt.val, tt.val))
	}

	// a JSON number is a float64, a form value is a string
	for num, want := range map[string]bool{"18": true, "18.4": false} {
		data, err := FromJSON(`{"num": ` + num + `, "list": [18, ` + num + `]}`)
		assert.NoErr(t, err)
		v := data.Create()
		v.StringRule("num", "int_eq:18")
		assert.Eq(t, want, v.Validate(), "json "+num)
		v = data.Create()
		v.StringRule("list.*", "int_eq:18")
		assert.Eq(t, want, v.Validate(), "json list with "+num)

		v = FromURLValues(url.Values{"num": {num}}).Create()
		v.StringRule("num", "int_eq:18")
		assert.Eq(t, want, v.Validate(), "form "+num)
	}

	// struct field with the rule in a tag
	type item struct {
		Num float64 `validate:"int_eq:18"`
	}
	assert.True(t, Struct(&item{Num: 18}).Validate())
	assert.False(t, Struct(&item{Num: 18.9}).Validate())

	// a type with its own Int64() is converted by it, a nil pointer to one is not read
	var nilNum *json.Number
	assert.False(t, IntEqual(nilNum, 18))
	assert.True(t, IntEqual(json.Number("18"), 18))
	assert.True(t, IntEqual(centAmount(1850), 1850))
}
