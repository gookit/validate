package validate

import "testing"

func TestIsJSONContainerWhitespace(t *testing.T) {
	for _, input := range []string{
		`{"key":"value"}`, `["a","b"]`, " {\"key\":\"value\"} ",
		"{\n  \"key\": \"value\"\n}", "{ }", "\n[1,2]\t",
	} {
		t.Run("valid_"+input, func(t *testing.T) {
			if !IsJSON(input) {
				t.Errorf("IsJSON rejected %q", input)
			}
			v := Map(map[string]any{"value": input})
			v.StringRule("value", "required|json")
			if !v.Validate() {
				t.Errorf("json rule rejected %q", input)
			}
		})
	}
	for _, input := range []string{"", "string", " ", "{} {}", `{"key":}`, "[1,]", "undefined", "\u00a0{}", "{\v\"key\":1}", `"hello"`, "true", "false", "null", "123", "-0.5", "1e3"} {
		t.Run("rejected_"+input, func(t *testing.T) {
			if IsJSON(input) {
				t.Errorf("IsJSON accepted %q", input)
			}
			v := Map(map[string]any{"value": input})
			v.StringRule("value", "required|json")
			if v.Validate() {
				t.Errorf("json rule accepted %q", input)
			}
		})
	}
}
