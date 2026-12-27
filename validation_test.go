package validate

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gookit/goutil/dump"
	"github.com/gookit/goutil/x/assert"
)

var mpSample = M{
	"age":   100,
	"name":  "inhere",
	"oldSt": 1,
	"newSt": 2,
	"email": "some@e.com",
	"items": []string{"a"},
}

func TestMap(t *testing.T) {
	is := assert.New(t)

	v := New(mpSample)
	v.AddRule("name", "required")
	v.AddRule("name", "minLen", 7)
	v.AddRule("age", "max", 99)
	v.AddRule("age", "min", 1)

	r := v.ValidateR()
	is.False(r.IsOK())
	is.Equal("name min length is 7", r.Errors.FieldOne("name"))
	is.Empty(r.SafeData())

	v = New(nil)
	is.Contains(v.Errors.String(), "invalid input data")
	is.False(v.Validate())

	// test panic
	v1 := New(mpSample)
	is.Panics(func() {
		// Max(val, max) only one arg
		v1.AddRule("age", "max", 99, 34)
		v1.Validate()
	})

	v = New(mpSample)
	v.StringRule("newSt", "") // will ignore
	v.StringRule("newSt", "gtField:oldSt")
	v.StringRule("newSt", "gteField:oldSt")
	v.StringRule("newSt", "neField:oldSt")
	v.StringRule("oldSt", "ltField:newSt")
	v.StringRule("oldSt", "lteField:newSt")
	is.True(v.Validate())

	v = New(M{"age": 12.34})
	v.AddRule("age", "int")
	is.False(v.Validate())
	is.Equal("age value must be an integer", v.Errors.One())
}

func TestValidation_max_invalidArg(t *testing.T) {
	is := assert.New(t)

	v := New(mpSample)
	// invalid args
	v.AddRule("age", "max", nil)
	// v.AddRule("age", "max", []string{"a"})
	is.False(v.Validate())
	// is.Contains(v.Errors.String(), "cannot convert invalid to arg#1(int64)")
	// since 1.3.2+ max, min input params is update to any
	is.Contains(v.Errors.String(), "max: age max value is <nil>")
}

func TestValidation_StringRule(t *testing.T) {
	is := assert.New(t)

	v := Map(mpSample)
	v.StringRules(MS{
		"name":  "string|len:6|minLen:2|maxLen:10",
		"oldSt": "lt:5|gt:0|in:1,2,3|notIn:4,5",
		"age":   "max:100",
	})
	v.StringRule("newSt", "required|int:1|gtField:oldSt")
	ok := v.Validate()
	is.True(ok)

	v = Map(M{
		"oldSt": 2,
		"newSt": 2,
	})
	v.StringRule("oldSt", "eqField:newSt")
	v.StringRule("newSt", "required|int:1,5")
	is.True(v.Validate())
	is.Equal("", v.Errors.One())
}

func TestErrorMessages(t *testing.T) {
	is := assert.New(t)

	v := Map(mpSample)
	v.AddRule("name", "minLen", 8).SetMessage("custom msg0")
	is.False(v.Validate())
	is.Equal("custom msg0", v.Errors.One())

	v = Map(mpSample)
	v.StopOnError = false
	v.AddRule("oldSt, newSt", "min", 3).SetMessages(MS{
		"oldSt": "oldSt's err msg",
		"newSt": "newSt's err msg",
	})

	r := v.ValidateR()
	is.False(r.IsOK())
	is.Equal("oldSt's err msg", r.Errors.FieldOne("oldSt"))
	is.Equal("newSt's err msg", r.Errors.FieldOne("newSt"))
	// test binding
	u := struct {
		Age  int
		Name string
	}{}
	err := r.BindStruct(&u)
	is.Nil(err)
	is.Equal(0, u.Age)

	// context validators
	is.False(v.GtField([]int{2}, "age"))
	is.False(v.GtField(2, "items"))
	is.False(v.GtField("a", "items"))

	// SetMessages, key is "field.validator"
	v = Map(mpSample)
	v.AddRule("name", "int").SetMessages(MS{
		"name.int": "HH, value must be INTEGER",
	})
	is.False(v.Validate())
	is.Equal("HH, value must be INTEGER", v.Errors.FieldOne("name"))

	// AddMessages
	v = Map(mpSample)
	v.AddMessages(MS{"isInt": "value must be INTEGER!"})
	v.AddRule("name", "isInt")
	is.False(v.Validate())
	is.Equal("value must be INTEGER!", v.Errors.FieldOne("name"))
}

