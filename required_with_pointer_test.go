package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// TestRequiredWithPointerValues checks the required_with family on a pointer
// value: they read the pointer through like required_if and required_unless do,
// so a nil pointer and a pointer to the empty value are empty, while a pointer
// to a value is present.
func TestRequiredWithPointerValues(t *testing.T) {
	empty, nonEmpty := "", "x"
	zero, off := 0, false

	// each entry makes the rule apply: the other fields are present (with) or
	// absent (without) as the rule needs.
	tests := []struct {
		name    string
		rule    string
		trigger map[string]any
	}{
		{"required_with", "required_with:other", map[string]any{"other": "x"}},
		{"required_with_all", "required_with_all:other,second", map[string]any{"other": "x", "second": "y"}},
		{"required_without", "required_without:other", map[string]any{}},
		{"required_without_all", "required_without_all:other,second", map[string]any{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check := func(name string, val any, want bool) {
				data := map[string]any{"name": val}
				for k, v := range tt.trigger {
					data[k] = v
				}
				v := Map(data)
				v.StringRule("name", tt.rule)
				assert.Eq(t, want, v.Validate(), "%s %s", tt.rule, name)
			}

			check("pointer to empty", &empty, false)
			check("nil pointer", (*string)(nil), false)
			check("pointer to value", &nonEmpty, true)
			check("pointer to zero int", &zero, false)
			check("pointer to false", &off, false)
			check("empty plain", "", false)
			check("plain value", "x", true)
		})
	}

	// the rule does not apply: a pointer to an empty value passes
	v := Map(map[string]any{"name": &empty})
	v.StringRule("name", "required_with:other")
	assert.True(t, v.Validate())

	// the same through a struct tag
	type withPtr struct {
		Name  *string `validate:"required_with:Other"`
		Other string  `validate:"-"`
	}
	assert.False(t, Struct(&withPtr{Name: &empty, Other: "x"}).Validate())
	assert.False(t, Struct(&withPtr{Other: "x"}).Validate()) // nil pointer
	assert.True(t, Struct(&withPtr{Name: &nonEmpty, Other: "x"}).Validate())
	assert.True(t, Struct(&withPtr{Name: &empty, Other: ""}).Validate()) // rule does not apply
}
