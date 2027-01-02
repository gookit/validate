# CHANGE LOG

## Unreleased

- `StructData.Set` did not handle a filter result of `nil` for a non-nilable field: the conversion failed with a type error and a pointer field could panic. A nil or nil pointer resets the field to its zero value now and clears the cached pointer, so a later `Set` initializes it again (see #441).
- `FilterRule`/`AddFilters` trimmed colons from both ends of each filter rule, so an argument ending with a colon (`trimRight::`, `str2arr::`, `cutPrefix:urn:`) lost the colon and `str2arr` split on nothing. Only leading colons are trimmed now (see #440).
- `StructData.Set` (the manual conversion path) wrote a basic value into a defined type field without converting it, so setting a string or float into `time.Duration` or `type Status int` panicked with `reflect.Set: value of type ... is not assignable to type ...`. The value is converted to the field type now (see #439).
- `IsFullURL` only accepted domain and IPv4 hosts, so a bracketed IPv6 literal URL (`http://[::1]:8080/x`) failed. The IPv6 literal host is validated with `net.ParseIP` and the port rule now (see #438).
- Collecting struct tag rules from a slice, array or map of pointers walked nil elements, which could panic on `Type`. Nil elements are skipped while the other elements are still validated (see #437).
- `enum`/`not_in` dereferenced the field through `reflect.Indirect` for unsigned integers but checked `rv.Kind()` for floats, so a `*float64` field was not compared as a number. The dereferenced value is used for floats too (see #436).
- `IsNumber`/`IsNumeric`/`IsStringNumber` used a regexp for the ASCII digit check; they scan the string with the shared digit check now (see #435).
- `StructData.Set` converted numbers with `reflect.Value.Convert`, so a value outside the field's
  range wrapped around (`300` became `int8(44)`). A number that does not fit the integer or float
  field type is rejected with a `value overflow` error now, including filters writing a value back
  (see #433).
- `Val` passed each `rule_one_of` argument separately, so a rule such as `rule_one_of:ip,cidr`
  panicked with a parameter count mismatch while the same rule worked in `StringRule` and struct
  tags. `Val` parses `rule_one_of` arguments like `enum`/`notIn` now (see #432).
- `StringRule` and `Val` trimmed colons from both ends of a rule and dropped the trailing colon of
  its arguments, so a rule such as `startsWith:urn:` or `regexp:^[a-z]+:` lost part of the argument.
  Only leading colons are trimmed and only the first colon separates the rule name from the arguments
  now (see #431).
- Resetting a pooled `Validation` cleared the custom translator supplied through `WithTrans`, so
  later uses of that caller-owned translator lost its messages and labels. The factory's own
  translator is restored on reset and the caller's translator is left intact (see #430).
- `IntEqual` (`int_eq`) checked fractions through `mathutil.Int64`, which converts a string through
  `float64` and could lose low digits or round a fraction away: `9007199254740993.0` matched
  `...992` and `18.0000000000000001` matched `18`. Strings now require a zero fraction and parse the
  whole part with `strconv.ParseInt`; float32/float64 inputs use `IsEqual`, so NaN, infinity and
  out-of-range floats are rejected exactly (see #429).
- `DNSName`/`IsDNSName` allowed a trailing `_` after the final label as an optional suffix outside the
  label pattern, so a 64-byte final label ending in `_` passed. Only the root dot is optional outside
  the label now, and trailing underscores count toward the 63-byte label limit (see #428).
- `enum` and `notIn` accept choices of defined numeric and string types (`type Level int`, `type
  Score float64`, `type Label string`) and compare them by their underlying type, while a fractional
  float or numeric-string choice (`[]float64{1.5}`, `[]string{"1.5"}`) is rejected instead of being
  truncated or rounded; integral float and `"1.0"` string choices keep working (see #427).
- `Val` and `Var` split their rule string with the same `splitRules` helper as `StringRule`, so `\|`
  is a literal pipe rather than a rule separator in `Val("a", "regex:^(a\|b)$")` and `Var` too
  (see #426).
- `IsEqual`, `eq`/`ne` and `eq_field`/`ne_field` compare an integer with a float by value now: `5.5`
  does not equal `5`, JSON `5` (`float64`) equals `5`, and a large integer that a float cannot hold
  does not equal the rounded float (see #425).
- A message using `{field}` more than once replaces every occurrence when the rule has no arguments,
  like messages with arguments already did: `name is missing, please enter name` (see #424).
- Writing an integer to a string field in `StructData.Set` converts it to its decimal number now
  instead of `reflect.Value.Convert` treating it as a code point (`65` became `"A"`, now `"65"`).
  This also makes `filter:"trim|int"` on a string field write `"65"` (see #423).
- Scene matching walks the dots of a field path directly to look up ancestor paths instead of
  splitting the field and joining the parts again; the matching result does not change
  (see #422).
- `RuneLength` dereferences a string pointer before checking the kind now, so `rune_len:3,3` on a
  `*string` (`a中文`) works like on a plain string; a nil pointer returns false (see #421).
- `isEmail` (`email`) and `IsEmail` check the length limits of RFC 5321 now: an address longer than
  254 characters, a local part longer than 64 or a domain label longer than 63 is rejected. Only the
  form of the address was matched before, so any length passed.
- The `message` tag now trims the segments and skips empty ones, and a segment without a validator
  name is used as the fallback message of the field: `message:"required:name is required | minLen : name is too short"`
  applies the second message, and a trailing `|` no longer panics with index out of range
  (see #419).
- `int_eq`, `number` and `numeric` accept a value of a defined type now (`type Age int` with
  `int_eq:18`): `IntEqual` converts with `Underlying`, and `IsNumber`/`IsNumeric` retry on the
  underlying value only when `strutil.ToString` fails, so a type with its own `String()` is still
  checked by its text. Data of a defined type that these rules used to reject can now pass, for
  example `Code("")` (`type Code string`) passes `int_eq:0` (see #418).
- `IsInt` (`int`) for an unsigned value above `MaxInt64` could be converted to a negative number by
  `StrictInt`, so `IsInt(uint64(math.MaxUint64), -1, 0)` returned true and `int:0` failed. A negative
  converted value whose input is unsigned satisfies only a single minimum bound and fails a
  min-max range now (see #417).
- New built-in message locales `tr-TR` (`locales/trtr`) and `az-AZ` (`locales/azaz`) cover every
  key of the built-in messages, with the same format verbs and placeholders; see the locale
  packages for `Register` and `RegisterGlobal` (see #416).
- `IsEmail` accepted a quoted local part with an unescaped quote inside (`"john"doe"@example.com`,
  `"john"@doe"@example.com`, `"john\"@example.com`): the quoted-string alternative was `".+"`,
  whose greedy match ran past the closing quote. The quoted string is spelled out as
  `"(?:[^"\\\r\n]|\\.)+"` now, so a quote or backslash escape inside is respected
  (see #414).
- `IsEmail` and `IsFullURL` accept an internationalized top-level domain in its ASCII (`xn--`)
  form now: `user@xn--e1afmkfd.xn--p1ai`, `https://example.xn--fiqs8s/`. Only a label starting with
  `xn--` is accepted in addition, so `example.123` and `example.p1ai` are still rejected; the
  exported `Email` and `FullURL` constants change (see #413).
- An integer value compared with an integral float bound beyond the `int64` range (`Lt(5, 1e19)`,
  `Max(5, 1e19)`, `Gt(5, -1e19)`) converted the bound to `int64`, which wrapped or saturated, so
  the result was wrong or platform-dependent. Such a float32/float64 bound (including an infinity,
  but not NaN) is compared exactly through `compareLarge` now, like a `uint64` above `MaxInt64`
  (see #412).
- Wildcard slices with a `nil` element (`{"emails": ["a@example.com", null]}`) or typed nil
  pointers (`(*string)(nil)`, `*any` to nil, `**string`) panicked in the argument conversion of
  validators that take a concrete type (`email`, `startsWith`, `url`, custom `func(int) bool`).
  `nil` is rejected in the conversion now instead of being dereferenced, and a nil element no
  longer coerces to `""`/`0`; `Val(addr, "email")` with a nil `*string` returns an error
  (see #411).
- The date rules `gt_date`, `gte_date`, `lt_date` and `lte_date` always failed on a `time.Time`
  value: it was converted with `time.Time.String()` (`2026-01-01 00:00:00 +0000 UTC`), which
  `strutil.ToTime()` cannot parse. For these four rules a `time.Time` or `*time.Time` is written in
  RFC 3339 form (with fraction and offset) now, including slice elements; strings and other rules
  are unchanged (see #410).
- `int_eq` (`intEq`, `intEqual`) accepted a value with a fraction because it was converted with
  `mathutil.Int64` first: JSON `18.9` and `"17.5"` passed `int_eq:18`. A float or numeric string
  with a fraction is rejected now; `18`, JSON `18`, `"18"` and `"18.0"` still pass. This rejects
  values with a fraction that passed before, including a computed float such as `1.1 * 100` for
  `int_eq:110` (see #407).
- `isString` with length arguments counted bytes, so `IsString("中文字", 1, 3)` was false while
  `MaxLength("中文字", 3)` was true. The length is counted in runes now, like `minLen`, `maxLen` and
  `length` (see #406).
- The type rules `int`, `uint`, `float`, `string` and `bool` only matched the predeclared types, so
  every value of a defined type (`type Status int` with `int:1,3`) failed. They convert the value to
  its underlying type first now (a type with its own `Int64()`/`Float64()`, such as `json.Number`,
  is left as is); data of a defined type that these rules used to reject can now pass (see #405).
- `isDNSName` (`dns_name`, `dnsName`) and `IsDNSName` reject a label that ends with a hyphen now
  (`shop-.example.com`, `example.com-`), as RFC 1035 requires: only a leading hyphen was rejected.
- `isLatitude` (`lat`, `latitude`), `isLongitude` (`lon`, `longitude`), `IsLatitude` and `IsLongitude`
  accept a value with no integer part now, such as `.5` or `-.5`, as `isFloat` does. A lone `.` is still
  rejected, and so are values over the limits.
- `IsFullURL` checks the host against the DNS name limits now: a host was not limited at all, so
  `https://<64-char-label>.org` passed while `IsDNSName` rejected it. The port is stripped first so
  the path and query do not count toward the limits; an IPv4 host is still accepted by the DNS name
  pattern (see #404).
- `IsEmail` requires each domain label to start and end with a letter or digit now: a hyphen at
  either end of a label (`a@-host.org`, `a@sub.host-.org`) passed the domain pattern. Internal
  hyphens, single-character labels and address literals work as before (see #403).
- The `len`/`length`, `eq`, `ne`, `int_eq`, `string_contains`, `int_str`, `numeric`, `str_num` and
  `path_exists` validators had no message of their own, so a failure reported only the generic
  "field did not pass validation". Messages were added in English, zh-CN, zh-TW and Russian;
  custom messages still win. `eq` with a nil argument now reports `value must be equal to <nil>`
  instead of the generic message (see #402).
- `IsDataURI` (`data_uri`, `dataURI`) stops parsing the metadata at the first comma now: a second
  `;base64,` marker inside the payload or metadata (`data:text/plain;base64,?;base64,YQ==`,
  `data:text/plain,not-base64;base64,YQ==`) passed because only the final suffix was checked. The
  regexp excludes commas from the metadata and requires the marker at the payload boundary; the
  payload itself cannot contain a comma (see #401).
- `HasURLSchema` and `IsFullURL` match the supported schemes case-insensitively now
  (`HTTPS://example.org`, `HtTp://example.org`), while an unknown scheme (`OTHER://`) is still
  rejected. The case-insensitive group is limited to the scheme names, so the host and port rules
  are unchanged (see #400).
- `IsEmail` checks a bracketed IPv4 address literal with the IPv4 validator now: the email pattern
  accepted any 1-3 digits per octet, so `user@[192.0.2.256]` passed (see #399).
- The compare rules (`min`, `max`, `gt`, `gte`, `lt`, `lte`, `between` and the `gtField` family)
  compare values of a defined type as their underlying type now: a field of `type Age int` failed
  every compare rule before (`Age(18)` with `min:1` was false). A type with its own
  `Int64()`/`Float64()` method, such as `json.Number`, is still compared through that method.
  Data of a defined type that these rules used to reject can now pass (see #398).
- `isDNSName` (`dns_name`, `dnsName`) and `IsDNSName` reject a name longer than 253 characters now
  (RFC 1035): each label was limited to 63 characters, but the whole name was not limited. A trailing
  dot is not counted, so a fully qualified name may be 254 characters long.
- The message of a validator is found under all of its names now: `gt_date` / `afterDate`,
  `between`, `isEmail`, `cidr`, `data_uri`, `filepath` and other aliases fell back to the generic
  "did not pass validation" message although a specific one exists under another name of the same
  validator (eg. `gtDate`). Before falling back, the translator also looks up the name the message
  is listed under; custom messages and direct matches are still checked first (see #396).
- `required_if` and `required_unless` now match bool and float fields: `required_unless:Pickup,true`
  kept the field required when `Pickup` was true, and `required_if:mode,1.5,2.5` did not require
  the field when `mode` was 1.5 with more than one value. Bool and float values are compared with
  each argument the way `eq` does; strings and integers still use `Enum` (see #395).
- A `uint64` above `MaxInt64` failed every compare rule (`min`, `gt`, `gte`, `between`, `lt`,
  `lte` and the `gtField` family) and a bound above `MaxInt64` rejected small values too, because
  the values were compared as `int64`. Integer fields and bounds above `MaxInt64` are compared
  exactly through `big.Float` now, without going through `int64` (see #394).
- `HasURLSchema` was not anchored, so any string that contains a URL schema passed:
  `/login?next=http://a.com` and `xhttp://a.com` returned true. The compiled pattern matches at
  the start of the string now; the exported `URLSchema` constant is unchanged (see #393).
- `StringRule`, struct tags and `Val()` split a rule at every colon and used only the second part,
  so arguments containing a colon were cut without error: `regexp:^\d{2}:\d{2}$` checked only
  `^\d{2}`, `startsWith:http://a.com` only `http`, `gtDate:2020-01-01 10:20:20` only
  `2020-01-01 10`, and `default:12:30` became `12`. Only the first colon separates the name from
  the arguments now, with spaces around both parts trimmed. Arguments that were cut before apply
  in full, so some rules reject values that passed by accident (see #392).
- `Enum`/`NotIn` rejected a defined string value when the choices were a named slice or an array
  (`type Language string; choices := []Language{"go", "php"}`): only exact `[]string` choices
  were compared. String elements in other typed slices and arrays are compared now, without
  converting numbers to text (see #391).
- `RuneLength` (and `StringLength`, the `rune_len` rule) rejected a defined string type
  (`type Label string`): only a plain `string` passed the type assertion. The underlying string
  is read for kinds of string now; numbers and nil stay invalid (see #390).
- `isDataURI` (`data_uri`, `dataURI`) and `IsDataURI` check the data after `;base64,` as base64 now,
  the same way `isBase64` does: only the shape of the URI was matched, so `data:image/png;base64,!!!`
  passed. A payload with characters outside the base64 alphabet, whitespace or missing `=` padding is
  rejected. A data URI without `;base64,` is still rejected, as before.
- Rules that call their validator function by reflection no longer panic for a field of a defined
  type (`type Slug string`): the value had the argument's kind but was not assignable to it, so
  `reflect.Call` panicked for `startsWith`, `endsWith`, `stringContains`, the date rules,
  `intString`, the path rules, `rule_one_of` and custom validators. The value is converted to the
  argument type first now, and a pointer to a defined string type is accepted by string rules like
  `email` and `regex` instead of failing with `cannot convert ptr to arg#1(string)` (see #389).
- `HasLowerCase` and `HasUpperCase` recognize letters beyond ASCII now: they matched `[[:lower:]]` /
  `[[:upper:]]`, which Go's regexp reads as ASCII only, so `HasLowerCase("é")` and
  `HasUpperCase("ÉCOLE")` were false, as was any Greek or Cyrillic text. They use
  `unicode.IsLower` / `unicode.IsUpper` now, like `HasWhitespace` uses `unicode.IsSpace` since #374.
  A letter with no case, such as Chinese text, is neither.
- `contains` / `not_contains` compare the rule argument as the list element (or map key) type now,
  like `eq`/`ne` do: the argument was always a string, so `contains:2` never matched `[]int{1, 2}`
  or a JSON array `[]any{float64(1)}`, and `not_contains:2` always passed. The exported `Contains`
  and `NotContains` functions are unchanged (see #386).
- `isFullURL` / `IsFullURL` reject an out-of-range IPv4 octet and a port above 65535 now: the
  exported `FullURL` pattern matched any 1-3 digits per octet and 1-5 digits for the port, so
  `http://999.999.999.999/`, `http://256.1.1.1/` and `http://a.com:65536/` passed. Octets use the
  standard 0-255 alternation now (no leading zeros), and `IsFullURL` parses the port from the
  authority and rejects values above 65535; `:08080` stays valid (see #384).
- `enum` / `not_in` (and `Enum`/`NotIn`) keep unsigned values above `MaxInt64` unsigned now: they
  were converted to `int64`, so `Enum(^uint64(0), []int64{-1})` returned true (the field wrapped to
  -1) and `^uint64(0)` did not match itself in a `uint64` list. Decimal string choices are parsed
  exactly before falling back to float, and a malformed choice makes the whole list not match, as
  before (see #385).
- `isISBN13` / `IsISBN13` require an ISBN prefix now: `978` followed by a digit, or `979` followed by
  `1`-`9`. Any 13 digits with a matching check digit passed before, including a GTIN-13
  (`4006381333931`) and an ISMN in the `979-0` range reserved for ISMNs (`9790000000001`). Valid
  ISBN-13s beginning with 978 and 979 still pass (see #381).
- `gtField`, `gteField`, `ltField` and `lteField` read a pointer dependency field through now:
  `gt`/`lt` only dereferenced the value under validation, so a `*int` field on the other side never
  compared as a number and `b: 2` with `gt_field:a` failed when `a` was a `*int` at 1. A nil pointer
  dependency fails the rule, like a missing field; `gt_field` used to pass against one. `eqField` and
  `neField` already read both sides through.
- New `uuid7` / `isUUID7` rule (and `IsUUID7`): checks a version 7 UUID as defined by RFC 9562 — the
  version nibble is 7, the variant nibble is `8`-`b`, hex digits are accepted in upper or lower case,
  and it works as a struct tag or a `StringRule`. Messages are in English, Simplified and Traditional
  Chinese and Russian (see #379).
- `required_with`, `required_with_all`, `required_without` and `required_without_all` read a pointer
  value through now, like `required_if` and `required_unless`: a `*string` pointing at `""` (or a
  `*int` at `0`, a `*bool` at `false`) counted as present while the rule was in effect, so
  `Map{"name": &"", "other": "x"}` with `required_with:other` passed. The plain `required` rule keeps
  its non-nil-pointer-is-present behaviour, which is what #143 (`*int` 0) and #217 (`*bool` false)
  expect (see #382).
- `required_unless` treats a pointer to an empty value as empty now, like `required_if` does since
  v2.0.4: a `*string` pointing at `""` (or a nil pointer) satisfied `required_unless:mode,guest` even
  when the dependency was not matched (see #378).
- `gt`, `gte`/`min`, `lt`, `lte`/`max` and `between` compare an integer field against an argument
  with a fraction as a number now: the argument went through `mathutil.ToInt64`, which rounds a
  numeric string (`"1.5"` -> 2) and truncates a float (`1.5` -> 1), so `max:2.5` accepted 3,
  `min:1.4` accepted 1 and `lt:1.4` rejected 1 on an `int`/`uint` field (or a pointer to one), and
  `Min(3, 3.2)` returned true. When the argument has a fraction both sides are compared as
  `float64`, which is exact below 2^52; an integral argument, a named int type and a `uint64`
  above `MaxInt64` are compared as before (see #376).
- The `gtField`, `gteField`, `ltField` and `lteField` rules compare through the same path as `gt`,
  `gte`, `lt` and `lte` now, so the same fractional argument handling applies to them: `qty` at 1
  with `ltField:price` failed when `price` was `1.5`, because the two sides were compared as
  integers with the fraction cut off (1 < 1.5 read as 1 < 1). Integral fields and string fields
  compare as before, and `internal/reflectx.ValueCompare` — the second, any-based copy of the
  compare rules — is gone.
- `eq` and `ne` compare the rule argument as the type of the field now: the argument was compared as a
  string, so a number or bool field never matched — `Map{"age": 18}` with `eq:18` failed and `ne:18`
  passed. The argument is parsed with the field's kind (a `float32` field at 32-bit precision), while a
  string field and an argument that does not parse keep the previous comparison. **This changes
  validation results**: `ne` on a number or bool field used to pass for every value and can fail now
  (see #375).
- A slice or array index in a field path must be an integer now: a path segment that is not a number
  (`Nodes..Location`) fell back to index 0 because `strconv.Atoi` failed and its error was ignored, so
  `required_with:Nodes..Location` made `Nodes.1.Name` required even though the reference points at no
  field. Such a segment is a missing path now, while an explicit index (`Nodes.0.Location`) still
  resolves (see #368).
- A signed leading-dot float string (`-.5`, `+.5`, `-.5e2`) is a float now: the sign was only part of
  the first mantissa branch of the `Float` pattern, so the `float` and `isFloat` rules rejected a form
  that `strconv.ParseFloat` accepts. A sign without digits (`-.`, `+.`) and a dangling exponent
  (`.5e`) are still rejected (see #369).
- `IsJSON` accepts an object or array with whitespace around it or inside it (`{ }`, an indented
  response body, `[1, 2]`) now: the compact-body heuristic required `s[1] == '"'` and a trailing
  `}`/`]`, so a pretty-printed body failed a `json` rule. A scalar (`1`, `true`, `"x"`) is still not
  a JSON container (see #370).
- `HasWhitespace` and the `hasWhitespace`/`has_whitespace`/`has_wp` rules recognize any Unicode
  whitespace: a tab, a newline and a non-breaking space were rejected, because the check looked for
  an ASCII space only. The rule messages say "whitespace" now instead of "spaces"
  (see #374).
- A pointer to a slice or array is checked per element by the `in`/`not_in` (enum) rules now:
  the pointer was not dereferenced, so `*[]string` fell back to the single-value comparison and
  the whole collection was compared as one value, which never matched. A nil pointer still
  matches neither rule (see #372).
- The error text of a failed validation is stable now: `Errors.String()` and `MS.String()` ranged the
  maps to build the message, so the same set of errors printed in a different order on almost every
  call. Fields and messages are printed in sorted order; the single-error short form
  (`required: name is required`) is unchanged (see #371).

## v2.0.5

- goutil is v0.10.0 now, where `mathutil.ToInt64` reports an error for a `uint`/`uint64` above
  `MaxInt64` instead of wrapping around to a negative number. The box-free compare fast path
  follows it, so a `uint64` field above `MaxInt64` is not compared as `-1` anymore: it matches
  the `mathutil.Compare` result (`false`) again.
- `uuid`, `uuid3`, `uuid4` and `uuid5` accept upper and mixed case hex digits now, for example
  `FD2FFF4C-CC39-11E8-A8D5-F2801F1B9FD1`. RFC 4122 section 3 makes UUIDs case insensitive on input.
- `isIPv4` and `isCIDRv4` reject IPv4-mapped IPv6 text such as `::ffff:1.2.3.4` now, and `isIPv6`
  and `isCIDRv6` accept it. Before, `net.ParseIP(...).To4()` made it pass as IPv4 and fail as IPv6.
- `isbn10` and `isbn13` check the check digit now. Before, any 10 or 13 digits passed, so
  `0596528311` and `9780596528318` (one digit off from real ISBNs) were accepted.
- The file rules on a multi-file field (`photos.*`) fail now when the request carries no file for
  it: `image` and `mimeTypes` looped over zero files and returned true ("every file is an image"
  is vacuously true), so a form without the upload passed with `SkipOnEmpty = false` (see #365).
  The single-file case and the default `SkipOnEmpty = true` (an absent field is skipped) are
  unchanged.
- A message set for one field and validator (`age.isInt`, or a `message:"..."` struct tag) is used
  now even when the validator takes arguments: the built-in per-argument-count default (`isInt2`)
  was looked up before it, so a rule such as `int:1,100` always reported the library text and
  silently ignored the field message (see #366). `age.isInt2` still wins over `age.isInt`, and a
  field without a custom message still falls back to the built-in text.

## v2.0.4

- The case-insensitive field lookup (added in v2.0.3 for acronym-style names such as `MD5`)
  skips unexported fields now. A rule on a promoted field, for example `WebURL` from an
  embedded `Settings` struct, no longer resolves to an unexported `webURL` of the outer
  struct, which always reads as missing and made `required` fail (see #360).

## v2.0.3

- Resolve string and integer map keys using their declared type during nested
  struct validation and filter/default write-back, including defined key types.
  Invalid or overflowing integer path segments are treated as missing entries.
- Treat out-of-range slice and array indexes in struct field paths as missing instead of panicking.
- `in`/`not_in` now support a slice or array value: `in:go,php` passes when every element is in the
  enumeration, `not_in:go,php` passes when no element is (a non-empty slice used to fail `in` and pass
  `not_in` regardless of its elements, see #266). A nil element is ignored.
- The `min`/`max` (and `gt`/`gte`/`lt`/`lte`/`between`) comments and the README now say that a string
  value is compared lexicographically, not by its length — `min:3` passes for "ab"; use
  `min_len`/`max_len` for a length check. A test pins that behaviour.
- A struct field can be referenced in lower case now, including an acronym-style name: with the
  field `MD5`, `required_without_all:md5,url` and `Get("md5")` resolve it (before, only the exact
  `MD5` worked, and a cross-field rule treated the name as an empty value, see #347).
- The `in`/`not_in` rules report an unsupported map value with a clear message instead of
  "value must be in the enum [...]". A map element of a slice value is reported the same way.
- `in`/`not_in` now check a JSON array: JSON decodes an array into `[]any`, whose elements
  used to stay wrapped in their interface and failed the rule (`{"tags":["go","php"]}` did
  not pass `in:go,php`). Elements are unwrapped and a `nil` element is ignored (#353).
- `in`/`not_in` now compare a JSON number: it decodes into a `float64`, so `1` matches
  `in:1,2` (it used to fail); a fractional number such as `1.5` still fails.
- The `notIn` rule no longer formats its enum list with `%d`, which rendered as
  "must not be in the given enum list [%!d(string=go) %!d(string=php)]"; it now prints
  "[go php]" (also fixed in the zh-CN, zh-TW and ru-RU messages).
- `required_unless` now requires the value when the other field is missing: an absent field
  cannot equal any of the listed values, so the exemption no longer applies (#354). Before,
  a missing (or unset) dependency field silently exempted the field under validation. A
  non-empty value and the existent numeric-zero behaviour are unchanged.
- `required_if` with a single literal now compares a defined scalar type: with
  `type Status string`, `required_if:Mode,member` requires the field for `Status("member")`
  too, which used to be a mismatch and left an empty field valid (#355).
- The `file`/`isFile`, `image`/`isImage` and `mime`/`inMimeTypes` rules work on a struct or
  map source now: a `*multipart.FileHeader` (or a slice of them) is wrapped into a
  temporary FormData and goes through the same checks. Before, any source that was not a
  `*FormData` failed the rule outright, so the same upload passed through
  `validate.Request(r)` and failed through `validate.New(&form{File: fh})`.

## v2.0.0

v2.0 keeps breaking changes **intentionally minimal** (5 items). Core API,
validator names, tag semantics and the `DataFace` interface are unchanged — most
projects upgrade by bumping the import path to `/v2`. See
[docs/UPGRADE-v2.md](docs/UPGRADE-v2.md) for the full migration guide.

### Breaking Changes

- **Module path** `github.com/gookit/validate` → `github.com/gookit/validate/v2`
  (per Go Modules semantic import versioning). Update both `go get` and all
  `import` lines.
- **Minimum Go version** 1.19 → **1.21** (`go.mod`).
- **`Between` signature** `Between(val any, min, max int64)` →
  `Between(val, min, max any)`, now consistent with `Gt`/`Lt` via `valueCompare`
  (supports int / uint / float / string). Semantic change for fractional bounds:
  `Between(2.9, 1, 2)` was `true` (int64 truncation) and is now `false` (no more
  truncation). Tag/`StringRule` usage like `between:1,2` is unaffected.
- **Removed deprecated `ValueLen(v)`** — use goutil's `reflects.Len(v)` instead.
- **Sub-struct cascade now requires the parent field to carry a `validate` tag.**
  Previously a sub-struct field (struct / `*struct` / slice-of-struct /
  map-of-struct) was **always** descended into to collect its inner rules. Now
  (`CheckSubOnParentMarked` defaults to **true**) cascade only happens when the
  parent field has a `validate` tag — the value may be **empty** (`validate:""`
  is enough to mark it); a **named** field with **no** `validate` tag is no
  longer descended into (Java `@Valid`-style opt-in). **Anonymous embedded
  structs** (e.g. `type Bar struct { Foo }`) are **exempt** — they are part of
  the parent and always cascade regardless of tag; only **named** sub-struct
  fields require the tag. To restore the v1 "always cascade" behavior globally:
  `validate.Config(func(o *validate.GlobalOption){ o.CheckSubOnParentMarked = false })`.
  See [docs/UPGRADE-v2.md](docs/UPGRADE-v2.md) for migration details.

> Note: the `DataFace` interface is **unchanged** (a redesign was planned during
> v2.0 but rejected after profiling); custom `DataFace` implementers are unaffected.

### New Features

- **`AddCustomType(fn CustomTypeFunc, types ...any)`** — register an underlying
  value extractor for custom/wrapped types (e.g. `sql.NullString`, money types).
  The extracted value flows through the existing validation paths (`required` /
  numeric compare / length / string rules). `CustomTypeFunc func(field
  reflect.Value) any`; returning `nil` is treated as empty. Mirrors
  go-playground/validator's `RegisterCustomTypeFunc`. `ResetCustomTypes()` clears
  the registry. Zero overhead on the hot path when nothing is registered (atomic
  gate short-circuit).
- **`NewFactory()` + `Factory.Struct` / `Factory.Map` + `(*Validation).Release()`**
  — opt-in pooled factory that reuses `*Validation` instances across many
  same-type validations, amortizing construction cost (allocs roughly halved in
  reuse scenarios). Non-default: `Struct` / `Map` / `New` behavior and lifecycle
  are unchanged.

### Performance

Measured on Go 1.25 (count=6) against the v1.6.0 final:

| Benchmark | v1.6.0 | v2.0 default |
|---|---|---|
| StructFlat | 2295 ns / 34 allocs | 1870 ns / 23 allocs (-18% / -32%) |
| StructNested | 2137 ns / 34 allocs | 1722 ns / 24 allocs (-19% / -29%) |
| MapValidate | 3314 ns / 72 allocs | 3350 ns / 72 allocs (flat) |
| ValValue | 725 ns / 11 allocs | 737 ns / 11 allocs (flat) |
| SliceOfStruct | — | 10900 ns / 208 allocs (dynamic, flat) |
| **FactoryStructReuse** (new) | — | 1633 ns / **11 allocs** (-52% allocs vs non-factory) |

Coverage 95.7% (v1.6.0 was 95.6%).

### Internal

- Pre-convert rule args at build time (drop the runtime `convertArgsType`).
- Share immutable static template rules instead of cloning per instance.
- Fix string validators panicking on non-string fields.
- Split `validators.go` by category (compare / string / type files).
- Sink pure-reflect helpers and `fieldValue` into `internal/` (`reflectx`,
  `fieldval`).

## v1.6.0

Internal performance refactor. **No public API changes** — drop-in upgrade.

### Performance

- Cache per-type reflection metadata (field index, tags, kinds, interface
  checks) in a concurrency-safe type cache; access struct fields via
  `FieldByIndex` instead of `FieldByName`.
- Cache the parsed rule template for "static" struct types (no
  ptr-to-struct / slice-of-struct / map-of-struct) and clone it per
  validation, skipping the per-instance tag walk and rule parsing. Dynamic
  types keep the original per-value path.
- Share built-in error messages instead of copying ~150 entries into every
  `Translator`; resolve with a custom→builtin fallback.
- Build the built-in context validators (`required*`, `*Field`, file checks)
  lazily on first use instead of eagerly per instance.

Measured (Go 1.25, count=6): static struct validation **~-78% time / -74%
allocations** (10403→2295 ns/op, 132→34 allocs/op); map validation -65% /
-42%; slice-of-struct -37% / -20%. Behavior is byte-identical, guarded by a
rule-collection golden test.

### Fixes

- Fix a stack overflow when building metadata for self-referential or
  mutually-recursive struct types.
- Fix a data race in `Val`/`Var`: concurrent calls shared one validation
  instance and raced on its error/validator maps; each call now uses a
  pooled instance.

## V2 - TODO

- [ ] inner validators always use reflect.Value as param. 

**old:**

```go
// Gt check value greater dst value. only check for: int(X), uint(X), float(X)
func Gt(val any, dstVal int64) bool {
```

**v2 new:**

```go
// Gt check value greater dst value. only check for: int(X), uint(X), float(X)
func Gt(val, dstVal any) bool {
	return gt(reflect.ValueOf(val), reflect.ValueOf(dstVal))
}

// internal implements
func gt(val reflect.Value, dstVal reflect.Value) bool
```

- can register custom type
- use sync.Pool for optimize create Validation.

```go
// Validation definition
type Validation struct {
	// for optimize create instance. refer go-playground/validator
	v *Validation
	pool *sync.Pool
    
    // ...
}

	v.pool = &sync.Pool{
		New: func() any {
			return &Validation{
				v: v,
			}
		},
	}
```

- all data operate move to DataSource

```go
type DataFace interface {
	BindStruct() error
	SafeVal(field string) any

...
}

```