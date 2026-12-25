package validate_test

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestIsLatitudeLongitudeLeadingDot(t *testing.T) {
	for _, tt := range []struct {
		name    string
		input   string
		wantLat bool
		wantLon bool
	}{
		{"no integer part", ".5", true, true},
		{"negative, no integer part", "-.5", true, true},
		{"positive, no integer part", "+.25", true, true},
		{"integer", "45", true, true},
		{"fraction", "-12.75", true, true},
		{"latitude limit", "90.0", true, true},
		{"longitude limit", "-180.0", false, true},

		{"only a dot", ".", false, false},
		{"only a sign and a dot", "-.", false, false},
		{"two dots", "..5", false, false},
		{"over the latitude limit", "90.5", false, true},
		{"over the longitude limit", "180.5", false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assert.Eq(t, tt.wantLat, validate.IsLatitude(tt.input), "IsLatitude(%q)", tt.input)
			assert.Eq(t, tt.wantLon, validate.IsLongitude(tt.input), "IsLongitude(%q)", tt.input)

			for rule, want := range map[string]bool{
				"isLatitude": tt.wantLat, "latitude": tt.wantLat, "lat": tt.wantLat,
				"isLongitude": tt.wantLon, "longitude": tt.wantLon, "lon": tt.wantLon,
			} {
				v := validate.Map(map[string]any{"value": tt.input})
				v.StringRule("value", "required|"+rule)
				assert.Eq(t, want, v.Validate(), "%s on %q", rule, tt.input)
			}
		})
	}
}
