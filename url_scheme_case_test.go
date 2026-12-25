package validate

import "testing"

func TestURLSchemeCase(t *testing.T) {
	for input, want := range map[string]bool{
		"HTTPS://example.org": true,
		"HtTp://example.org":  true,
		"OTHER://example.org": false,
	} {
		if HasURLSchema(input) != want || IsFullURL(input) != want {
			t.Errorf("scheme match for %q want %v", input, want)
		}
	}
}
