package validate_test

import (
	"testing"

	"github.com/gookit/validate/v2"
)

func TestHasWhitespaceCharacters(t *testing.T) {
	for _, space := range []rune{' ', '\t', '\n', '\r', '\v', '\f', '\u0085', '\u00a0', '\u1680', '\u2000', '\u2003', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000'} {
		value := "a" + string(space) + "b"
		t.Run(string(space), func(t *testing.T) {
			if !validate.HasWhitespace(value) {
				t.Errorf("HasWhitespace(%q) = false", value)
			}
			for _, rule := range []string{"hasWhitespace", "has_whitespace", "has_wp"} {
				v := validate.Map(map[string]any{"value": value})
				v.StringRule("value", rule)
				if !v.Validate() {
					t.Errorf("%s rejected %q", rule, value)
				}
			}
		})
	}
	for _, value := range []string{"", "abc", "caf\u00e9", "a\u200bb", "a\ufeffb"} {
		if validate.HasWhitespace(value) {
			t.Errorf("HasWhitespace(%q) = true", value)
		}
	}
}
