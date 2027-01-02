package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestAddRule_intArgForStringParam(t *testing.T) {
	tests := []struct {
		rule string
		val  string
		arg  any
		want bool
	}{
		{"startsWith", "65abc", 65, true},
		{"startsWith", "Abc", 65, false},
		{"endsWith", "x7", uint8(7), true},
		{"stringContains", "a123", int64(12), true},
		{"regexp", "12", 12, true},
	}

	for _, tt := range tests {
		v := Map(M{"f": tt.val})
		v.AddRule("f", tt.rule, tt.arg)
		assert.Eq(t, tt.want, v.Validate(), "%s %q arg %v", tt.rule, tt.val, tt.arg)
	}
}
