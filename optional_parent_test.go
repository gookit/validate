package validate_test

import (
	"testing"

	"github.com/gookit/validate/v2"
)

// A field under a parent registered with the "optional" rule is not required
// while that parent has no value, so a form that leaves the whole group blank
// does not report every field inside it.
func TestChildOfEmptyOptionalParentIsNotRequired(t *testing.T) {
	v := validate.New(map[string]any{})
	v.AddRule("Parent", "optional")
	if !v.Required("Parent.Child", "") {
		t.Errorf("Required() on a child of an empty optional parent returned false, want true")
	}

	// control: the same child with no optional parent rule is required
	v2 := validate.New(map[string]any{})
	if v2.Required("Parent.Child", "") {
		t.Fatal("control: a child of a non-optional parent was accepted as not required, so this test proves nothing")
	}
}