// UserForm struct
type UserForm struct {
	Name         string                  `validate:"required|minLen:7"`
	Email        string                  `validate:"email"`
	CreateAt     int                     `validate:"email"`
	Safe         int                     `validate:"-"`
	UpdateAt     time.Time               `validate:"required"`
	Code         string                  `validate:"customValidator"`
	Status       int                     `validate:"required|gtField:Extra.0.Status1"`
	Extra        []ExtraInfo             `validate:"required"`
	CustomString map[CustomString]string `validate:"-"`
	protected    string
}

// ExtraInfo data
type ExtraInfo struct {
	Github  string `validate:"required|url"` // tags is invalid
	Status1 int    `validate:"required|int"`
}

// CustomString is a named string type
type CustomString string

// custom validator in the source struct.
func (f UserForm) CustomValidator(val string) bool {
	return len(val) == 4
}

func (f UserForm) ConfigValidation(v *Validation) {
	v.AddTranslates(MS{
		"Safe": "Safe-Name",
	})
}

// Messages you can custom define validator error messages.
func (f UserForm) Messages() map[string]string {
	return MS{
		"required":      "oh! the {field} is required",
		"Name.required": "message for special field",
	}
}

// Translates you can be custom field translates.
func (f UserForm) Translates() map[string]string {
	return MS{
		"Name":  "User Name",
		"Email": "User Email",
	}
}

func TestStruct(t *testing.T) {
	is := assert.New(t)
	u := &UserForm{
		Name: "inhere",
	}
	v := Struct(u)
	dump.V(v.Trans().FieldMap(), v.Trans().LabelMap())

	// check trans data
	is.False(v.Trans().HasField("Name"))
	is.True(v.Trans().HasLabel("Safe"))
	is.True(v.Trans().HasMessage("Name.required"))

	// test trans
	v.Trans().AddMessage("custom", "message0")
	is.True(v.Trans().HasMessage("custom"))
	// is.Contains(v.Trans().FieldMap(), "Name")
	is.Contains(v.Trans().LabelMap(), "Name")
	is.Equal("User Name", v.Trans().LabelName("Name"))

	// validate
	v.StopOnError = false
	r := v.ValidateR()
	is.True(r.Fail())
	is.False(r.IsOK())
	is.Equal("User Name min length is 7", r.Errors.FieldOne("Name"))
	is.Equal("oh! the UpdateAt is required", r.Errors.FieldOne("UpdateAt"))
	is.Empty(r.SafeData())
	is.Empty(r.FilteredData())

	u.Name = "new name"
	u.Status = 3
	u.Extra = []ExtraInfo{
		{"xxx", 4},
	}
	u.UpdateAt = time.Now()
	v = Struct(u)
	is.False(v.Validate())
	is.Equal("Status value must be greater than the field Extra.0.Status1", v.Errors.One())

	u.Status = 5
	u.Extra = []ExtraInfo{
		{"xxx", 4},
	}
	v = Struct(u)
	v.Validate()

	is.True(v.IsOK())
	is.True(v.Validate())
}

func TestStruct_use_method_validate(t *testing.T) {
	is := assert.New(t)
	u := &UserForm{
		Name:     "inhere at",
		Code:     "inhere",
		UpdateAt: time.Now(),
	}
	v := Struct(u)

	err := v.ValidateE()
	is.Error(err)
	is.Equal(`{"Code":{"customValidator":"Code field did not pass validation"}}`, string(err.JSON()))
}

