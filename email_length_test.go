package validate_test

import (
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestIsEmailLength(t *testing.T) {
	label63 := strings.Repeat("b", 63)
	// "a@" (2) + 3 labels of 63 with their dots (192) + 56 + ".com" (4) = 254
	longest := "a@" + strings.Repeat(label63+".", 3) + strings.Repeat("c", 56) + ".com"

	for _, tt := range []struct {
		name  string
		input string
		want  bool
	}{
		{"short address", "user@example.com", true},
		{"local part of 64", strings.Repeat("a", 64) + "@example.com", true},
		{"quoted local part of 64", `"` + strings.Repeat("a", 62) + `"@example.com`, true},
		{"quoted local part with @", `"a@b"@example.com`, true},
		{"label of 63", "a@" + label63 + ".com", true},
		{"address of 254", longest, true},
		{"ip literal", "a@[192.168.0.1]", true},

		{"local part of 65", strings.Repeat("a", 65) + "@example.com", false},
		{"quoted local part of 65", `"` + strings.Repeat("a", 63) + `"@example.com`, false},
		{"label of 64", "a@" + strings.Repeat("b", 64) + ".com", false},
		{"label of 64 in the middle", "a@x." + strings.Repeat("b", 64) + ".com", false},
		{"address of 255", "a" + longest, false},
		{"address of 300", "a@" + strings.Repeat("b.", 147) + "com", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.want, validate.IsEmail(tt.input), "IsEmail, len %d", len(tt.input))

			for _, rule := range []string{"isEmail", "email"} {
				v := validate.Map(map[string]any{"value": tt.input})
				v.StringRule("value", "required|"+rule)
				assert.Eq(t, tt.want, v.Validate(), "%s, len %d", rule, len(tt.input))
			}
		})
	}
}
