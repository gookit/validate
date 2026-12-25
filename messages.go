package validate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gookit/goutil/arrutil"
	"github.com/gookit/goutil/errorx"
	"github.com/gookit/goutil/strutil"
)

const defaultErrMsg = " field did not pass validation"

// some internal error definition
var (
	ErrUnaddressableField = errors.New("cannot set value as it was not passed-by-reference")
	ErrNoField            = errors.New("field not exist in the source data")

	ErrEmptyData   = errors.New("please input data use for validate")
	ErrInvalidData = errors.New("invalid input data")
)

// var emptyErrors = Errors{}

/*************************************************************
 * Validate Errors
 *************************************************************/

// Errors validate errors definition
//
// Example:
//
//	{
//		"field": {
//			"required": "error message",
//			"min_len": "error message1"
//		}
//	}
type Errors map[string]MS

// Empty no error
func (es Errors) Empty() bool {
	return len(es) == 0
}

// Add an error for the field
func (es Errors) Add(field, validator, message string) {
	if _, ok := es[field]; ok {
		es[field][validator] = message
	} else {
		es[field] = MS{validator: message}
	}
}

// One returns an random error message text
func (es Errors) One() string {
	return es.Random()
}

// ErrOrNil returns an random error, if no error returns nil
func (es Errors) ErrOrNil() error {
	return es.OneError()
}

// OneError returns an random error, if no error returns nil
func (es Errors) OneError() error {
	if len(es) == 0 {
		return nil
	}
	return errorx.Raw(es.Random())
}

// Random returns an random error message text
func (es Errors) Random() string {
	if len(es) > 0 {
		for _, fe := range es {
			return fe.One()
		}
	}
	return ""
}

// All get all errors data
func (es Errors) All() map[string]map[string]string {
	mm := make(map[string]map[string]string, len(es))
	for field, fe := range es {
		mm[field] = fe
	}
	return mm
}

// JSON encode
func (es Errors) JSON() []byte {
	bts, _ := json.Marshal(es) //nolint:errchkjson
	return bts
}

// Error string get
func (es Errors) Error() string {
	return es.String()
}

// String errors to string
func (es Errors) String() string {
	ln := len(es)
	if ln == 0 {
		return ""
	}

	// sort the field names, a map range would print the fields in a different
	// order on every call.
	fields := make([]string, 0, ln)
	for field := range es {
		fields = append(fields, field)
	}
	slices.Sort(fields)

	buf := new(bytes.Buffer)
	for _, field := range fields {
		fe := es[field]
		// only one error, return simple format: "field: message"
		if ln == 1 && len(fe) == 1 {
			for vName, msg := range fe {
				return fmt.Sprintf("%s: %s", vName, msg)
			}
		}

		fmt.Fprintf(buf, "%s:\n%s\n", field, fe.String())
	}

	return strings.TrimSpace(buf.String())
}

// HasField in the errors
func (es Errors) HasField(field string) bool {
	_, ok := es[field]
	return ok
}

// Field gets all errors for the field
func (es Errors) Field(field string) map[string]string {
	return es[field]
}

// FieldOne returns an error message for the field
func (es Errors) FieldOne(field string) string {
	if fe, ok := es[field]; ok {
		return fe.One()
	}
	return ""
}

/*************************************************************
 * Validator error messages
 *************************************************************/

