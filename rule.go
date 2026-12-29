package validate

import (
	"strings"
)

// Rules definition
type Rules []*Rule

/*************************************************************
 * validation rule
 *************************************************************/

// Rule definition
type Rule struct {
	// eg "create" "update"
	scene string
	// need validate fields. allow multi.
	fields []string
	// is optional, only validate on value is not empty. sometimes
	optional bool
	// skip validate not exist field/empty value
	skipEmpty bool
	// error message
	message string
	// error messages, if fields contains multi field.
	// eg {
	// 	"field": "error message",
	// 	"field.validator": "error message",
	// }
	messages map[string]string
	// the input validator name
	validator string
	// the real validator name
	realName string
	// real validator name is requiredXXX validators
	nameNotRequired bool
	// arguments for the validator
	arguments []any
	// argsReady marks that arguments have already been converted to the
	// validator-signature types at build time (static template pre-conversion),
	// so valueValidate can skip the runtime convertArgsType for this rule.
	argsReady bool
	// --- some hooks function
	// has beforeFunc. if return false, skip validate current rule
	beforeFunc func(v *Validation) bool // func (val any) bool
	// you can custom filter func
	filterFunc func(val any) (any, error)
	// custom check function's mate info
	checkFuncMeta *funcMeta
	// custom check is empty. TODO
	// emptyChecker func(val any) bool
}

// NewRule create new Rule instance
func NewRule(fields, validator string, args ...any) *Rule {
	return &Rule{
		fields: stringSplit(fields, ","),
		// validator args
		arguments: args,
		validator: validator,
	}
}

// SetScene name for the rule.
func (r *Rule) SetScene(scene string) *Rule {
	r.scene = scene
	return r
}

// SetOptional only validate on value is not empty.
func (r *Rule) SetOptional(optional bool) {
	r.optional = optional
}

// SetSkipEmpty skip validate not exist field/empty value
func (r *Rule) SetSkipEmpty(skipEmpty bool) {
	r.skipEmpty = skipEmpty
}

// SetDefValue for the rule
// func (r *Rule) SetDefValue(defValue any) {
// 	r.defValue = defValue
// }

// SetCheckFunc set custom validate func.
func (r *Rule) SetCheckFunc(checkFunc any) *Rule {
	var name string
	if r.validator != "" {
		name = "rule_" + r.validator
	}

	fv := checkValidatorFunc(name, checkFunc)
	r.checkFuncMeta = newFuncMeta(name, false, fv)
	return r
}

// SetFilterFunc for the rule
func (r *Rule) SetFilterFunc(fn func(val any) (any, error)) *Rule {
	r.filterFunc = fn
	return r
}

// SetBeforeFunc for the rule. will call it before validate.
func (r *Rule) SetBeforeFunc(fn func(v *Validation) bool) {
	r.beforeFunc = fn
}

// SetMessage set error message.
//
// Usage:
//
//	v.AddRule("name", "required").SetMessage("error message")
func (r *Rule) SetMessage(errMsg string) *Rule {
	r.message = errMsg
	return r
}

// SetMessages set error message map.
//
// Usage:
//
//	v.AddRule("name,email", "required").SetMessages(MS{
//		"name": "error message 1",
//		"email": "error message 2",
//	})
func (r *Rule) SetMessages(msgMap MS) *Rule {
	r.messages = msgMap
	return r
}

// Fields field names list
func (r *Rule) Fields() []string {
	return r.fields
}

func (r *Rule) errorMessage(field, validator string, v *Validation) (msg string) {
	if r.messages != nil {
		var ok bool
		// use the full key. "field.validator"
		fKey := field + "." + validator
		if msg, ok = r.messages[fKey]; ok {
			return
		}

		if msg, ok = r.messages[field]; ok {
			return
		}
	}

	if r.message != "" {
		return r.message
	}

	// built in error messages
	return v.trans.Message(validator, field, r.arguments...)
}

/*************************************************************
 * add validate rules
 *************************************************************/

// StringRule add field rules by string
//
// Usage:
//
//	v.StringRule("name", "required|string|minLen:6")
//	// will try convert to int before applying validation.
//	v.StringRule("age", "required|int|min:12", "toInt")
//	v.StringRule("email", "required|min_len:6", "trim|email|lower")
func (v *Validation) StringRule(field, rule string, filterRule ...string) *Validation {
	rule = strings.TrimSpace(rule)
	if rule == "" {
		if len(filterRule) > 0 {
			v.FilterRule(field, filterRule[0])
		}
		return v
	}

	rules := splitRules(strings.TrimLeft(rule, "|:"))
	for _, validator := range rules {
		// only trim the left, a colon at the end can be part of the args. eg "starts_with:urn:"
		validator = strings.TrimLeft(validator, ":")
		if validator == "" { // empty
			continue
		}

		// only the first colon is a separator, the args may contain more. eg "regexp:^\d{2}:\d{2}$"
		var argStr string
		validator, argStr, _ = strings.Cut(validator, ":")
		validator, argStr = strings.TrimSpace(validator), strings.TrimSpace(argStr)

		// has args "min:12"
		if argStr != "" {
			realName := ValidatorName(validator)
			switch realName {
			// add default value for the field
			case RuleDefault:
				v.SetDefValue(field, argStr)
			// eg 'regex:\d{4,6}' dont need split args. args is "\d{4,6}"
			case RuleRegexp:
				v.AddRule(field, validator, argStr)
			// some special validator. need merge args to one.
			// "rule_one_of" (#292) also收集为单个 []string 列表参数, 子项为校验器名。
			case "enum", "notIn", "rule_one_of":
				v.AddRule(field, validator, parseArgString(argStr))
			default:
				args := parseArgString(argStr)
				v.AddRule(field, validator, strings2Args(args)...)
			}
		} else {
			v.AddRule(field, validator)
		}
	}

	if len(filterRule) > 0 {
		v.FilterRule(field, filterRule[0])
	}
	return v
}

