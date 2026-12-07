package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

// The error text ranged the maps to build the message, so the same set of errors
// printed in a different order on almost every call. The fields and the messages
// of a field are printed in sorted order now.
func TestErrorsStringFieldOrder(t *testing.T) {
	want := "age:\n min: age min value is 18\n" +
		"city:\n required: city is required to not be empty\n" +
		"name:\n required: name is required to not be empty"

	for i := 1; i <= 100; i++ {
		v := validate.New(map[string]any{"name": "", "age": -1, "city": ""})
		v.StopOnError = false
		v.StringRule("name", "required")
		v.StringRule("age", "min:18")
		v.StringRule("city", "required")

		assert.False(t, v.Validate())
		assert.Eq(t, want, v.Errors.Error(), "run %d", i)
	}
}

func TestMSStringKeyOrder(t *testing.T) {
	ms := validate.MS{"required": "name is required", "minLength": "name min length is 3"}
	want := " minLength: name min length is 3\n required: name is required"

	for i := 1; i <= 100; i++ {
		assert.Eq(t, want, ms.String(), "run %d", i)
	}
}

// A single error keeps the short "validator: message" form.
func TestErrorsStringSingleError(t *testing.T) {
	for i := 1; i <= 20; i++ {
		v := validate.Map(map[string]any{"name": ""})
		v.StringRule("name", "required")

		assert.False(t, v.Validate())
		assert.Eq(t, "required: name is required to not be empty", v.Errors.Error(), "run %d", i)
	}
}