// default internal error messages for all validators.
var builtinMessages = map[string]string{
	"_": "{field}" + defaultErrMsg, // default message
	// builtin
	"_validate": "{field} did not pass validation", // default validate message
	"_filter":   "{field} data is invalid",         // data filter error
	// int value
	"min": "{field} min value is %v",
	"max": "{field} max value is %v",
	// type check: int
	"isInt":  "{field} value must be an integer",
	"isInt1": "{field} value must be an integer and mix value is %d",      // has min check
	"isInt2": "{field} value must be an integer and in the range %d - %d", // has min, max check
	"isInts": "{field} value must be an int slice",
	"isUint": "{field} value must be an unsigned integer(>= 0)",
	// type check: string
	"isString":  "{field} value must be a string",
	"isString1": "{field} value must be a string and min length is %d", // has min len check
	// length
	"minLength": "{field} min length is %d",
	"maxLength": "{field} max length is %d",
	"length":    "{field} length must be equal to %v",
	// string length. calc rune
	"stringLength":  "{field} length must be in the range %d - %d",
	"stringLength1": "{field} min length is %d",
	"stringLength2": "{field} length must be in the range %d - %d",

	"isURL":       "{field} must be a valid URL address",
	"isFullURL":   "{field} must be a valid full URL address",
	"isActiveURL": "{field} must be an active and reachable URL",
	"regexp":      "{field} must match pattern %s",

	"isFile":  "{field} must be an uploaded file",
	"isImage": "{field} must be an uploaded image file",

	"enum":  "{field} value must be in the enum %v",
	"range": "{field} value must be in the range %v - %v",
	// rule-level logical OR (#292): %v renders the sub-validator name list
	"rule_one_of": "{field} did not satisfy any of: %v",
	// int compare
	"lt":       "{field} value should be less than %v",
	"gt":       "{field} value should be greater than %v",
	"isEqual":  "{field} value must be equal to %v",
	"notEqual": "{field} value cannot be equal to %v",
	"intEqual": "{field} value must be equal to %v",
	// required
	"required":           "{field} is required to not be empty",
	"requiredIf":         "{field} is required when {args0} is in {args1end}",
	"requiredUnless":     "{field} field is required unless {args0} is in {args1end}",
	"requiredWith":       "{field} field is required when {values} is present",
	"requiredWithAll":    "{field} field is required when {values} is present",
	"requiredWithout":    "{field} field is required when {values} is not present",
	"requiredWithoutAll": "{field} field is required when none of {values} are present",
	// field compare
	"eqField":  "{field} value must be equal the field %s",
	"neField":  "{field} value cannot be equal to the field %s",
	"ltField":  "{field} value should be less than the field %s",
	"lteField": "{field} value should be less than or equal to the field %s",
	"gtField":  "{field} value must be greater than the field %s",
	"gteField": "{field} value should be greater or equal to the field %s",
	// data type
	"bool":    "{field} value must be a bool",
	"float":   "{field} value must be a float",
	"slice":   "{field} value must be a slice",
	"map":     "{field} value must be a map",
	"array":   "{field} value must be an array",
	"strings": "{field} value must be a []string",
	"notIn":   "{field} value must not be in the given enum list %v",
	//
	"contains":       "{field} value does not contain %s",
	"stringContains": "{field} value does not contain %s",
	"notContains":    "{field} value contains %s",
	"startsWith":     "{field} value does not start with %s",
	"endsWith":       "{field} value does not end with %s",
	"email":          "{field} value is an invalid email address",
	"regex":          "{field} value does not pass the regex check",
	"file":           "{field} value must be a file",
	"image":          "{field} value must be an image",
	// date
	"date":    "{field} value should be a date string",
	"gtDate":  "{field} value should be after %s",
	"ltDate":  "{field} value should be before %s",
	"gteDate": "{field} value should be after or equal to %s",
	"lteDate": "{field} value should be before or equal to %s",
	// check char
	"hasWhitespace":  "{field} value should contain whitespace",
	"ascii":          "{field} value should be an ASCII string",
	"alpha":          "{field} value contains only alpha char",
	"alphaNum":       "{field} value contains only alpha char and num",
	"alphaDash":      "{field} value contains only letters, num, dashes (-) and underscores (_)",
	"multiByte":      "{field} value should be a multiByte string",
	"base64":         "{field} value should be a base64 string",
	"dnsName":        "{field} value should be a DNS string",
	"dataURI":        "{field} value should be a DataURL string",
	"empty":          "{field} value should be empty",
	"hexColor":       "{field} value should be a color string in hexadecimal",
	"hexadecimal":    "{field} value should be a hexadecimal string",
	"json":           "{field} value should be a json string",
	"lat":            "{field} value should be a latitude coordinate",
	"lon":            "{field} value should be a longitude coordinate",
	"num":            "{field} value should be a num (>=0) string",
	"isNumeric":      "{field} value should be a num (>=0) string",
	"isStringNumber": "{field} value should be a num (>=0) string",
	"isIntString":    "{field} value should be an integer string",
	"mac":            "{field} value should be a MAC address",
	"cnMobile":       "{field} value should be string of Chinese 11-digit mobile phone numbers",
	"printableASCII": "{field} value should be a printable ASCII string",
	"rgbColor":       "{field} value should be a RGB color string",
	"fullURL":        "{field} value should be a complete URL string",
	"full":           "{field} value should be a URL string",
	"ip":             "{field} value should be an IP (v4 or v6) string",
	"ipv4":           "{field} value should be an IPv4 string",
	"ipv6":           "{field} value should be an IPv6 string",
	"CIDR":           "{field} value should be a CIDR string",
	"CIDRv4":         "{field} value should be a CIDRv4 string",
	"CIDRv6":         "{field} value should be a CIDRv6 string",
	"uuid":           "{field} value should be a UUID string",
	"uuid3":          "{field} value should be a UUID3 string",
	"uuid4":          "{field} value should be a UUID4 string",
	"uuid5":          "{field} value should be a UUID5 string",
	"uuid7":          "{field} value should be a version 7 UUID",
	"filePath":       "{field} value should be an existing file path",
	"pathExists":     "{field} value should be an existing path",
	"unixPath":       "{field} value should be a unix path string",
	"winPath":        "{field} value should be a windows path string",
	"isbn10":         "{field} value should be a isbn10 string",
	"isbn13":         "{field} value should be a isbn13 string",
}

