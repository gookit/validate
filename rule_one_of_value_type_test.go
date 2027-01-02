package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestRuleOneOf_valueOfAnotherType(t *testing.T) {
	tests := []struct {
		rule string
		val  any
		want bool
	}{
		{"rule_one_of:date,int", 5, true},
		{"rule_one_of:date,slice", []int{1}, true},
		{"rule_one_of:intString,bool", 5, true},
		{"rule_one_of:date,int", 5.5, false},
		{"rule_one_of:date,int", "2026-01-02", true},
	}

	for _, tt := range tests {
		v := Map(M{"f": tt.val})
		v.StringRule("f", tt.rule)
		assert.Eq(t, tt.want, v.Validate(), "%s on %v", tt.rule, tt.val)
		assert.Eq(t, tt.want, Val(tt.val, tt.rule) == nil, "Val %s on %v", tt.rule, tt.val)
	}
}
