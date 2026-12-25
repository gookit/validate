package validate

import "testing"

func TestEmailIPLiteral(t *testing.T) {
	for email, want := range map[string]bool{
		"user@[192.0.2.1]":   true,
		"user@[192.0.2.256]": false,
		"user@example.org":   true,
	} {
		if IsEmail(email) != want {
			t.Errorf("IsEmail(%q) want %v", email, want)
		}
	}
}
