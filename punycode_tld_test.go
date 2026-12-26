package validate

import "testing"

// An internationalized top-level domain is written as "xn--" and its punycode.
func TestPunycodeTopLevelDomain(t *testing.T) {
	for _, tc := range []struct {
		host string
		want bool
	}{
		{"xn--e1afmkfd.xn--p1ai", true}, // пример.рф
		{"example.xn--fiqs8s", true},    // example.中国
		{"example.XN--P1AI", true},
		{"example.xn--vermgensberatung-pwb", true},
		{"example.xn--", false},
		{"example.xn--p1ai-", false},
		{"example.xn--p1_ai", false},
		{"example.p1ai", false},
		{"example.123", false},
		{"xn--p1ai", false},
	} {
		if IsEmail("user@"+tc.host) != tc.want {
			t.Errorf("IsEmail with %q want %v", tc.host, tc.want)
		}
		if IsFullURL("https://"+tc.host+":8080/path") != tc.want {
			t.Errorf("IsFullURL with %q want %v", tc.host, tc.want)
		}
	}
}
