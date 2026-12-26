package azaz

import "github.com/gookit/validate/v2"

// Name language name
const Name = "az-AZ"

// Register language data to validate.Validation
func Register(v *validate.Validation) {
	v.AddMessages(Data)
}

// RegisterGlobal register to the validate global messages
func RegisterGlobal() {
	validate.AddGlobalMessages(Data)
}

// Data az-AZ language messages
var Data = map[string]string{
	"_": "{field} sahəsi yoxlamadan keçmədi",
	// builtin
	"_validate": "{field} sahəsi yoxlamadan keçmədi",
	"_filter":   "{field} məlumatı yanlışdır",
	// int value
	"min": "{field} üçün ən kiçik qiymət: %v",
	"max": "{field} üçün ən böyük qiymət: %v",
	// type check: int
	"isInt":  "{field} tam ədəd olmalıdır",
	"isInt1": "{field} tam ədəd olmalı və minimum qiyməti %d olmalıdır",
	"isInt2": "{field} tam ədəd olmalı və %d - %d aralığında olmalıdır",
	"isInts": "{field} tam ədədlərdən ibarət slice olmalıdır",
	"isUint": "{field} işarəsiz tam ədəd (>= 0) olmalıdır",
	// type check: string
	"isString":  "{field} mətn olmalıdır",
	"isString1": "{field} mətn olmalı və minimum uzunluğu %d olmalıdır",
	// length
	"minLength": "{field} üçün minimum uzunluq: %d",
	"maxLength": "{field} üçün maksimum uzunluq: %d",
	"length":    "{field} uzunluğu %v olmalıdır",
	// string length. calc rune
	"stringLength":  "{field} uzunluğu %d - %d aralığında olmalıdır",
	"stringLength1": "{field} üçün minimum uzunluq: %d",
	"stringLength2": "{field} uzunluğu %d - %d aralığında olmalıdır",
	"isURL":         "{field} düzgün URL ünvanı olmalıdır",
	"isFullURL":     "{field} düzgün tam URL ünvanı olmalıdır",
	"isActiveURL":   "{field} aktiv və əlçatan URL olmalıdır",
	"regexp":        "{field} bu şablona uyğun olmalıdır: %s",
	"isFile":        "{field} yüklənmiş fayl olmalıdır",
	"isImage":       "{field} yüklənmiş şəkil faylı olmalıdır",
	"enum":          "{field} qiyməti bu siyahıda olmalıdır: %v",
	"range":         "{field} qiyməti %v - %v aralığında olmalıdır",
	// rule-level logical OR (#292): %v renders the sub-validator name list
	"rule_one_of": "{field} bunlardan heç birinə uyğun gəlmədi: %v",
	// int compare
	"lt":       "{field} qiyməti %v qiymətindən kiçik olmalıdır",
	"gt":       "{field} qiyməti %v qiymətindən böyük olmalıdır",
	"isEqual":  "{field} qiyməti %v qiymətinə bərabər olmalıdır",
	"notEqual": "{field} qiyməti %v qiymətinə bərabər ola bilməz",
	"intEqual": "{field} qiyməti %v qiymətinə bərabər olmalıdır",
	// required
	"required":           "{field} sahəsi boş ola bilməz",
	"requiredIf":         "{args0} qiyməti {args1end} daxilində olduqda {field} sahəsi tələb olunur",
	"requiredUnless":     "{args0} qiyməti {args1end} daxilində olmadıqda {field} sahəsi tələb olunur",
	"requiredWith":       "{values} mövcud olduqda {field} sahəsi tələb olunur",
	"requiredWithAll":    "{values} mövcud olduqda {field} sahəsi tələb olunur",
	"requiredWithout":    "{values} mövcud olmadıqda {field} sahəsi tələb olunur",
	"requiredWithoutAll": "{values} sahələrindən heç biri mövcud olmadıqda {field} sahəsi tələb olunur",
	// field compare
	"eqField":  "{field} qiyməti %s sahəsinə bərabər olmalıdır",
	"neField":  "{field} qiyməti %s sahəsinə bərabər ola bilməz",
	"ltField":  "{field} qiyməti %s sahəsindən kiçik olmalıdır",
	"lteField": "{field} qiyməti %s sahəsindən kiçik və ya ona bərabər olmalıdır",
	"gtField":  "{field} qiyməti %s sahəsindən böyük olmalıdır",
	"gteField": "{field} qiyməti %s sahəsindən böyük və ya ona bərabər olmalıdır",
	// data type
	"bool":    "{field} məntiqi (bool) qiymət olmalıdır",
	"float":   "{field} onluq (float) ədəd olmalıdır",
	"slice":   "{field} slice olmalıdır",
	"map":     "{field} map olmalıdır",
	"array":   "{field} massiv olmalıdır",
	"strings": "{field} mətn massivi ([]string) olmalıdır",
	"notIn":   "{field} qiyməti bu siyahıda olmamalıdır: %v",
	//
	"contains":       "{field} qiymətində bu olmalıdır: %s",
	"stringContains": "{field} qiymətində bu olmalıdır: %s",
	"notContains":    "{field} qiymətində bu olmamalıdır: %s",
	"startsWith":     "{field} qiyməti bununla başlamalıdır: %s",
	"endsWith":       "{field} qiyməti bununla bitməlidir: %s",
	"email":          "{field} düzgün e-poçt ünvanı olmalıdır",
	"regex":          "{field} qiyməti müntəzəm ifadə yoxlamasından keçmədi",
	"file":           "{field} fayl olmalıdır",
	"image":          "{field} şəkil olmalıdır",
	// date
	"date":    "{field} tarix mətni olmalıdır",
	"gtDate":  "{field} qiyməti %s tarixindən sonra olmalıdır",
	"ltDate":  "{field} qiyməti %s tarixindən əvvəl olmalıdır",
	"gteDate": "{field} qiyməti %s tarixində və ya ondan sonra olmalıdır",
	"lteDate": "{field} qiyməti %s tarixində və ya ondan əvvəl olmalıdır",
	// check char
	"hasWhitespace":  "{field} boşluq simvolu ehtiva etməlidir",
	"ascii":          "{field} ASCII mətni olmalıdır",
	"alpha":          "{field} yalnız hərflərdən ibarət olmalıdır",
	"alphaNum":       "{field} yalnız hərf və rəqəmlərdən ibarət olmalıdır",
	"alphaDash":      "{field} yalnız hərf, rəqəm, tire (-) və alt xəttdən (_) ibarət olmalıdır",
	"multiByte":      "{field} çoxbaytlı mətn olmalıdır",
	"base64":         "{field} base64 mətni olmalıdır",
	"dnsName":        "{field} DNS mətni olmalıdır",
	"dataURI":        "{field} DataURL mətni olmalıdır",
	"empty":          "{field} boş olmalıdır",
	"hexColor":       "{field} onaltılıq (hex) rəng kodu olmalıdır",
	"hexadecimal":    "{field} onaltılıq (hex) mətn olmalıdır",
	"json":           "{field} JSON mətni olmalıdır",
	"lat":            "{field} en dairəsi koordinatı olmalıdır",
	"lon":            "{field} uzunluq dairəsi koordinatı olmalıdır",
	"num":            "{field} ədəd mətni (>=0) olmalıdır",
	"isNumeric":      "{field} ədəd mətni (>=0) olmalıdır",
	"isStringNumber": "{field} ədəd mətni (>=0) olmalıdır",
	"isIntString":    "{field} tam ədəd mətni olmalıdır",
	"mac":            "{field} MAC ünvanı olmalıdır",
	"cnMobile":       "{field} 11 rəqəmli Çin mobil telefon nömrəsi olmalıdır",
	"printableASCII": "{field} çap edilə bilən ASCII mətni olmalıdır",
	"rgbColor":       "{field} RGB rəng mətni olmalıdır",
	"fullURL":        "{field} tam URL mətni olmalıdır",
	"full":           "{field} URL mətni olmalıdır",
	"ip":             "{field} IP (v4 və ya v6) ünvanı olmalıdır",
	"ipv4":           "{field} IPv4 ünvanı olmalıdır",
	"ipv6":           "{field} IPv6 ünvanı olmalıdır",
	"CIDR":           "{field} CIDR mətni olmalıdır",
	"CIDRv4":         "{field} CIDRv4 mətni olmalıdır",
	"CIDRv6":         "{field} CIDRv6 mətni olmalıdır",
	"uuid":           "{field} UUID mətni olmalıdır",
	"uuid3":          "{field} UUID3 mətni olmalıdır",
	"uuid4":          "{field} UUID4 mətni olmalıdır",
	"uuid5":          "{field} UUID5 mətni olmalıdır",
	"uuid7":          "{field} 7-ci versiya UUID olmalıdır",
	"filePath":       "{field} mövcud fayl yolu olmalıdır",
	"pathExists":     "{field} mövcud yol olmalıdır",
	"unixPath":       "{field} Unix yol mətni olmalıdır",
	"winPath":        "{field} Windows yol mətni olmalıdır",
	"isbn10":         "{field} ISBN-10 mətni olmalıdır",
	"isbn13":         "{field} ISBN-13 mətni olmalıdır",
}