// aliasMessageNames maps the name of a validator to the alias that its message is
// listed under in builtinMessages. The locales use the same names.
var aliasMessageNames = func() map[string]string {
	names := make(map[string]string)
	for alias := range builtinMessages {
		if name, ok := validatorAliases[alias]; ok && builtinMessages[name] == "" {
			names[name] = alias
		}
	}
	return names
}()

// AddGlobalMessages add global builtin messages
func AddGlobalMessages(mp map[string]string) {
	globalConfigMu.Lock()
	defer globalConfigMu.Unlock()
	panicIfGlobalFrozen()

	for name, msg := range mp {
		builtinMessages[name] = msg
	}
}

// AddBuiltinMessages alias of the AddGlobalMessages()
func AddBuiltinMessages(mp map[string]string) { AddGlobalMessages(mp) }

// BuiltinMessages get builtin messages
func BuiltinMessages() map[string]string { return CopyGlobalMessages() }

// CopyGlobalMessages copy get builtin messages
func CopyGlobalMessages() map[string]string {
	globalConfigMu.RLock()
	defer globalConfigMu.RUnlock()
	return copyMessages(builtinMessages)
}

func copyMessages(messages map[string]string) map[string]string {
	cp := make(map[string]string, len(messages))
	for name, msg := range messages {
		cp[name] = msg
	}
	return cp
}

// SetBuiltinMessages override set builtin messages
func SetBuiltinMessages(mp map[string]string) {
	globalConfigMu.Lock()
	defer globalConfigMu.Unlock()
	panicIfGlobalFrozen()
	builtinMessages = copyMessages(mp)
}

/*************************************************************
 * Error messages translator
 *************************************************************/

// StdTranslator for default. TODO
// var StdTranslator = NewTranslator()

// Translator definition
type Translator struct {
	// the field output name, use for Errors key.
	// format: {"field": "output name"}
	fieldMap map[string]string
	// the field translate name in message.
	// format: {"field": "translate name"}
	labelMap map[string]string
	// the error message data map.
	// key allow: TODO
	messages map[string]string
}

// NewTranslator instance
func NewTranslator() *Translator {
	tr := &Translator{}
	tr.Reset()
	return tr
}

