package validate

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestVal_escapedPipe(t *testing.T) {
	// same as StringRule(): "\|" is a literal pipe, not a rule separator.
	assert.Nil(t, Val("a", `regex:^(a\|b)$`))
	assert.Nil(t, Val("b", `required|regex:^(a\|b)$|maxLen:1`))
	assert.Nil(t, Var("a|bc", `startsWith:a\|b`))
	assert.Err(t, Val("c", `regex:^(a\|b)$`))
	assert.Err(t, Val("ab", `regex:^(a\|b)$`))
}
