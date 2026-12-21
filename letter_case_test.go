package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestHasLetterCaseUnicode(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		lower bool
		upper bool
	}{
		{"empty", "", false, false},
		{"digits and symbols", "123-_!@ ", false, false},
		{"ascii lower", "abc", true, false},
		{"ascii upper", "ABC", false, true},
		{"ascii mixed", "abC", true, true},
		{"latin lower with accent", "caf\u00e9", true, false},
		{"latin upper with accent", "\u00c9COLE", false, true},
		{"only accented lower", "\u00e9", true, false},
		{"only accented upper", "\u00c9", false, true},
		{"vietnamese mixed", "Vi\u1ec7t", true, true},
		{"greek lower", "\u03b1\u03b2\u03b3", true, false},
		{"greek upper", "\u0391\u0392\u0393", false, true},
		{"cyrillic mixed", "\u041f\u0440\u0438\u0432\u0435\u0442", true, true},
		{"sharp s has no upper form", "\u00df", true, false},
		{"cjk has no case", "\u4e2d\u6587", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.lower, validate.HasLowerCase(tt.input), "HasLowerCase(%q)", tt.input)
			assert.Eq(t, tt.upper, validate.HasUpperCase(tt.input), "HasUpperCase(%q)", tt.input)
		})
	}
}
