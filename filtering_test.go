package validate

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/x/assert"
)

func TestFilterOnStruct(t *testing.T) {
	ris := assert.New(t)
	u := &struct {
		// Age  int    `filter:"uint" validate:"int"`
		Tres string `filter:"upper" validate:"required|in:ONE,TWO,THREE" `
		Name string `filter:"upper" validate:"string"`
	}{
		"one", "inhere",
	}

	v := New(u)
	r := v.ValidateR()
	ris.True(r.IsOK())

	// since 1.1.4 filtered value will update to source
	ris.Equal("ONE", u.Tres)
	ris.Equal("INHERE", u.Name)

	// bind filtering and validated data to struct
	err := r.BindSafeData(u)
	ris.Nil(err)
	ris.Equal("ONE", u.Tres)
	ris.Equal("INHERE", u.Name)
}

func TestAddFilter(t *testing.T) {
	is := assert.New(t)
	is.Panics(func() {
		AddFilter("myFilter", "invalid")
	})
	is.Panics(func() {
		AddFilter("myFilter", func() {})
	})
	is.Panics(func() {
		AddFilter("bad-name", func() {})
	})
	is.Panics(func() {
		AddFilter("", func() {})
	})
	is.Panics(func() {
		AddFilter("myFilter", func(_ string) (bool, int) { return false, 0 })
	})
	is.Panics(func() {
		AddFilter("myFilter", func() any { return nil })
	})

	AddFilters(M{
		"myFilter0": func(_ any) string { return "myFilter0" },
	})
	AddFilter("myFilter1", func(_ any) string { return "myFilter1" })

	v := New(map[string]any{
		"name": " inhere ",
		"age":  " 50 ",
		"key0": "val0",
		"key1": "val1",
		"tags": "go,php",
	})
	v.AddFilters(M{
		"myFilter2": func(_ any, a, b string) (string, error) { return "myFilter2:" + a + b, nil },
	})
	v.FilterRule("key0", "myFilter0")
	v.FilterRules(MS{
		"key1": "myFilter2:a,b",
		"name": "trim|upper",
		"tags": "str2arr:,",
		//
		"age, not-exist": "trim|int",
	})

	is.Panics(func() {
		v.FilterRule("", "")
	})

	v.Sanitize() // do filtering
	v.Sanitize() // repeat call
	r := v.ValidateR()
	is.True(r.IsOK())
	is.Equal(50, r.Filtered("age"))
	is.Equal("INHERE", r.Filtered("name"))
	is.Equal("myFilter0", r.Filtered("key0"))
	is.Equal("myFilter2:ab", r.Filtered("key1"))
	is.Contains(fmt.Sprint(r.FilteredData()), "key0:myFilter0")

	v.Trans().AddMessage("new-key", "msg text")
	is.True(v.Trans().HasMessage("new-key"))
	is.Equal("msg text", v.Trans().Message("new-key", "some"))
	is.Equal("SOME field did not pass validation", v.Trans().Message("not-exist", "SOME"))
	v.Trans().Reset()
	is.False(v.Trans().HasMessage("new-key"))

	// filter fail
	v = New(SValues{
		"name": {"inhere"},
	})
	v.AddFilter("myFilter3", func(s string) (string, error) {
		return s, fmt.Errorf("report a error")
	})
	v.FilterRules(MS{
		"name": "invalid|int",
	})
	v.Filtering()
	is.True(v.IsFail())
	is.Contains(v.Errors, "_filter")

	v = New(url.Values{
		"age": {"invalid"},
	})
	v.AddFilter("myFilter3", func(s string) (string, error) {
		return s, fmt.Errorf("report a error")
	})
	v.FilterRules(MS{
		"age": "myFilter3",
	})
	v.Filtering()
	is.True(v.IsFail())
	is.Equal("age: report a error", v.Errors.FieldOne("_filter"))
}

// check panic caused nil value with custom filter
func TestFilterRuleNilValue(t *testing.T) {
	AddFilter("X", func(in any) any {
		return in
	})

	v := Map(map[string]any{
		"bad": nil,
	})
	v.FilterRule("bad", "X")

	assert.NotEmpty(t, v.data.Src())
	assert.NotPanics(t, func() {
		v.Validate()
	})
}

func TestFilterRule_Apply_error(t *testing.T) {
	v := New(map[string]any{
		"testField": "testValue",
	})

	// 定义一个模拟的过滤器函数，该函数总是返回一个错误
	mockFilterFunc := func(val any) (any, error) {
		return nil, errorx.Rawf("mock error, val: %v", val)
	}
	v.AddFilter("mockFilter", mockFilterFunc)

	// add filter rule
	v.FilterRule("testField", "mockFilter")

	// 调用 Apply 方法，并检查是否返回了预期的错误
	assert.False(t, v.Filtering())
	err := v.Errors.OneError()
	assert.Err(t, err)
	assert.ErrMsg(t, err, "testField: mock error, val: testValue")
}

func TestFilterRule_colonInArgs(t *testing.T) {
	tests := []struct {
		rule string
		val  string
		want any
	}{
		// the last char of the args can be a colon
		{"trimRight::", "Name:", "Name"},
		{"trim|trimRight::", " Name: ", "Name"},
		{"trimRight::|upper", "Name:", "NAME"},
		{"str2arr::", "a:b:c", []string{"a", "b", "c"}},
		{"cutPrefix:urn:", "urn:isbn:1", "isbn:1"},
		// a colon without args is still ignored
		{"trim:", " a ", "a"},
		{"trim|:", " a ", "a"},
		{"int|:", "12", 12},
		{":trim:|:|upper|", " a ", "A"},
	}
	for _, tt := range tests {
		t.Run(tt.rule, func(t *testing.T) {
			v := New(map[string]any{"field": tt.val})
			v.AddFilter("cutPrefix", strings.TrimPrefix)
			v.FilterRule("field", tt.rule)

			r := v.ValidateR()
			assert.True(t, r.IsOK())
			assert.Eq(t, tt.want, r.Filtered("field"))
		})
	}
}

func TestFilterRule_colonInTagArgs(t *testing.T) {
	u := &struct {
		Label string `filter:"trimRight::"`
	}{"Name:"}

	assert.True(t, New(u).Validate())
	assert.Eq(t, "Name", u.Label)
}

func TestFilterRule_onlySeparators(t *testing.T) {
	for _, rule := range []string{":", "::", "|:|"} {
		assert.Panics(t, func() {
			New(map[string]any{"field": "a"}).FilterRule("field", rule)
		})
	}
}