func TestJSON(t *testing.T) {
	is := assert.New(t)

	jsonStr := `{
	"name": "inhere",
	"age": 100
}`
	v := JSON(jsonStr)

	v.StopOnError = false
	v.ConfigRules(MS{
		"name": "required|minLen:7",
		"age":  "required|int|range:1,99",
	})

	r := v.ValidateR()
	is.False(r.IsOK())
	is.Empty(r.SafeData())

	is.Contains(r.Errors, "age")
	is.Contains(r.Errors, "name")
	is.Contains(r.Errors.String(), "name min length is 7")
	is.Contains(r.Errors.String(), "age value must be in the range 1 - 99")

	// test set
	iv, ok := v.Raw("type")
	is.False(ok)
	is.Nil(iv)
	// set new field
	err := v.Set("type", 2)
	is.Nil(err)
	iv, ok = v.Raw("type")
	is.True(ok)
	is.Equal(2, iv)

	_, err = FromJSONBytes([]byte("invalid"))
	is.Error(err)
	d, err := FromJSONBytes([]byte(jsonStr))
	is.Nil(err)
	v = d.Create()
	v.StringRules(MS{
		"name": "string:6,12",
		"age":  "range:1,100",
	})
	// float to int
	fl := v.FilterRule("age", "int")
	is.Equal([]string{"age"}, fl.Fields())
	r = v.ValidateR()
	is.True(r.IsOK())
	is.Equal(100, r.SafeData()["age"])
	is.Equal("inhere", r.SafeData()["name"])
}

func TestFromQuery(t *testing.T) {
	is := assert.New(t)
	data := url.Values{
		"name": []string{"inhere"},
		"age":  []string{"10"},
	}

	v := FromQuery(data).Create()
	v.StopOnError = false
	v.FilterRule("age", "int")
	v.StringRules(MS{
		"name": "required|minLen:7",
		"age":  "required|int|min:10",
	})

	val, ok := v.Raw("name")
	is.True(ok)
	is.Equal("inhere", val)
	r := v.ValidateR()
	is.False(r.IsOK())
	is.Equal("name min length is 7", r.Errors.FieldOne("name"))
	is.Empty(r.SafeData())

	v = FromQuery(data).Validation(fmt.Errorf("an error"))
	is.Equal("an error", v.Errors.One())

	// change global opts
	Config(func(opt *GlobalOption) {
		opt.StopOnError = false
		opt.SkipOnEmpty = false
	})
	v = FromQuery(data).Create()
	v.StringRules(MS{
		"name": "file",
		"age":  "image",
	})

	is.False(v.Validate())
	// revert
	gOpt.StopOnError = true
	gOpt.SkipOnEmpty = true
	is.Len(v.Errors, 2)
	is.Contains(v.Errors.All(), "age")
	is.Contains(v.Errors.All(), "name")
}

func TestValidate_Request(t *testing.T) {
	is := assert.New(t)

	// =================== GET query data ===================
	r, _ := http.NewRequest(http.MethodGet, "/users?page=1&size=10&name= inhere ", nil)
	v := Request(r)
	v.StringRule("page", "required|min:1", "int")
	// v.StringRule("status", "required|min:1")
	v.StringRule("size", "required|min:1", "int")
	v.StringRule("status", "min:1", "int")
	v.StringRule("name", "minLen:5", "trim|upper")
	vr := v.ValidateR()
	is.True(vr.IsOK())
	is.Equal(10, vr.SafeVal("size"))
	is.Equal(1, vr.SafeVal("page"))
	is.Equal(nil, vr.SafeVal("status"))
	is.Equal("INHERE", vr.SafeVal("name"))

	// =================== POST: form data ===================
	body := strings.NewReader("name= inhere &age=50&remember=yes&email=eml@a.com")
	r, _ = http.NewRequest(http.MethodPost, "/users", body)
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// create data
	d, err := FromRequest(r)
	is.Nil(err)

	// create validation
	v = d.Validation()
	v.FilterRules(MS{
		"age":      "trim|int",
		"name":     "trim|ucFirst",
		"remember": "bool",
	})
	v.StringRules(MS{
		"name":     "string|minLen:5",
		"age":      "int|min:1",
		"email":    "email",
		"remember": "-", // mark is safe. don't validate, collect to safe data.
	})
	vr = v.ValidateR() // validate
	// fmt.Println(v.Errors, v.safeData)
	is.True(vr.IsOK())
	fmt.Println(vr.Errors)
	val, ok := vr.Safe("name")
	is.True(ok)
	is.Equal("Inhere", val)
	is.Equal(50, vr.SafeVal("age"))
	is.Equal("eml@a.com", vr.SafeVal("email"))
	is.Equal("Inhere", vr.SafeVal("name"))
	is.Equal(true, vr.SafeVal("remember"))
}

