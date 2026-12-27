package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestMessageTag_spacesAroundSeparator(t *testing.T) {
	type user struct {
		Name string `validate:"required|minLen:5" message:"required:name is required | minLen : name is too short"`
	}

	v := Struct(&user{})
	assert.False(t, v.Validate())
	assert.Eq(t, "name is required", v.Errors.One())

	v = Struct(&user{Name: "ab"})
	assert.False(t, v.Validate())
	assert.Eq(t, "name is too short", v.Errors.One())
}

func TestMessageTag_segmentWithoutValidator(t *testing.T) {
	// a segment without a validator name is the fallback message of the field
	type user struct {
		Name string `validate:"required|minLen:5" message:"required:name is required|name is invalid"`
	}

	v := Struct(&user{})
	assert.False(t, v.Validate())
	assert.Eq(t, "name is required", v.Errors.One())

	v = Struct(&user{Name: "ab"})
	assert.False(t, v.Validate())
	assert.Eq(t, "name is invalid", v.Errors.One())

	// empty segments are ignored
	type user1 struct {
		Name string `validate:"required" message:"required:name is required|"`
	}

	v = Struct(&user1{})
	assert.False(t, v.Validate())
	assert.Eq(t, "name is required", v.Errors.One())
}
