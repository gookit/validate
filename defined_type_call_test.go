package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

type (
	definedStr string
	definedInt int
)

// The rules that call their func by reflection used to panic on a value of a defined type:
// "reflect: Call using validate.definedStr as type string".
func TestRules_DefinedTypeValue(t *testing.T) {
	tests := []struct {
		rule string
		pass string
		fail string
	}{
		{"startsWith:go", "go-1", "js-1"},
		{"endsWith:-1", "go-1", "go-2"},
		{"stringContains:o-", "go-1", "js-1"},
		{"date", "2026-01-02", "go-1"},
		{"gtDate:2026-01-01", "2026-01-02", "2026-01-01"},
		{"gteDate:2026-01-01", "2026-01-01", "2025-12-31"},
		{"ltDate:2026-01-01", "2025-12-31", "2026-01-01"},
		{"lteDate:2026-01-01", "2026-01-01", "2026-01-02"},
		{"intString", "12", "1a"},
		{"unixPath", "/usr/local", "usr"},
		{"winPath", `C:\dir`, "dir"},
		{"rule_one_of:intString,email", "12", "go-1"},
		// these do not call by reflection, but rejected every pointer to a defined string
		{"email", "a@example.com", "example.com"},
		{"regex:^go", "go-1", "js-1"},
	}

	run := func(val any, rule string) bool {
		v := Map(map[string]any{"f": val})
		v.StringRule("f", rule)
		return v.Validate()
	}

	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			pass, fail := definedStr(tt.pass), definedStr(tt.fail)

			assert.True(t, run(pass, tt.rule))
			assert.False(t, run(fail, tt.rule))
			assert.True(t, run(&pass, tt.rule))
			assert.False(t, run(&fail, tt.rule))
		})
	}
}

func TestRules_DefinedTypeStructField(t *testing.T) {
	type release struct {
		Slug  definedStr   `validate:"required|startsWith:go"`
		Date  *definedStr  `validate:"required|date"`
		Names []definedStr `validate:"required"`
	}

	date := definedStr("2026-01-02")
	v := Struct(&release{Slug: "go-1", Date: &date, Names: []definedStr{"go-1"}})
	assert.True(t, v.Validate())

	v = Struct(&release{Slug: "js-1", Date: &date, Names: []definedStr{"go-1"}})
	assert.False(t, v.Validate())
	assert.Eq(t, "Slug value does not start with go", v.Errors.One())

	// each element of a slice
	v = Map(map[string]any{"names": []definedStr{"go-1", "go-2"}})
	v.StringRule("names.*", "startsWith:go")
	assert.True(t, v.Validate())

	v = Map(map[string]any{"names": []definedStr{"go-1", "js-2"}})
	v.StringRule("names.*", "startsWith:go")
	assert.False(t, v.Validate())
}

func TestCustomValidator_DefinedTypeValue(t *testing.T) {
	run := func(val any) bool {
		v := Map(map[string]any{"f": val})
		v.AddValidator("odd", func(n int) bool { return n%2 == 1 })
		v.StringRule("f", "odd")
		return v.Validate()
	}

	three, four := definedInt(3), definedInt(4)
	assert.True(t, run(three))
	assert.False(t, run(four))
	assert.True(t, run(&three))
	assert.False(t, run(&four))

	// a func that takes the defined type itself gets the value unchanged
	v := Map(map[string]any{"f": three})
	v.AddValidator("odd", func(n definedInt) bool { return n%2 == 1 })
	v.StringRule("f", "odd")
	assert.True(t, v.Validate())
}
