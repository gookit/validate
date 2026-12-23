package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestIsDataURIPayload(t *testing.T) {
	for _, tt := range []struct {
		name  string
		input string
		want  bool
	}{
		{"gif", "data:image/gif;base64,R0lGODlhAQABAAAAACw=", true},
		{"text", "data:text/plain;base64,aGVsbG8=", true},
		{"charset parameter", "data:text/plain;charset=utf-8;base64,aGVsbG8=", true},
		{"no padding needed", "data:text/plain;base64,YWJj", true},

		{"empty", "", false},
		{"invalid characters", "data:image/png;base64,!!!", false},
		{"dots in the payload", "data:image/gif;base64,AB...CD...", false},
		{"missing padding", "data:text/plain;base64,aGVsbG8", false},
		{"whitespace in the payload", "data:text/plain;base64,aGVs bG8=", false},
		{"no payload", "data:text/plain;base64,", false},
		{"no base64 marker", "data:text/plain,hello", false},
		{"not a data uri", "image/png;base64,aGVsbG8=", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.want, validate.IsDataURI(tt.input), "IsDataURI(%q)", tt.input)

			for _, rule := range []string{"isDataURI", "data_uri", "dataURI"} {
				v := validate.Map(map[string]any{"value": tt.input})
				v.StringRule("value", "required|"+rule)
				assert.Eq(t, tt.want, v.Validate(), "%s on %q", rule, tt.input)
			}
		})
	}
}
