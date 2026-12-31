package validate

import (
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gookit/goutil/strutil"
	"github.com/gookit/validate/v2/internal/reflectx"
	ivalidators "github.com/gookit/validate/v2/internal/validators"
)

// ActiveURLTimeout is the per-request timeout used by IsActiveURL when probing
// a URL for reachability. Adjust it to tune how long to wait for the remote
// server before treating the URL as inactive.
var ActiveURLTimeout = 5 * time.Second

/*************************************************************
 * region global: string validators
 *************************************************************/

// HasWhitespace reports whether s contains any Unicode whitespace.
func HasWhitespace(s string) bool {
	return strings.ContainsFunc(s, unicode.IsSpace)
}

// IsIntString check. eg "10"
func IsIntString(s string) bool { return s != "" && rxInt.MatchString(s) }

// IsASCII string.
func IsASCII(s string) bool { return s != "" && rxASCII.MatchString(s) }

// IsPrintableASCII string.
func IsPrintableASCII(s string) bool {
	return s != "" && rxPrintableASCII.MatchString(s)
}

// IsBase64 string.
func IsBase64(s string) bool { return s != "" && rxBase64.MatchString(s) }

// IsLatitude string.
func IsLatitude(s string) bool { return s != "" && rxLatitude.MatchString(s) }

// IsLongitude string.
func IsLongitude(s string) bool { return s != "" && rxLongitude.MatchString(s) }

// IsDNSName string.
//
// The name may be at most 253 characters long, or 254 with a trailing dot (RFC 1035).
func IsDNSName(s string) bool {
	if s == "" || len(s) > 254 || len(s) == 254 && s[253] != '.' {
		return false
	}
	return rxDNSName.MatchString(s)
}

// HasURLSchema string.
func HasURLSchema(s string) bool { return s != "" && rxURLSchema.MatchString(s) }

// IsFullURL string. The host may be a domain name, an IPv4 address, or a
// bracketed IPv6 literal such as "http://[::1]:8080/x".
func IsFullURL(s string) bool {
	if s == "" {
		return false
	}
	if !rxFullURL.MatchString(s) {
		return isFullURLIPv6(s)
	}

	// The pattern bounds the port to five digits but not its value, so
	// ":99999" and ":65536" would pass; reject ports above 65535.
	authority := s[strings.Index(s, "://")+3:]
	if i := strings.IndexAny(authority, "/?#"); i >= 0 {
		authority = authority[:i]
	}
	if i := strings.LastIndex(authority, ":"); i >= 0 {
		port, err := strconv.Atoi(authority[i+1:])
		if err != nil || port > 65535 {
			return false
		}
		authority = authority[:i]
	}

	return IsDNSName(authority)
}

// isFullURLIPv6 handles the bracketed IPv6 literal host that rxFullURL does
// not cover. The address itself is checked with net.ParseIP rather than a
// pattern, so forms like "[12345::]" or "[::ffff:999.1.1.1]" are rejected;
// zone identifiers ("[fe80::1%25eth0]") are not accepted either.
func isFullURLIPv6(s string) bool {
	i := strings.Index(s, "://")
	if i < 0 {
		return false
	}
	switch strings.ToLower(s[:i]) {
	case "ftp", "tcp", "udp", "ws", "wss", "http", "https":
	default:
		return false
	}

	authority := s[i+3:]
	if j := strings.IndexAny(authority, "/?#"); j >= 0 {
		if strings.ContainsAny(authority[j:], " \t\r\n\f\v") {
			return false
		}
		authority = authority[:j]
	}
	if !strings.HasPrefix(authority, "[") {
		return false
	}
	end := strings.IndexByte(authority, ']')
	if end < 0 {
		return false
	}
	if rest := authority[end+1:]; rest != "" {
		if len(rest) < 2 || len(rest) > 6 || rest[0] != ':' {
			return false
		}
		for _, c := range rest[1:] {
			if c < '0' || c > '9' {
				return false
			}
		}
		port, err := strconv.Atoi(rest[1:])
		if err != nil || port > 65535 {
			return false
		}
	}
	ip := authority[1:end]
	return strings.Contains(ip, ":") && net.ParseIP(ip) != nil
}

// IsURL string. This is a loose URI-reference check (relative refs, paths and
// bare hosts are accepted); for a strict absolute URL use IsFullURL.
func IsURL(s string) bool {
	if s == "" {
		return false
	}

	// a URL/URI reference cannot contain raw whitespace; url.Parse is otherwise
	// lenient enough to accept things like "not a url" (#138).
	if strings.ContainsAny(s, " \t\r\n\f\v") {
		return false
	}

	_, err := url.Parse(s)
	return err == nil
}