// Reset translator to default
func (t *Translator) Reset() {
	// P5a: no longer eagerly copy the ~150 builtinMessages into every instance.
	// t.messages only holds user custom messages now (lazily allocated on first
	// AddMessage/AddMessages); lookups fall back to the global builtinMessages.
	//
	// Step 2: labelMap/fieldMap are likewise lazily allocated on first write (see
	// the ensure*/guards in addLabelName/AddFieldMap). Most validations set no
	// custom label/output-name, so eager make() here wasted 2 allocs per instance.
	// Reads (range/index-get/comma-ok) are nil-safe.
	t.messages = nil
	t.labelMap = nil
	t.fieldMap = nil
}

// lookupMessage finds a message by key: first the instance custom messages
// (if any), then fall back to the global builtinMessages. This preserves the
// original "custom overrides builtin" resolution order while sharing the
// builtin map instead of copying it per instance.
func (t *Translator) lookupMessage(key string) (string, bool) {
	if t.messages != nil {
		if msg, ok := t.messages[key]; ok {
			return msg, true
		}
	}
	globalConfigMu.RLock()
	msg, ok := builtinMessages[key]
	globalConfigMu.RUnlock()
	return msg, ok
}

// FieldMap data get
func (t *Translator) FieldMap() map[string]string {
	return t.fieldMap
}

// AddFieldMap config field output name data.
// If you want to display in the field with the original field is not the same
func (t *Translator) AddFieldMap(fieldMap map[string]string) {
	if len(fieldMap) == 0 {
		return
	}
	if t.fieldMap == nil { // lazy
		t.fieldMap = make(map[string]string, len(fieldMap))
	}
	for name, outName := range fieldMap {
		t.fieldMap[name] = outName
	}
}

// HasField name in the t.fieldMap.
func (t *Translator) HasField(field string) bool {
	_, ok := t.fieldMap[field]
	return ok
}

// FieldName get in the t.fieldMap
func (t *Translator) FieldName(field string) string {
	if trName, ok := t.fieldMap[field]; ok {
		field = trName
	}
	return field
}

// LabelMap data get
func (t *Translator) LabelMap() map[string]string {
	return t.labelMap
}

func (t *Translator) addLabelName(field, labelName string) {
	if labelName != "" {
		if t.labelMap == nil { // lazy
			t.labelMap = make(map[string]string)
		}
		t.labelMap[field] = labelName
	}
}

// AddLabelMap config field translate data map.
// If you want to display in the field with the original field is not the same
func (t *Translator) AddLabelMap(fieldMap map[string]string) {
	for name, labelName := range fieldMap {
		t.addLabelName(name, labelName)
	}
}

// HasLabel name in the t.labelMap
func (t *Translator) HasLabel(field string) bool {
	_, ok := t.labelMap[field]
	return ok
}

// LabelName get label name from the t.labelMap, fallback get output name from t.fieldMap
func (t *Translator) LabelName(field string) string {
	if label, ok := t.labelMap[field]; ok {
		return label
	}
	return t.FieldName(field)
}

// LookupLabel get label name from the t.labelMap,
// fallback get output name from t.fieldMap. if not
// found, return "", false
func (t *Translator) LookupLabel(field string) (string, bool) {
	if label, ok := t.labelMap[field]; ok {
		return label, true
	}

	fName, ok := t.fieldMap[field]
	return fName, ok
}

// AddMessages data to translator
func (t *Translator) AddMessages(data map[string]string) {
	if t.messages == nil {
		t.messages = make(map[string]string, len(data))
	}
	for n, m := range data {
		t.messages[n] = m
	}
}

// AddMessage to translator
func (t *Translator) AddMessage(key, msg string) {
	if t.messages == nil {
		t.messages = make(map[string]string)
	}
	t.messages[key] = msg
}

// HasMessage key in the t.messages, fallback to global builtinMessages.
func (t *Translator) HasMessage(key string) bool {
	_, ok := t.lookupMessage(key)
	return ok
}

