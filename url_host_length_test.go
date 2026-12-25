package validate

import (
	"strings"
	"testing"
)

func TestURLHostLength(t *testing.T) {
	for _, tc := range []struct {
		size int
		want bool
	}{{63, true}, {64, false}} {
		host := strings.Repeat("a", tc.size) + ".org"
		if IsFullURL("https://"+host+":8080/"+strings.Repeat("b", 300)) != tc.want {
			t.Errorf("unexpected result for label length %d", tc.size)
		}
	}
}