// IsActiveURL reports whether s is a reachable/active URL.
//
// It first does a cheap structural check via IsFullURL (must have scheme+host);
// an invalid full URL returns false WITHOUT any network access. Otherwise it
// issues a real HTTP request: a HEAD first, falling back to GET when the server
// answers 405 (Method Not Allowed). A final status code < 400 (2xx/3xx, after
// following the default redirects) is considered active and returns true; any
// transport error or status code >= 400 returns false.
//
// NOTE: this performs a real, network-dependent HTTP request, so it may be slow.
// Tune the timeout via the package-level ActiveURLTimeout. When validating
// untrusted input, be aware of the SSRF risk (an attacker-controlled URL causes
// your server to make outbound requests) and gate it accordingly.
func IsActiveURL(s string) bool {
	if s == "" {
		return false
	}

	// cheap short-circuit: not a structurally valid full URL -> never dial out.
	if !IsFullURL(s) {
		return false
	}

	client := &http.Client{Timeout: ActiveURLTimeout}

	resp, err := client.Head(s)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()

	// some servers reject HEAD with 405; retry once with GET before judging.
	if resp.StatusCode == http.StatusMethodNotAllowed {
		resp, err = client.Get(s)
		if err != nil {
			return false
		}
		_ = resp.Body.Close()
	}

	// 2xx/3xx (after redirects) => active and reachable.
	return resp.StatusCode < 400
}

// IsDataURI string.
//
// data:[<mime type>] ( [;charset=<charset>] ) [;base64],码内容
// eg. "data:image/gif;base64,R0lGODlhAQABAAAAACw="
//
// The data after ";base64," must be valid base64, as checked by IsBase64.
func IsDataURI(s string) bool {
	if s == "" || !rxDataURI.MatchString(s) {
		return false
	}

	// the pattern matched, so the marker is there; take the last one like the
	// greedy pattern does
	payload := s[strings.LastIndex(s, dataURIBase64Mark)+len(dataURIBase64Mark):]
	return IsBase64(payload)
}

const dataURIBase64Mark = ";base64,"

// IsMultiByte string.
func IsMultiByte(s string) bool { return s != "" && rxMultiByte.MatchString(s) }

// IsISBN10 string. The last char is the check digit (0-9 or X).
func IsISBN10(s string) bool {
	if s == "" || !rxISBN10.MatchString(s) {
		return false
	}

	sum := 0
	for i := 0; i < 10; i++ {
		d := int(s[i] - '0')
		if s[i] == 'X' {
			d = 10
		}
		sum += (10 - i) * d
	}
	return sum%11 == 0
}

// IsISBN13 checks the prefix and check digit of a 13-digit ISBN.
// The prefix 979-0 is reserved for ISMNs.
func IsISBN13(s string) bool {
	if s == "" || !rxISBN13.MatchString(s) {
		return false
	}

	sum := 0
	for i := 0; i < 13; i++ {
		d := int(s[i] - '0')
		if i%2 == 1 {
			d *= 3
		}
		sum += d
	}
	return sum%10 == 0
}

// IsHexadecimal string.
func IsHexadecimal(s string) bool { return s != "" && rxHexadecimal.MatchString(s) }

// IsCnMobile string.
func IsCnMobile(s string) bool { return s != "" && rxCnMobile.MatchString(s) }

// IsHexColor string.
func IsHexColor(s string) bool { return s != "" && rxHexColor.MatchString(s) }

// IsRGBColor string.
func IsRGBColor(s string) bool { return s != "" && rxRGBColor.MatchString(s) }

// IsAlpha string.
func IsAlpha(s string) bool { return s != "" && rxAlpha.MatchString(s) }

// IsAlphaNum string.
func IsAlphaNum(s string) bool { return s != "" && rxAlphaNum.MatchString(s) }

// IsAlphaDash string.
func IsAlphaDash(s string) bool { return s != "" && rxAlphaDash.MatchString(s) }

// numberToString is strutil.ToString, which only knows the predeclared types, with a
// second try on the underlying value for a defined type (eg. type Age int). A type with
// its own String() is checked by that text.
func numberToString(v any) (string, error) {
	s, err := strutil.ToString(v)
	if err != nil {
		return strutil.ToString(ivalidators.Underlying(v))
	}
	return s, nil
}

// IsNumber string. should >= 0
func IsNumber(v any) bool {
	v = reflectx.IndirectValue(v)

	if v == nil {
		return false
	}

	if s, err := numberToString(v); err == nil {
		return s != "" && rxNumber.MatchString(s)
	}
	return false
}