// Message get by validator name and field name.
func (t *Translator) Message(validator, field string, args ...any) (msg string) {
	argLen := len(args)
	errMsg := t.findMessage(validator, field, argLen)
	if errMsg == "" {
		// try check "validator" is an alias name
		if rName, has := validatorAliases[validator]; has {
			errMsg = t.findMessage(rName, field, argLen)
		}

		// the message can be listed under another name of the same validator,
		// eg. "gtDate" for "afterDate" and "gt_date"
		if errMsg == "" {
			if name, has := aliasMessageNames[ValidatorName(validator)]; has {
				errMsg = t.findMessage(name, field, argLen)
			}
		}

		// not found, fallback - use default error message
		if errMsg == "" {
			return t.LabelName(field) + defaultErrMsg
		}
	}

	return t.format(errMsg, field, args)
}

// format message for the validator
func (t *Translator) format(errMsg, field string, args []any) string {
	argLen := len(args)

	// fix: #111 argN maybe is a field name.
	// NOTE: args may be a Rule's shared/immutable arguments slice (static
	// template pre-conversion shares it across instances, P3b). Substitute into
	// a COPY, never in place, so error formatting can't corrupt the shared args
	// or race with concurrent validations of the same type.
	for i, arg := range args {
		if name, ok := arg.(string); ok {
			if lName, ok := t.LookupLabel(name); ok {
				cp := make([]any, len(args))
				copy(cp, args)
				cp[i] = lName
				for j := i + 1; j < len(cp); j++ {
					if s, ok := cp[j].(string); ok {
						if ln, ok := t.LookupLabel(s); ok {
							cp[j] = ln
						}
					}
				}
				args = cp
				break
			}
		}
	}

	// not contains vars. eg: {field}
	if !strings.ContainsRune(errMsg, '{') {
		// whether you need call fmt.Sprintf
		if argLen > 0 && strings.ContainsRune(errMsg, '%') {
			errMsg = fmt.Sprintf(errMsg, args...)
		}
		return errMsg
	}

	// get field display label name.
	field = t.LabelName(field)
	if argLen > 0 {
		// whether you need call fmt.Sprintf
		if strings.ContainsRune(errMsg, '%') {
			errMsg = fmt.Sprintf(errMsg, args...)
		}

		msgArgs := []string{
			"{field}", field,
			"{values}", arrutil.ToString(args),
			"{args0}", strutil.SafeString(args[0]),
		}

		// {args1end} -> args[1:]
		if argLen > 1 {
			msgArgs = append(msgArgs, "{args1end}", arrutil.ToString(args[1:]))
		}

		// replace message vars
		errMsg = strings.NewReplacer(msgArgs...).Replace(errMsg)
	} else {
		errMsg = strings.Replace(errMsg, "{field}", field, 1)
	}

	return errMsg
}

// find message template.
func (t *Translator) findMessage(validator, field string, argLen int) string {
	// - format1: "field name" + "." + "validator name".
	// eg: "age.isInt" "name.required"
	fullKey := field + "." + validator

	// validator support variadic params. eg: age.isInt1 age.isInt2
	var lenStr string
	if argLen > 0 {
		lenStr = strconv.Itoa(argLen)

		// eg: "age.isInt1" "age.isInt2"
		newFullKey := fullKey + lenStr
		if msg, ok := t.lookupMessage(newFullKey); ok {
			return msg
		}
	}

	// use fullKey find
	if msg, ok := t.lookupMessage(fullKey); ok {
		return msg
	}

	// field-level fallback message. eg key: "name"
	// set via StringMessage("name", "name is invalid"). by specificity
	// "field" sits between "field.validator" and bare "validator", so an
	// explicit field-level message overrides the generic builtin/validator
	// message for any failing validator of the field.
	// NOTE: only consult the instance custom messages here (not the global
	// builtinMessages) so a field whose name happens to equal a builtin
	// validator key can't accidentally pick up a builtin message.
	if t.messages != nil {
		if msg, ok := t.messages[field]; ok {
			return msg
		}
	}

	// validator with arg count. eg: "isInt1" "isInt2"
	if argLen > 0 {
		newNameKey := validator + lenStr
		if msg, ok := t.lookupMessage(newNameKey); ok {
			return msg
		}
	}

	// only validator name. "required"
	if msg, ok := t.lookupMessage(validator); ok {
		return msg
	}
	return ""
}
