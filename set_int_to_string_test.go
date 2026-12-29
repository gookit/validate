package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestStructData_Set_intToString(t *testing.T) {
	type level string
	type user struct {
		Age   string
		Level level
		Ptr   *string
	}

	u := &user{}
	d, err := FromStruct(u)
	assert.NoErr(t, err)

	for field, val := range map[string]any{"Age": 65, "Level": uint8(66), "Ptr": int64(-67)} {
		_, err = d.Set(field, val)
		assert.NoErr(t, err)
	}
	assert.Eq(t, "65", u.Age)
	assert.Eq(t, level("66"), u.Level)
	assert.Eq(t, "-67", *u.Ptr)
}

func TestFilter_intOnStringField(t *testing.T) {
	type user struct {
		Age string `validate:"required" filter:"trim|int"`
	}

	u := &user{Age: " 65 "}
	v := Struct(u)
	assert.True(t, v.Validate())
	assert.Eq(t, "65", u.Age)
}