// IsNumeric is string/int number. should >= 0
func IsNumeric(v any) bool {
	v = reflectx.IndirectValue(v)

	if v == nil {
		return false
	}

	if s, err := numberToString(v); err == nil {
		return s != "" && rxNumber.MatchString(s)
	}
	return false
}

// IsStringNumber is string number. should >= 0
func IsStringNumber(s string) bool { return s != "" && rxNumber.MatchString(s) }

// IsEmail check
//
// The address may be at most 254 characters long, its local part at most 64 and each label of
// its domain at most 63 (RFC 5321).
func IsEmail(s string) bool {
	if s == "" || len(s) > 254 || !rxEmail.MatchString(s) {
		return false
	}

	// the domain has no '@', so the last one ends the local part, even a quoted one
	at := strings.LastIndexByte(s, '@')
	if at > 64 {
		return false
	}

	domain := s[at+1:]
	if strings.HasSuffix(domain, "]") {
		return IsIPv4(domain[1 : len(domain)-1])
	}
	for domain != "" {
		var label string
		label, domain, _ = strings.Cut(domain, ".")
		if len(label) > 63 {
			return false
		}
	}
	return true
}

// IsUUID string
func IsUUID(s string) bool { return s != "" && rxUUID.MatchString(s) }

// IsUUID3 string
func IsUUID3(s string) bool { return s != "" && rxUUID3.MatchString(s) }

// IsUUID4 string
func IsUUID4(s string) bool { return s != "" && rxUUID4.MatchString(s) }

// IsUUID5 string
func IsUUID5(s string) bool { return s != "" && rxUUID5.MatchString(s) }

// IsUUID7 reports whether s is a version 7 UUID as defined by RFC 9562.
func IsUUID7(s string) bool { return s != "" && rxUUID7.MatchString(s) }

// IsIP is the validation function for validating if the field's value is a valid v4 or v6 IP address.
func IsIP(s string) bool { return s != "" && net.ParseIP(s) != nil }

// IsIPv4 is the validation function for validating if a value is a valid v4 IP address.
func IsIPv4(s string) bool {
	if s == "" {
		return false
	}

	// an IPv4-mapped IPv6 address like "::ffff:1.2.3.4" also has a 4-byte form,
	// so tell the families apart by the text instead of ip.To4()
	return net.ParseIP(s) != nil && !strings.Contains(s, ":")
}

// IsIPv6 is the validation function for validating if the field's value is a valid v6 IP address.
func IsIPv6(s string) bool {
	return net.ParseIP(s) != nil && strings.Contains(s, ":")
}

// IsMAC is the validation function for validating if the field's value is a valid MAC address.
func IsMAC(s string) bool {
	if s == "" {
		return false
	}
	_, err := net.ParseMAC(s)
	return err == nil
}

// IsCIDRv4 is the validation function for validating if the field's value is a valid v4 CIDR address.
func IsCIDRv4(s string) bool {
	if s == "" {
		return false
	}
	_, _, err := net.ParseCIDR(s)
	return err == nil && !strings.Contains(s, ":")
}

// IsCIDRv6 is the validation function for validating if the field's value is a valid v6 CIDR address.
func IsCIDRv6(s string) bool {
	if s == "" {
		return false
	}

	_, _, err := net.ParseCIDR(s)
	return err == nil && strings.Contains(s, ":")
}

// IsCIDR is the validation function for validating if the field's value is a valid v4 or v6 CIDR address.
func IsCIDR(s string) bool {
	if s == "" {
		return false
	}

	_, _, err := net.ParseCIDR(s)
	return err == nil
}

// IsJSON checks whether the string is a valid JSON object or array using Unmarshal.
func IsJSON(s string) bool {
	trimmed := strings.TrimLeft(s, " \t\r\n")
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[') {
		return false
	}
	var js json.RawMessage
	return Unmarshal([]byte(s), &js) == nil
}

// HasLowerCase reports whether s contains any Unicode lower case letter.
func HasLowerCase(s string) bool {
	return strings.ContainsFunc(s, unicode.IsLower)
}

// HasUpperCase reports whether s contains any Unicode upper case letter.
func HasUpperCase(s string) bool {
	return strings.ContainsFunc(s, unicode.IsUpper)
}

// StartsWith check string is starts with sub-string
func StartsWith(s, sub string) bool { return s != "" && strings.HasPrefix(s, sub) }

// EndsWith check string is ends with sub-string
func EndsWith(s, sub string) bool { return s != "" && strings.HasSuffix(s, sub) }

// StringContains check string is containing sub-string
func StringContains(s, sub string) bool { return s != "" && strings.Contains(s, sub) }

// Regexp match value string
func Regexp(str string, pattern string) bool {
	ok, _ := regexp.MatchString(pattern, str)
	return ok
}
