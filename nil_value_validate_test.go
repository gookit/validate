package validate

import (
	"database/sql"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestWildcardSlice_NilElement(t *testing.T) {
	t.Run("JSON array with null element", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			json string
			path string
			rule string
		}{
			{
				name: "email on null element",
				json: `{"emails": ["a@example.com", null]}`,
				path: "emails.*",
				rule: "email",
			},
			{
				name: "startsWith on null element",
				json: `{"codes": ["go-1", null]}`,
				path: "codes.*",
				rule: "startsWith:go",
			},
			{
				name: "nested object array with null field",
				json: `{"items": [{"email": "a@example.com"}, {"email": null}]}`,
				path: "items.*.email",
				rule: "email",
			},
			{
				name: "multi-level wildcard with null leaf",
				json: `{"groups": [{"emails": ["a@example.com", null]}]}`,
				path: "groups.*.emails.*",
				rule: "email",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				v := JSON(tc.json)
				v.StringRule(tc.path, tc.rule)
				assert.False(t, v.Validate())
				assert.True(t, v.Errors.HasField(tc.path))
			})
		}
	})

	t.Run("typed pointer slice with nil element", func(t *testing.T) {
		addr := "a@example.com"
		for _, rule := range []string{"email", "startsWith:a"} {
			t.Run(rule, func(t *testing.T) {
				v := Map(M{"emails": []*string{&addr, nil}})
				v.StringRule("emails.*", rule)
				assert.False(t, v.Validate())
				assert.True(t, v.Errors.HasField("emails.*"))
			})
		}

		type contactForm struct {
			Emails []*string
		}
		v := Struct(&contactForm{Emails: []*string{&addr, nil}})
		v.StringRule("Emails.*", "email")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("Emails.*"))
	})

	t.Run("null element does not coerce to zero for custom numeric validator", func(t *testing.T) {
		v := JSON(`{"nums": [1, null]}`)
		v.AddValidator("nonNeg", func(n int) bool { return n >= 0 })
		v.StringRule("nums.*", "nonNeg")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("nums.*"))
	})

	t.Run("custom type extracting nil in wildcard slice with reflection validator", func(t *testing.T) {
		ResetCustomTypes()
		defer ResetCustomTypes()
		registerNullString()

		v := Map(M{"names": []sql.NullString{
			{Valid: true, String: "go-1"},
			{Valid: false, String: "x"},
		}})
		v.StringRule("names.*", "startsWith:go")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("names.*"))
	})
}

func TestTypedNilPointer_Validate(t *testing.T) {
	var (
		nilStrPtr       *string
		nilIntPtr       *int
		ptrToNilStrPtr  = &nilStrPtr
		nilIface        any
		ptrToNilIface       = &nilIface
		ifaceWithNilPtr any = nilStrPtr
		ptrToIfaceNil       = &ifaceWithNilPtr
	)

	t.Run("Val rejects nil pointers without panicking", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			val  any
			rule string
		}{
			{"nil *string with email", nilStrPtr, "email"},
			{"nil *string with startsWith", nilStrPtr, "startsWith:go"},
			{"nil *int with email", nilIntPtr, "email"},
			{"**string pointing to nil", ptrToNilStrPtr, "email"},
			{"*any pointing to nil", ptrToNilIface, "email"},
			{"*any pointing to nil *string", ptrToIfaceNil, "email"},
			{"untyped nil with regexp matching empty", nil, "regexp:^$"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				assert.Err(t, Val(tc.val, tc.rule))
			})
		}
	})

	t.Run("Val accepts nested non-nil pointers and interfaces", func(t *testing.T) {
		addr := "a@example.com"
		addrPtr := &addr
		var ifaceVal any = addr

		assert.NoErr(t, Val(&addrPtr, "email"))
		assert.NoErr(t, Val(&addrPtr, "startsWith:a"))
		assert.NoErr(t, Val(&ifaceVal, "email"))
	})

	t.Run("Map with SkipOnEmpty=false rejects nil pointers without panicking or coercing", func(t *testing.T) {
		v := Map(M{"email": nilStrPtr})
		v.SkipOnEmpty = false
		v.StringRule("email", "email")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("email"))

		v = Map(M{"num": nilIntPtr})
		v.SkipOnEmpty = false
		v.AddValidator("nonNeg", func(n int) bool { return n >= 0 })
		v.StringRule("num", "nonNeg")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("num"))

		v = Map(M{"num": nil})
		v.SkipOnEmpty = false
		v.AddValidator("nonNeg", func(n int) bool { return n >= 0 })
		v.StringRule("num", "nonNeg")
		assert.False(t, v.Validate())
		assert.True(t, v.Errors.HasField("num"))
	})
}

func TestStruct_NilElementInSliceArrayAndMap(t *testing.T) {
	type Item struct {
		Name string `validate:"required"`
	}
	type Order struct {
		List  []*Item          `validate:"required"`
		Array [2]*Item         `validate:"required"`
		ByKey map[string]*Item `validate:"required"`
		Any   []any            `validate:"required"`
	}

	o := &Order{
		List:  []*Item{nil, {Name: "a"}},
		Array: [2]*Item{nil, {Name: "b"}},
		ByKey: map[string]*Item{"x": nil, "y": {Name: "c"}},
		Any:   []any{nil},
	}
	v := Struct(o)
	assert.True(t, v.Validate(), v.Errors.String())

	// the elements after a nil one are still validated
	o.List[1].Name = ""
	v = Struct(o)
	assert.False(t, v.Validate())
	assert.StrContains(t, v.Errors.String(), "List.1.Name")
}
