package validate_test

import (
	"testing"
	"time"

	"github.com/gookit/goutil/x/assert"
	"github.com/gookit/validate/v2"
)

func TestDateRulesOnTimeValues(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local)
	ahead := time.FixedZone("ahead", 14*3600)

	for _, tt := range []struct {
		name string
		rule string
		val  time.Time
		want bool
	}{
		{"after", "gt_date:2026-01-01", day.Add(time.Nanosecond), true},
		{"not after the same time", "gt_date:2026-01-01", day, false},
		{"not after a later date", "gt_date:2026-01-01", day.Add(-time.Second), false},
		{"after or equal", "gte_date:2026-01-01", day, true},
		{"not after or equal", "gte_date:2026-01-01", day.Add(-time.Nanosecond), false},
		{"before", "lt_date:2026-01-01", day.Add(-time.Nanosecond), true},
		{"not before the same time", "lt_date:2026-01-01", day, false},
		{"before or equal", "lte_date:2026-01-01", day, true},
		{"not before or equal", "lte_date:2026-01-01", day.Add(time.Second), false},
		{"time in the rule", "gt_date:2026-01-01 10:20:20", day.Add(11 * time.Hour), true},
		{"other time zone, same time", "gte_date:2026-01-01", day.In(ahead), true},
		{"other time zone, earlier", "gte_date:2026-01-01", day.Add(-time.Second).In(ahead), false},
		{"UTC", "lte_date:2026-01-01", day.UTC(), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			val := tt.val
			for _, v := range []any{val, &val} {
				vld := validate.Map(map[string]any{"at": v})
				vld.StringRule("at", tt.rule)
				assert.Eq(t, tt.want, vld.Validate())
			}
		})
	}
}

func TestDateRulesOnTimeFields(t *testing.T) {
	type event struct {
		Start time.Time   `validate:"required|gt_date:2020-01-01"`
		End   *time.Time  `validate:"lt_date:2030-01-01"`
		Days  []time.Time `validate:"required"`
	}

	end := time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC)
	ev := &event{Start: end, End: &end, Days: []time.Time{end}}
	v := validate.Struct(ev)
	assert.True(t, v.Validate())
	assert.Empty(t, v.Errors)

	ev.Start = time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC)
	v = validate.Struct(ev)
	assert.False(t, v.Validate())
	assert.Eq(t, "Start value should be after 2020-01-01", v.Errors.One())

	// each element of a slice
	v = validate.Map(map[string]any{"days": []time.Time{end, end}})
	v.StringRule("days.*", "gt_date:2020-01-01")
	assert.True(t, v.Validate())
}
