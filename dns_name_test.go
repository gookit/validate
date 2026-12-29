package validate_test

import (
	"strings"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestIsDNSNameLength(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	for _, tt := range []struct {
		name  string
		input string
		want  bool
	}{
		{"253 characters", strings.Repeat("a.", 126) + "a", true},
		{"254 characters with a trailing dot", strings.Repeat("a.", 127), true},
		{"253 characters of long labels", strings.Repeat(label63+".", 3) + strings.Repeat("b", 61), true},
		{"short name", "example.com", true},
		{"63-byte label ending in underscore", strings.Repeat("a", 62) + "_", true},
		{"63-byte label ending in underscore with root dot", strings.Repeat("a", 62) + "_.", true},

		{"64-byte label ending in underscore", label63 + "_", false},
		{"64-byte final label ending in underscore", "example." + label63 + "_", false},
		{"64-byte final label ending in underscore with root dot", "example." + label63 + "_.", false},

		{"254 characters", strings.Repeat("a.", 126) + "ab", false},
		{"255 characters with a trailing dot", strings.Repeat("a.", 126) + "ab.", false},
		{"255 characters of long labels", strings.Repeat(label63+".", 3) + label63, false},
		{"303 characters", strings.Repeat("a.", 150) + "com", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.want, validate.IsDNSName(tt.input), "IsDNSName, len %d", len(tt.input))

			for _, rule := range []string{"isDNSName", "dns_name", "dnsName"} {
				v := validate.Map(map[string]any{"value": tt.input})
				v.StringRule("value", "required|"+rule)
				assert.Eq(t, tt.want, v.Validate(), "%s, len %d", rule, len(tt.input))
			}
		})
	}
}

func TestIsDNSNameHyphen(t *testing.T) {
	for _, tt := range []struct {
		input string
		want  bool
	}{
		{"my-shop.example.com", true},
		{"xn--bcher-kva.example", true},
		{"a-b", true},
		{"_dmarc.example.com", true},
		{strings.Repeat("a", 61) + "-b.com", true},

		{"shop-.example.com", false},
		{"example-", false},
		{"example.com-", false},
		{"example.com-.", false},
		{"-shop.example.com", false},
	} {
		t.Run(tt.input, func(t *testing.T) {
			assert.Eq(t, tt.want, validate.IsDNSName(tt.input))
		})
	}
}
