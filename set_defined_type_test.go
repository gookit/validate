package validate

import (
	"fmt"
	"testing"
	"time"

	"github.com/gookit/goutil/x/assert"
)

type (
	setStatus int
	setLevel  uint8
	setRate   float64
	setFlag   bool
	setName   string
)

func TestStructData_Set_definedType(t *testing.T) {
	type conf struct {
		Status  setStatus
		Level   setLevel
		Rate    setRate
		Flag    setFlag
		Name    setName
		Timeout time.Duration
		Ptr     *setStatus
		FlagPtr *setFlag
	}

	status, flag := setStatus(2), setFlag(true)
	tests := []struct {
		field  string
		val    any
		newVal any
		want   conf
	}{
		{"Status", "2", setStatus(2), conf{Status: 2}},
		{"Level", "255", setLevel(255), conf{Level: 255}},
		{"Rate", "1.5", setRate(1.5), conf{Rate: 1.5}},
		{"Flag", "true", setFlag(true), conf{Flag: true}},
		{"Name", 1.5, setName("1.5"), conf{Name: "1.5"}},
		{"Timeout", "1000", time.Microsecond, conf{Timeout: time.Microsecond}},
		{"Ptr", "2", setStatus(2), conf{Ptr: &status}},
		{"FlagPtr", "true", setFlag(true), conf{FlagPtr: &flag}},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s=%v", tt.field, tt.val), func(t *testing.T) {
			u := &conf{}
			d, err := FromStruct(u)
			assert.NoErr(t, err)

			assert.NotPanics(t, func() {
				newVal, err := d.Set(tt.field, tt.val)
				assert.NoErr(t, err)
				assert.Eq(t, tt.newVal, newVal)
			})
			assert.Eq(t, tt.want, *u)
		})
	}
}

func TestStructData_Set_definedTypeError(t *testing.T) {
	type conf struct {
		Status setStatus
		Level  setLevel
	}

	u := &conf{Status: 1, Level: 1}
	d, err := FromStruct(u)
	assert.NoErr(t, err)

	_, err = d.Set("Level", "256")
	assert.ErrSubMsg(t, err, "value overflow uint8")
	_, err = d.Set("Level", 256)
	assert.ErrSubMsg(t, err, "value overflow uint8")
	_, err = d.Set("Status", "two")
	assert.Err(t, err)
	// the fields are left as they were
	assert.Eq(t, conf{Status: 1, Level: 1}, *u)
}

func TestStruct_defaultValue_definedType(t *testing.T) {
	type conf struct {
		Status  setStatus     `validate:"default:2|in:1,2|min:1"`
		Rate    setRate       `validate:"default:1.5|min:1"`
		Flag    setFlag       `validate:"default:true|bool"`
		Timeout time.Duration `validate:"default:1000|min:1"`
		Ptr     *setStatus    `validate:"default:2|max:1"`
	}

	u := &conf{}
	v := Struct(u)
	v.StopOnError = false
	v.CheckDefault = true

	assert.NotPanics(t, func() {
		assert.False(t, v.Validate())
	})
	// the rules check the default value: only Ptr is out of range
	assert.Len(t, v.Errors, 1)
	assert.Eq(t, "Ptr max value is 1", v.Errors.One())

	status := setStatus(2)
	assert.Eq(t, conf{Status: 2, Rate: 1.5, Flag: true, Timeout: time.Microsecond, Ptr: &status}, *u)
}
