package azaz

import (
	"regexp"
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestRegister(t *testing.T) {
	is := assert.New(t)
	v := validate.Map(map[string]any{
		"age": 23,
	})

	Register(v)

	v.AddRule("age", "max", 1)

	is.False(v.Validate())
	is.Equal(v.Errors.One(), "age üçün ən böyük qiymət: 1")
}

func TestRegisterGlobal(t *testing.T) {
	old := validate.CopyGlobalMessages()
	defer func() {
		validate.SetBuiltinMessages(old)
	}()

	RegisterGlobal()

	is := assert.New(t)
	v := validate.Map(map[string]any{
		"age": 23,
	})

	v.AddRule("age", "max", 1)
	is.False(v.Validate())
	is.Equal(v.Errors.One(), "age üçün ən böyük qiymət: 1")
}

// every built-in message is translated and keeps the same placeholders
func TestDataMatchesBuiltin(t *testing.T) {
	is := assert.New(t)
	verbs := regexp.MustCompile(`%[a-z]`)
	names := regexp.MustCompile(`\{\w+\}`)
	builtin := validate.BuiltinMessages()

	is.Equal(len(builtin), len(Data))
	for key, msg := range builtin {
		is.Equal(verbs.FindAllString(msg, -1), verbs.FindAllString(Data[key], -1), key)
		is.Equal(len(names.FindAllString(msg, -1)), len(names.FindAllString(Data[key], -1)), key)
		for _, name := range names.FindAllString(msg, -1) {
			is.StrContains(Data[key], name, key)
		}
	}
}