func TestFromRequest_FileForm(t *testing.T) {
	is := assert.New(t)

	// =================== POST: file data form ===================
	buf := new(bytes.Buffer)
	mw := multipart.NewWriter(buf)
	w, err := mw.CreateFormFile("file", "test.jpg")
	if is.NoErr(err).IsOk() {
		// write file content, this is jpg file start content
		_, _ = w.Write([]byte("\xFF\xD8\xFF"))
	}
	_ = mw.WriteField("age", "24")
	_ = mw.WriteField("name", "inhere")
	_ = mw.Close()

	r, _ := http.NewRequest(http.MethodPost, "/users", buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	// - create data
	d, err := FromRequest(r, defaultMaxMemory)
	is.NoErr(err)
	fd, ok := d.(*FormData)
	is.True(ok)
	is.True(fd.HasFile("file"))
	is.Equal("inhere", fd.String("name"))
	is.Equal(24, fd.Int("age"))

	bts, err := fd.FileBytes("file")
	is.NoErr(err)
	is.Equal([]byte("\xFF\xD8\xFF"), bts)
	bts, err = fd.FileBytes("not-exist")
	is.Nil(bts)
	is.NoErr(err)
	is.Equal("", fd.FileMimeType("not-exist"))
	is.Equal("image/jpeg", fd.FileMimeType("file"))

	// - create validation
	v := d.Validation()
	v.StringRules(MS{
		"age":  "min:1",
		"file": "required|mimeTypes:image/jpeg,image/jpg",
	})
	v.AddRule("name", "alpha")
	v.AddRule("file", "file")
	v.AddRule("file", "image", "jpg", "jpeg")
	v.AddRule("file", "mimeTypes", "image/jpeg")
	v.Validate()
	is.True(v.IsOK())

	ok = v.IsFormImage(fd, "file")
	is.True(ok)

	ok = v.InMimeTypes(fd, "not-exist", "image/jpg")
	is.False(ok)

	// clear rules
	v.Reset()
	v.AddRule("file", "mimes")
	is.PanicsMsg(func() {
		v.Validate()
	}, "validate: not enough parameters for validator 'mimes'!")
}

func TestFromRequest_MultiFileForm(t *testing.T) {
	is := assert.New(t)

	// =================== POST: files data form ===================
	buf := new(bytes.Buffer)
	mw := multipart.NewWriter(buf)

	// single file
	w, err := mw.CreateFormFile("file", "test.txt")
	is.NoErr(err)
	_, _ = w.Write([]byte("hello world"))

	// images file
	w, err = mw.CreateFormFile("images", "a.jpg")
	is.NoErr(err)
	_, _ = w.Write([]byte("\xFF\xD8\xFF"))

	// mixed mime type files
	mixedFiles := []struct {
		Name string
		Data []byte
	}{
		{"a.txt", []byte("hello text")},
		{"b.pdf", []byte("%PDF-1.4")},
	}

	for _, f := range mixedFiles {
		w, err := mw.CreateFormFile("docs", f.Name)
		is.NoErr(err)
		_, _ = w.Write(f.Data)
	}

	_ = mw.Close()

	r, _ := http.NewRequest(http.MethodPost, "/upload", buf)
	r.Header.Set("Content-Type", mw.FormDataContentType())

	d, err := FromRequest(r, defaultMaxMemory)
	is.NoErr(err)
	fd, ok := d.(*FormData)
	is.True(ok)

	// - create validation
	v := d.Validation()
	ok = v.IsFormImage(fd, "images")
	is.True(ok)

	v.AddRule("images.*", "image", "png")
	v.Validate()
	is.False(v.IsOK())

	v.Reset()
	v.AddRule("docs.*", "mime", "text/plain")
	v.Validate()
	is.False(v.IsOK())

	// add a non-file rule (e.g. required), otherwise the field won’t be included in safeData and BindSafeData will be ignored.
	v.Reset()
	v.AddRule("file", "required")
	v.AddRule("file", "file")
	v.AddRule("images.*", "required")
	v.AddRule("images.*", "image", "jpg", "jpeg")
	v.AddRule("images.*", "mimeTypes", "image/jpeg")
	v.AddRule("docs.*", "required")
	v.AddRule("docs.*", "file")
	v.AddRule("docs.*", "mime", "text/plain", "application/pdf")
	vr := v.ValidateR()
	is.True(vr.IsOK())

	var files struct {
		File   *multipart.FileHeader   `form:"file"`
		Images []*multipart.FileHeader `form:"images"`
		Docs   []*multipart.FileHeader `form:"docs"`
	}
	err = vr.BindSafeData(&files)
	is.NoErr(err)
	is.NotNil(files.File)
	is.Len(files.Images, 1)
	is.Len(files.Docs, 2)

}

func TestFormImageAndMimeTypes_MissingArrayField(t *testing.T) {
	is := assert.New(t)
	fd := newFormData()
	v := fd.Validation()

	is.False(v.IsFormImage(fd, "missing"))
	is.False(v.IsFormImage(fd, "missing.*"))
	is.False(v.InMimeTypes(fd, "missing", "image/jpeg"))
	is.False(v.InMimeTypes(fd, "missing.*", "image/jpeg"))

	v.SkipOnEmpty = false
	v.AddRule("missing.*", "image")
	is.False(v.Validate())

	v.Reset()
	v.SkipOnEmpty = false
	v.AddRule("missing.*", "mimeTypes", "image/jpeg")
	is.False(v.Validate())
}

func TestFromRequest_JSON(t *testing.T) {
	// =================== POST: JSON body ===================
	body := `{
		"name": " inhere ",
		"age": 100
	}`

	tests := []struct {
		name    string
		header  string
		body    string
		failure bool
	}{
		{
			name:   "valid JSON content type #1",
			header: "application/json",
			body:   body,
		},
		{
			name:   "valid JSON content type #2",
			header: "application/activity+json",
			body:   body,
		},
		{
			name:   "valid JSON content type #3",
			header: "application/geo+json-seq",
			body:   body,
		},
		{
			name:   "valid JSON content type #4",
			header: "application/json-patch+json",
			body:   body,
		},
		{
			name:   "valid JSON content type #5",
			header: "application/vnd.api+json",
			body:   body,
		},
		{
			name:   "valid JSON content type #6",
			header: "application/vnd.capasystems-pg+json",
			body:   body,
		},
		{
			name:   "valid JSON content type #7",
			header: "application/vnd.ims.lti.v2.toolconsumerprofile+json",
			body:   body,
		},
		{
			name:   "invalid JSON content type #1",
			header: "foo/bar+json-seq",
			body:   "",
		},
		{
			name:   "invalid JSON content type #2",
			header: "application/xml",
			body:   "",
		},
		{
			name:   "invalid JSON content type #3",
			header: "application/invalidjson",
			body:   "",
		},
		{
			name:   "invalid JSON content type #4",
			header: "application/invalid-json-seq",
			body:   "",
		},
		{
			name:   "invalid JSON content type #5",
			header: "application/+json",
			body:   "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			is := assert.New(t)

			r, _ := http.NewRequest(http.MethodPost, "/users", strings.NewReader(test.body))
			r.Header.Set("Content-Type", test.header)

			// - create data
			d, err := FromRequest(r)

			if test.body != "" {
				user := &struct {
					Age  int
					Name string
				}{}
				md, ok := d.(*MapData)
				is.True(ok)
				err = md.BindJSON(user)
				is.Nil(err)
				is.Equal(100, user.Age)
				is.Equal(" inhere ", user.Name)

				// - create validation
				v := d.Create()
				v.StringRule("name", "-", "trim|upper")
				vr := v.ValidateR() // validate
				is.True(vr.IsOK())
				err = vr.BindSafeData(user)
				is.NoErr(err)
				is.Equal("INHERE", user.Name)
			} else {
				is.Nil(d)
				is.Error(err)
			}
		})
	}
}

