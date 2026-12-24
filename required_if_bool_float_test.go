package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestRequiredIfUnlessBoolAndFloat(t *testing.T) {
	yes := true
	var unset *bool
	for _, tt := range []struct {
		name  string
		mode  any
		rule  string
		value string
		want  bool
	}{
		{"unless matching bool", true, "required_unless:mode,true", "", true},
		{"unless other bool", false, "required_unless:mode,true", "", false},
		{"unless other bool with value", false, "required_unless:mode,true", "Ada", true},
		{"unless matching bool pointer", &yes, "required_unless:mode,true", "", true},
		{"unless nil bool pointer", unset, "required_unless:mode,true", "", false},
		{"unless defined bool", conditionalEnabled(true), "required_unless:mode,true", "", true},
		{"unless matching float", 1.5, "required_unless:mode,1.5", "", true},
		{"unless one of the floats", 2.5, "required_unless:mode,1.5,2.5", "", true},
		{"unless other float", 1.25, "required_unless:mode,1.5,2.5", "", false},
		{"unless float32", float32(0.1), "required_unless:mode,0.1", "", true},
		{"unless integral float", float64(2), "required_unless:mode,1,2", "", true},
		{"unless a word next to the float", 1.5, "required_unless:mode,none,1.5", "", true},
		{"if one of the floats", 1.5, "required_if:mode,1.5,2.5", "", false},
		{"if one of the floats with value", 1.5, "required_if:mode,1.5,2.5", "Ada", true},
		{"if none of the floats", 3.5, "required_if:mode,1.5,2.5", "", true},
		{"if one of the bools", false, "required_if:mode,true,false", "", false},
		{"if integral float", float64(2), "required_if:mode,1,2", "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := validate.Map(map[string]any{"mode": tt.mode, "name": tt.value})
			v.StringRule("name", tt.rule)
			assert.Eq(t, tt.want, v.Validate())
		})
	}
}

func TestRequiredUnlessBoolStructField(t *testing.T) {
	type order struct {
		Pickup  bool
		Address string `validate:"required_unless:Pickup,true"`
	}
	assert.True(t, validate.Struct(&order{Pickup: true}).Validate())
	assert.True(t, validate.Struct(&order{Address: "Main St 1"}).Validate())
	assert.False(t, validate.Struct(&order{}).Validate())
}
