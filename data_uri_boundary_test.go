package validate

import "testing"

func TestDataURIBoundary(t *testing.T) {
	for uri, want := range map[string]bool{
		"data:text/plain;base64,YQ==":            true,
		"data:text/plain;base64,?;base64,YQ==":   false,
		"data:text/plain,not-base64;base64,YQ==": false,
	} {
		if IsDataURI(uri) != want {
			t.Errorf("IsDataURI(%q) want %v", uri, want)
		}
	}
}