func TestFieldCompare(t *testing.T) {
	is := assert.New(t)
	v := Map(mpSample)
	v.StopOnError = false
	v.StringRules(MS{
		"oldSt": "gteField:notExist|gtField:notExist",
		"newSt": "lteField:notExist|ltField:notExist",
		"name":  "neField:notExist",
		"age":   "eqField:notExist",
	})
	v.Validate()
	is.False(v.IsOK())
	emp := v.Errors.All()
	is.Len(emp, 4)
	is.Contains(emp, "age")
	is.Contains(emp, "name")
	is.Contains(emp, "oldSt")
	is.Contains(emp, "newSt")
}

func TestValidationScene(t *testing.T) {
	is := assert.New(t)
	mp := M{
		"name": "inhere",
		"age":  100,
	}

	v := Map(mp)
	v.StopOnError = false
	v.StringRules(MS{
		"name": "minLen:7",
		"age":  "min:101",
	})
	v.WithScenarios(SValues{
		"create": []string{"name", "age"},
		"update": []string{"name"},
	})

	// on scene "create"
	ok := v.Validate("create")
	is.False(ok)
	is.False(v.Errors.Empty())
	is.Equal("create", v.Scene())
	is.Equal([]string{"name", "age"}, v.SceneFields())
	is.Contains(v.Errors.Error(), "age")
	is.Contains(v.Errors.Error(), "name")

	// on scene "update"
	v.ResetResult()
	v.InScene("update")
	is.Equal("update", v.Scene())
	is.Equal([]string{"name"}, v.SceneFields())
	ok = v.Validate()
	is.False(ok)
	is.Contains(v.Errors, "name")
	is.NotContains(v.Errors, "age")
	is.Equal("", v.Errors.FieldOne("age"))
	is.Equal("name min length is 7", v.Errors.One())
}