// StringRules add multi rules by string map.
//
// Usage:
//
//	v.StringRules(map[string]string{
//		"name": "required|string|min_len:12",
//		"age": "required|int|min:12",
//	})
func (v *Validation) StringRules(mp MS) *Validation {
	mp.OrderedRange(func(name, rule string) {
		v.StringRule(name, rule)
	})

	return v
}

// ConfigRules add multi rules by string map. alias of StringRules()
//
// Usage:
//
//	v.ConfigRules(map[string]string{
//		"name": "required|string|min:12",
//		"age": "required|int|min:12",
//	})
func (v *Validation) ConfigRules(mp MS) *Validation {
	v.StringRules(mp)
	return v
}

// StringMessage set error messages for a field by a tag-style string. It
// mirrors the `message` struct tag format, the same way StringRule mirrors
// the rule tag. Chainable, returns *Validation.
//
// Message string format:
//   - multiple, per-validator: split by "|", each segment is "validator:message".
//     it is registered under the "field.validator" key.
//   - single, field-level: a segment without ":" is registered under the bare
//     "field" key and acts as a fallback message for any failing validator of
//     the field.
//
// Usage:
//
//	// per-validator messages
//	v.StringMessage("name", "required:name is required|minLen:name is too short")
//	// field-level fallback message
//	v.StringMessage("name", "name is invalid")
func (v *Validation) StringMessage(field, message string) *Validation {
	message = strings.TrimSpace(message)
	if field == "" || message == "" {
		return v
	}

	// split by "|" into per-validator (or single field-level) messages.
	for _, seg := range strings.Split(message, "|") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}

		// has validator prefix: "validator:message" -> key "field.validator"
		if strings.ContainsRune(seg, ':') {
			nodes := strings.SplitN(seg, ":", 2)
			validator := strings.TrimSpace(nodes[0])
			msg := strings.TrimSpace(nodes[1])
			if validator == "" || msg == "" {
				continue
			}
			v.trans.AddMessage(field+"."+validator, msg)
		} else {
			// no validator prefix: field-level fallback -> key "field"
			v.trans.AddMessage(field, seg)
		}
	}
	return v
}

// StringMessages set error messages for multi fields by string map. It mirrors
// StringRules: map key is the field, value is the tag-style message spec.
//
// Usage:
//
//	v.StringMessages(validate.MS{
//		"name": "required:name is required|minLen:name is too short",
//		"age":  "age is invalid",
//	})
func (v *Validation) StringMessages(mp MS) *Validation {
	mp.OrderedRange(func(field, message string) {
		v.StringMessage(field, message)
	})
	return v
}

// AddRule for current validation
//
// Usage:
//
//	v.AddRule("name", "required")
//	v.AddRule("name", "min_len", "2")
func (v *Validation) AddRule(fields, validator string, args ...any) *Rule {
	return v.addOneRule(fields, validator, ValidatorName(validator), args)
}

// add one Rule for current validation
func (v *Validation) addOneRule(fields, validator, realName string, args []any) *Rule {
	rule := NewRule(fields, validator, args...)

	// init some settings
	rule.realName = realName
	rule.skipEmpty = v.SkipOnEmpty
	rule.optional = realName == RuleOptional
	// validator name is not "requiredX"
	rule.nameNotRequired = !strings.HasPrefix(realName, RuleRequired)

	// append rule
	v.rules = append(v.rules, rule)
	if rule.optional {
		v.ensureOptionals() // lazy
		for _, field := range rule.fields {
			v.optionals[field] = 0
		}
	}

	return rule
}

// AppendRule instance
func (v *Validation) AppendRule(rule *Rule) *Rule {
	rule.realName = ValidatorName(rule.validator)
	rule.skipEmpty = v.SkipOnEmpty
	// validator name is not "required"
	rule.nameNotRequired = !strings.HasPrefix(rule.realName, "required")

	// append
	v.rules = append(v.rules, rule)
	return rule
}

// AppendRules instances at once
func (v *Validation) AppendRules(rules ...*Rule) *Validation {
	for _, rule := range rules {
		rule.realName = ValidatorName(rule.validator)
		rule.skipEmpty = v.SkipOnEmpty
		// validator name is not "required"
		rule.nameNotRequired = !strings.HasPrefix(rule.realName, "required")
	}

	// appends
	v.rules = append(v.rules, rules...)
	return v
}
