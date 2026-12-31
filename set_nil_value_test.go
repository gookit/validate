package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

type setNilSub struct {
	N  int  `validate:"min:0"`
	NP *int `validate:"min:0"`
}

type setNilUser struct {
	Name string
	Tags []string
	Any  any
	Age  *int
	Sub  setNilSub
	SubP *setNilSub
}

func newSetNilUser() *setNilUser {
	age, np := 20, 5
	return &setNilUser{
		Name: "inhere",
		Tags: []string{"a"},
		Any:  "any",
		Age:  &age,
		Sub:  setNilSub{N: 3, NP: &np},
		SubP: &setNilSub{N: 4, NP: &np},
	}
}

func TestFilter_returnsNil_fieldTypes(t *testing.T) {
	var nilInt *int

	tests := []struct {
		field string
		get   func(u *setNilUser) any
		want  any
	}{
		{"Name", func(u *setNilUser) any { return u.Name }, ""},
		{"Tags", func(u *setNilUser) any { return u.Tags }, []string(nil)},
		{"Any", func(u *setNilUser) any { return u.Any }, nil},
		{"Age", func(u *setNilUser) any { return u.Age }, nilInt},
		{"Sub.N", func(u *setNilUser) any { return u.Sub.N }, 0},
		{"Sub.NP", func(u *setNilUser) any { return u.Sub.NP }, nilInt},
		{"SubP.N", func(u *setNilUser) any { return u.SubP.N }, 0},
		{"SubP", func(u *setNilUser) any { return u.SubP }, (*setNilSub)(nil)},
	}

	for _, tt := range tests {
		for name, val := range map[string]any{"nil": nil, "nil pointer": nilInt} {
			t.Run(tt.field+" "+name, func(t *testing.T) {
				u := newSetNilUser()
				v := Struct(u)
				v.StopOnError = false
				v.AddFilter("toNil", func(any) any { return val })
				v.FilterRule(tt.field, "toNil")

				assert.True(t, v.Validate())
				assert.Nil(t, v.filteredData[tt.field])
				assert.Eq(t, tt.want, tt.get(u))
			})
		}
	}
}

func TestStructData_Set_nilKeepsPointerField(t *testing.T) {
	u := &setNilUser{}
	d, err := FromStruct(u)
	assert.NoErr(t, err)

	// a nil pointer field stays nil
	_, err = d.Set("Age", nil)
	assert.NoErr(t, err)
	assert.Nil(t, u.Age)

	// it can be set, reset and set again
	for _, age := range []int{20, 30} {
		_, err = d.Set("Age", age)
		assert.NoErr(t, err)
		assert.Eq(t, age, *u.Age)

		_, err = d.Set("Age", nil)
		assert.NoErr(t, err)
		assert.Nil(t, u.Age)
	}
}

func TestFilter_returnsNil(t *testing.T) {
	u := newSetNilUser()
	v := Struct(u)
	v.AddFilter("toNil", func(any) any { return nil })
	v.FilterRule("Name", "toNil")
	v.StringRule("Name", "required")

	assert.False(t, v.Validate())
	assert.StrContains(t, v.Errors.String(), "required")
	assert.Eq(t, "", u.Name)

	u = newSetNilUser()
	v = Struct(u)
	v.AddFilter("toNil", func(any) any { return nil })
	v.FilterRule("Age", "toNil")
	v.StringRule("Age", "int")

	assert.True(t, v.Validate())
	assert.Nil(t, u.Age)
}