func TestAddValidator(t *testing.T) {
	is := assert.New(t)

	is.Panics(func() {
		AddValidator("myCheck", "invalid")
	})
	is.Panics(func() {
		AddValidator("bad-name", func() {})
	})
	is.Panics(func() {
		AddValidator("", func() {})
	})
	is.Panics(func() {
		AddValidator("myCheck", func() {})
	})
	is.Panics(func() {
		AddValidator("myCheck", func() bool { return false })
	})
	is.Panics(func() {
		AddValidator("myCheck", func(val any) {})
	})

	is.Contains(Validators(), "min")

	AddValidator("myCheck0", func(val any) bool {
		return true
	})
	AddValidators(M{
		"myCheck1": func(val any) bool {
			return true
		},
	})

	v := Map(mpSample)
	is.True(v.HasValidator("int"))
	is.True(v.HasValidator("min"))
	is.True(v.HasValidator("myCheck0"))
	is.True(v.HasValidator("myCheck1"))
	is.False(v.HasValidator("myCheck"))

	is.Panics(func() {
		v.AddValidator("myFunc2", func() {})
	})

	v.AddValidator("myFunc3", func(val any) bool {
		return true
	})
	v.AddValidators(M{
		"myFunc4": func(val any) bool {
			return true
		},
	})
	is.True(v.HasValidator("myFunc3"))
	is.True(v.HasValidator("myFunc4"))
	is.False(v.HasValidator("myFunc2"))

	is.Contains(v.Validators(false), "gtField")
	is.Contains(v.Validators(false), "myFunc4")
	is.NotContains(v.Validators(false), "min")
	is.Contains(v.Validators(true), "min")
}

// TestAllocsNewEmpty locks in the P5b optimization: newEmpty no longer eagerly
// builds the 16 build-in context validators (16 bound-method reflect.Value +
// 16 funcMeta). They are bound lazily on first lookup instead. Before P5b
// newEmpty was ~51 allocs/op (profiling); after, it is a couple of allocs.
func TestAllocsNewEmpty(t *testing.T) {
	avg := testing.AllocsPerRun(500, func() {
		v := newEmpty()
		_ = v
	})
	assert.True(t, avg <= 8, "newEmpty allocs/op should be low (<=8), got %v", avg)
}

// TestCtxValidatorLazyBuild verifies the lazily-bound context validators bind
// the real receiver and behave identically to the previous eager construction:
//   - HasValidator returns true even before any lookup;
//   - the reflect-Call family (eqField) works with the bound receiver;
//   - the switch-direct family (requiredIf) still works.
func TestCtxValidatorLazyBuild(t *testing.T) {
	is := assert.New(t)

	v := newEmpty()
	// not yet built, but always reported as available
	is.True(v.HasValidator("eqField"))
	is.True(v.HasValidator("requiredIf"))
	is.True(v.HasValidator("isImage"))

	// eqField uses the reflect Call path -> needs the bound receiver v
	v1 := Map(M{"foo": "abc", "bar": "abc"})
	v1.StringRule("foo", "eqField:bar")
	is.True(v1.Validate())

	v2 := Map(M{"foo": "abc", "bar": "xyz"})
	v2.StringRule("foo", "eqField:bar")
	is.False(v2.Validate())

	// requiredIf uses the switch-direct path
	v3 := Map(M{"foo": "", "bar": "yes"})
	v3.StringRule("foo", "requiredIf:bar,yes")
	is.False(v3.Validate())
}

