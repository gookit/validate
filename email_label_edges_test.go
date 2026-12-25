package validate

import "testing"

func TestEmailLabelEdges(t *testing.T) {
	for _, tc := range []struct {
		email string
		want  bool
	}{
		{"a@-host.org", false},
		{"a@sub.host-.org", false},
		{"a@x.my-host.org", true},
	} {
		if IsEmail(tc.email) != tc.want {
			t.Errorf("IsEmail(%q) want %v", tc.email, tc.want)
		}
	}
}
