package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
	"github.com/gookit/validate/v2/locales/ruru"
	"github.com/gookit/validate/v2/locales/zhcn"
	"github.com/gookit/validate/v2/locales/zhtw"
)

// The message of a validator is found for each of its names, not only for the one
// that the message is listed under.
func TestMessageForEveryValidatorName(t *testing.T) {
	for _, tt := range []struct {
		rules []string
		want  string
	}{
		{[]string{"gtDate", "gt_date", "afterDate"}, "day value should be after 2030-01-01"},
		{[]string{"lteDate", "lte_date", "beforeOrEqualDate"}, "day value should be before or equal to 2030-01-01"},
	} {
		for _, rule := range tt.rules {
			val := "2020-01-01"
			if rule[0] == 'l' || rule[0] == 'b' {
				val = "2040-01-01"
			}
			v := validate.Map(map[string]any{"day": val})
			v.StringRule("day", rule+":2030-01-01")
			assert.False(t, v.Validate())
			assert.Eq(t, tt.want, v.Errors.One(), rule)
		}
	}

	for _, tt := range []struct{ rule, want string }{
		{"range:5,6", "val value must be in the range 5 - 6"},
		{"between:5,6", "val value must be in the range 5 - 6"},
		{"isEmail", "val value is an invalid email address"},
		{"cidr", "val value should be a CIDR string"},
		{"data_uri", "val value should be a DataURL string"},
		{"filepath", "val value should be an existing file path"},
	} {
		v := validate.Map(map[string]any{"val": "1"})
		v.StringRule("val", tt.rule)
		assert.False(t, v.Validate())
		assert.Eq(t, tt.want, v.Errors.One(), tt.rule)
	}

	// a custom message still wins
	v := validate.Map(map[string]any{"day": "2020-01-01"})
	v.StringRule("day", "gt_date:2030-01-01")
	v.AddMessages(map[string]string{"afterDate": "too early"})
	assert.False(t, v.Validate())
	assert.Eq(t, "too early", v.Errors.One())
}

// These validators had no message at all, so they reported only "field did not pass validation".
func TestMessageOfLengthAndEqualValidators(t *testing.T) {
	for _, tt := range []struct{ rule, want string }{
		{"len:3", "val length must be equal to 3"},
		{"length:3", "val length must be equal to 3"},
		{"eq:12", "val value must be equal to 12"},
		{"ne:12.5", "val value cannot be equal to 12.5"},
		{"int_eq:12", "val value must be equal to 12"},
		{"string_contains:abc", "val value does not contain abc"},
		{"int_str", "val value should be an integer string"},
		{"numeric", "val value should be a num (>=0) string"},
		{"str_num", "val value should be a num (>=0) string"},
		{"path_exists", "val value should be an existing path"},
	} {
		v := validate.Map(map[string]any{"val": "12.5"})
		v.StringRule("val", tt.rule)
		assert.False(t, v.Validate(), tt.rule)
		assert.Eq(t, tt.want, v.Errors.One(), tt.rule)
	}

	for want, register := range map[string]func(*validate.Validation){
		"val 的长度必须等于 3":                 zhcn.Register,
		"val 的長度必須等於 3":                 zhtw.Register,
		"Длина val должна быть равна 3": ruru.Register,
	} {
		v := validate.Map(map[string]any{"val": "12.5"})
		register(v)
		v.StringRule("val", "len:3")
		assert.False(t, v.Validate())
		assert.Eq(t, want, v.Errors.One())
	}
}