func TestValidation_ValidateData(t *testing.T) {
	d := FromMap(M{
		"name": "inhere",
		"json": `{"k": "v"}`,
	})

	v := NewEmpty()
	v.StringRules(MS{
		"json": "json",
	})

	ok := v.ValidateData(d)
	assert.True(t, ok)
	assert.True(t, v.IsOK())

	// safe/filtered data now live on ValidResult (see result_test.go); here we
	// only verify ValidateData's boolean face and that Reset returns the instance
	// to a clean, re-runnable state.
	v.Reset()
	assert.True(t, v.IsOK())
	assert.True(t, v.Errors.Empty())
}

func TestGetSet_OnNilData(t *testing.T) {
	is := assert.New(t)

	// custom new
	v := &Validation{
		Errors: make(Errors),
	}

	// Get
	val, ok := v.Get("age")
	is.Nil(val)
	is.False(ok)

	// Raw
	val, ok = v.Raw("age")
	is.Nil(val)
	is.False(ok)

	// RawVal
	val = v.RawVal("age")
	is.Nil(val)

	// Set
	err := v.Set("age", 12)
	is.Error(err)

	// WithTrans
	v.WithTrans(NewTranslator())

	// AddErrorf
	v.AddErrorf("age", "check failed")
	is.Error(v.Errors)
	is.Equal("check failed", v.Errors.Random())
}

func TestBuiltInValidators(t *testing.T) {
	is := assert.New(t)
	v := New(M{"age": "12"})
	v.StringRule("age", "isNumber")
	is.True(v.Validate())
	v.Reset()

	v.StringRule("age", "isInt", "int")
	r := v.ValidateR()
	is.True(r.IsOK())
	is.Equal(12, r.SafeVal("age"))
	v.Reset()

	is.Panics(func() {
		v.StringRule("age", "not-exist")
		v.Validate()
	})
}

type WithArray struct {
	Extras []ExtraInfo `validate:"required|minLen:2"`
}
type WithPtrOfArray struct {
	Extras *[]ExtraInfo `validate:"required|minLen:2"`
}
type WithArrayPtr struct {
	Extras []*ExtraInfo `validate:"required|minLen:2"`
}

