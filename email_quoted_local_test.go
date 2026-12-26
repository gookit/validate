package validate

import "testing"

func TestEmailQuotedLocalPart(t *testing.T) {
	for _, tc := range []struct {
		email string
		want  bool
	}{
		{`"john doe"@example.com`, true},
		{`"john@doe"@example.com`, true},
		{`"john\"doe"@example.com`, true},
		// The closing quote ends the local part: an unescaped quote
		// after it cannot be swallowed by the quoted string.
		{`"john"doe"@example.com`, false},
		{`"john"@doe"@example.com`, false},
		{`"john\"@example.com`, false},
	} {
		if got := IsEmail(tc.email); got != tc.want {
			t.Errorf("IsEmail(%q) = %v, want %v", tc.email, got, tc.want)
		}
	}
}
