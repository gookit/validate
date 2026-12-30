package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// Val parses its rule string the same way StringRule does, so rule_one_of
// takes the whole comma-separated list as one []string argument. Passing
// each name as a separate argument made Val panic with a parameter-count
// mismatch for a rule that works in StringRule and in a struct tag.
func TestVal_ruleOneOf(t *testing.T) {
	assert.Nil(t, Val("127.0.0.1", "rule_one_of:ip,cidr"))
	assert.Nil(t, Val("10.0.0.0/8", "rule_one_of:ip,cidr"))
	assert.Nil(t, Var("127.0.0.1", "required|rule_one_of:ip,cidr"))
	assert.Err(t, Val("not-an-address", "rule_one_of:ip,cidr"))
}