func TestStructWithArray(t *testing.T) {
	is := assert.New(t)
	v := New(WithArray{})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Len(v.Errors["Extras"], 1)
	is.Equal("Extras is required to not be empty", v.Errors["Extras"]["required"])

	v = New(WithArray{
		Extras: []ExtraInfo{
			{
				"xxx",
				1,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Len(v.Errors["Extras"], 1)
	is.Equal("Extras min length is 2", v.Errors["Extras"]["minLen"])

	v = New(WithArray{
		Extras: []ExtraInfo{
			{
				Github:  "xxx",
				Status1: 1,
			},
			{
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())

	v = New(WithArray{
		Extras: []ExtraInfo{
			{
				Github:  "",
				Status1: 0,
			},
			{
				Github:  "",
				Status1: 0,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Equal("Extras.0.Github is required to not be empty", v.Errors["Extras.0.Github"]["required"])

}

func TestStructWithArray_ptrOfArray(t *testing.T) {
	is := assert.New(t)

	v := New(WithPtrOfArray{
		Extras: &[]ExtraInfo{
			{
				Github:  "xxx",
				Status1: 1,
			},
			{
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())

	v = New(WithArrayPtr{
		Extras: []*ExtraInfo{
			{
				Github:  "",
				Status1: 0,
			},
			{
				Github:  "",
				Status1: 0,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Equal("Extras.0.Github is required to not be empty", v.Errors["Extras.0.Github"]["required"])

	v = New(WithArrayPtr{
		Extras: []*ExtraInfo{
			{
				Github:  "xxx",
				Status1: 1,
			},
			{
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())
}

func TestStructWithMap(t *testing.T) {
	type WithMap struct {
		Extras map[string]ExtraInfo `validate:"required|minLen:2"`
	}
	type WithPtrOfMap struct {
		Extras *map[string]ExtraInfo `validate:"required|minLen:2"`
	}
	type WithMapPtrs struct {
		Extras map[string]*ExtraInfo `validate:"required|minLen:2"`
	}

	is := assert.New(t)

	v := New(WithMap{})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Len(v.Errors["Extras"], 1)
	is.Equal("Extras is required to not be empty", v.Errors["Extras"]["required"])

	v = New(WithMap{
		Extras: map[string]ExtraInfo{
			"first": {
				"xxx",
				1,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	is.Len(v.Errors["Extras"], 1)
	is.Equal("Extras min length is 2", v.Errors["Extras"]["minLen"])

	v = New(WithMap{
		Extras: map[string]ExtraInfo{
			"first": {
				Github:  "xxx",
				Status1: 1,
			},
			"second": {
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())

	v = New(WithMap{
		Extras: map[string]ExtraInfo{
			"first": {
				Github:  "",
				Status1: 0,
			},
			"second": {
				Github:  "",
				Status1: 0,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	// Due to the peculiarities of the language, sometimes the first element may NOT be checked first
	key := "Extras.first.Github"
	if _, ok := v.Errors[key]["required"]; !ok {
		key = "Extras.second.Github"
	}
	is.Equal(fmt.Sprintf("%s is required to not be empty", key), v.Errors[key]["required"])

	v = New(WithPtrOfMap{
		Extras: &map[string]ExtraInfo{
			"first": {
				Github:  "xxx",
				Status1: 1,
			},
			"second": {
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())

	v = New(WithMapPtrs{
		Extras: map[string]*ExtraInfo{
			"first": {
				Github:  "",
				Status1: 0,
			},
			"second": {
				Github:  "",
				Status1: 0,
			},
		},
	})

	is.False(v.Validate())
	is.True(v.IsFail())
	is.Len(v.Errors, 1)
	// Due to the peculiarities of the language, sometimes the first element may NOT be checked first
	key = "Extras.first.Github"
	if _, ok := v.Errors[key]["required"]; !ok {
		key = "Extras.second.Github"
	}
	is.Equal(fmt.Sprintf("%s is required to not be empty", key), v.Errors[key]["required"])

	v = New(WithMapPtrs{
		Extras: map[string]*ExtraInfo{
			"first": {
				Github:  "xxx",
				Status1: 1,
			},
			"second": {
				Github:  "yyy",
				Status1: 2,
			},
		},
	})

	is.True(v.Validate())
	is.True(v.IsOK())
}

func TestValidation_GetWithDefault(t *testing.T) {
	type user struct {
		Name string `validate:"required|default:tom"`
		Age  int    `validate:"uint|default:23"`
	}

	u := &user{Age: 90}
	v := New(u)

	val, exist, isDef := v.GetWithDefault("Age")
	assert.True(t, exist)
	assert.Equal(t, 90, val)
	assert.False(t, isDef)

	val, exist, isDef = v.GetWithDefault("Name")
	assert.True(t, exist)
	assert.Equal(t, "tom", val)
	assert.True(t, isDef)
}

func TestValidation_GteField(t *testing.T) {
	type TestStruct struct {
		Start string `json:"start" validate:"date|minLen:10"`
		End   string `json:"end" validate:"date|minLen:10|gteField:start"`
	}

	ts := &TestStruct{
		Start: "2021-12-17",
		End:   "2020-12-16",
	}

	assert.False(t, Gte(ts.End, ts.Start))

	v := Struct(ts)
	ok := v.GteField(ts.End, "start")
	assert.False(t, ok)
}

func TestSceneFieldBoundaries(t *testing.T) {
	v := Map(M{})
	v.WithScenes(SValues{"edit": {"Order.Shipping", "Order.ID", "Items.*.SKU"}}).AtScene("edit")
	v.sceneFields = v.sceneFieldMap()

	for _, tc := range []struct {
		field string
		check bool
	}{
		{"Order", false},
		{"Order.ID", true},
		{"Order.Shipping.Address.City", true},
		{"Order.ShippingMethod", false},
		{"Order.Billing.Address.City", false},
		{"Items.12.SKU", true},
		{"Items.12.Price", false},
	} {
		if got := !v.isNotNeedToCheck(tc.field); got != tc.check {
			t.Errorf("check %q = %t, want %t", tc.field, got, tc.check)
		}
	}
}
