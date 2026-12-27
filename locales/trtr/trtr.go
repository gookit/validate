package trtr

import "github.com/gookit/validate/v2"

// Name language name
const Name = "tr-TR"

// Register language data to validate.Validation
func Register(v *validate.Validation) {
	v.AddMessages(Data)
}

// RegisterGlobal register to the validate global messages
func RegisterGlobal() {
	validate.AddGlobalMessages(Data)
}

// Data tr-TR language messages
var Data = map[string]string{
	"_": "{field} alanı doğrulamayı geçemedi",
	// builtin
	"_validate": "{field} alanı doğrulamayı geçemedi",
	"_filter":   "{field} verisi geçersiz",
	// int value
	"min": "{field} için en küçük değer: %v",
	"max": "{field} için en büyük değer: %v",
	// type check: int
	"isInt":  "{field} bir tam sayı olmalıdır",
	"isInt1": "{field} bir tam sayı olmalı ve en az %d olmalıdır",
	"isInt2": "{field} bir tam sayı olmalı ve %d - %d aralığında olmalıdır",
	"isInts": "{field} bir tam sayı dilimi (slice) olmalıdır",
	"isUint": "{field} işaretsiz bir tam sayı (>= 0) olmalıdır",
	// type check: string
	"isString":  "{field} bir metin olmalıdır",
	"isString1": "{field} bir metin olmalı ve en az uzunluğu %d olmalıdır",
	// length
	"minLength": "{field} için en az uzunluk: %d",
	"maxLength": "{field} için en fazla uzunluk: %d",
	"length":    "{field} uzunluğu %v olmalıdır",
	// string length. calc rune
	"stringLength":  "{field} uzunluğu %d - %d aralığında olmalıdır",
	"stringLength1": "{field} için en az uzunluk: %d",
	"stringLength2": "{field} uzunluğu %d - %d aralığında olmalıdır",
	"isURL":         "{field} geçerli bir URL adresi olmalıdır",
	"isFullURL":     "{field} geçerli bir tam URL adresi olmalıdır",
	"isActiveURL":   "{field} etkin ve erişilebilir bir URL olmalıdır",
	"regexp":        "{field} şu kalıpla eşleşmelidir: %s",
	"isFile":        "{field} yüklenmiş bir dosya olmalıdır",
	"isImage":       "{field} yüklenmiş bir resim dosyası olmalıdır",
	"enum":          "{field} değeri şu listede olmalıdır: %v",
	"range":         "{field} değeri %v - %v aralığında olmalıdır",
	// rule-level logical OR (#292): %v renders the sub-validator name list
	"rule_one_of": "{field} şunlardan hiçbirini karşılamadı: %v",
	// int compare
	"lt":       "{field} değeri %v değerinden küçük olmalıdır",
	"gt":       "{field} değeri %v değerinden büyük olmalıdır",
	"isEqual":  "{field} değeri %v değerine eşit olmalıdır",
	"notEqual": "{field} değeri %v değerine eşit olamaz",
	"intEqual": "{field} değeri %v değerine eşit olmalıdır",
	// required
	"required":           "{field} alanı boş bırakılamaz",
	"requiredIf":         "{args0} değeri {args1end} içinde olduğunda {field} alanı zorunludur",
	"requiredUnless":     "{args0} değeri {args1end} içinde olmadıkça {field} alanı zorunludur",
	"requiredWith":       "{values} mevcut olduğunda {field} alanı zorunludur",
	"requiredWithAll":    "{values} mevcut olduğunda {field} alanı zorunludur",
	"requiredWithout":    "{values} mevcut olmadığında {field} alanı zorunludur",
	"requiredWithoutAll": "{values} alanlarından hiçbiri mevcut olmadığında {field} alanı zorunludur",
	// field compare
	"eqField":  "{field} değeri %s alanına eşit olmalıdır",
	"neField":  "{field} değeri %s alanına eşit olamaz",
	"ltField":  "{field} değeri %s alanından küçük olmalıdır",
	"lteField": "{field} değeri %s alanından küçük veya ona eşit olmalıdır",
	"gtField":  "{field} değeri %s alanından büyük olmalıdır",
	"gteField": "{field} değeri %s alanından büyük veya ona eşit olmalıdır",
	// data type
	"bool":    "{field} mantıksal (bool) bir değer olmalıdır",
	"float":   "{field} ondalıklı (float) bir sayı olmalıdır",
	"slice":   "{field} bir dilim (slice) olmalıdır",
	"map":     "{field} bir map olmalıdır",
	"array":   "{field} bir dizi olmalıdır",
	"strings": "{field} bir metin dizisi ([]string) olmalıdır",
	"notIn":   "{field} değeri şu listede olmamalıdır: %v",
	//
	"contains":       "{field} değeri şunu içermelidir: %s",
	"stringContains": "{field} değeri şunu içermelidir: %s",
	"notContains":    "{field} değeri şunu içermemelidir: %s",
	"startsWith":     "{field} değeri şununla başlamalıdır: %s",
	"endsWith":       "{field} değeri şununla bitmelidir: %s",
	"email":          "{field} geçerli bir e-posta adresi olmalıdır",
	"regex":          "{field} değeri düzenli ifade denetiminden geçemedi",
	"file":           "{field} bir dosya olmalıdır",
	"image":          "{field} bir resim olmalıdır",
	// date
	"date":    "{field} bir tarih metni olmalıdır",
	"gtDate":  "{field} değeri %s tarihinden sonra olmalıdır",
	"ltDate":  "{field} değeri %s tarihinden önce olmalıdır",
	"gteDate": "{field} değeri %s tarihinde veya sonrasında olmalıdır",
	"lteDate": "{field} değeri %s tarihinde veya öncesinde olmalıdır",
	// check char
	"hasWhitespace":  "{field} boşluk karakteri içermelidir",
	"ascii":          "{field} bir ASCII metni olmalıdır",
	"alpha":          "{field} yalnızca harf içermelidir",
	"alphaNum":       "{field} yalnızca harf ve rakam içermelidir",
	"alphaDash":      "{field} yalnızca harf, rakam, tire (-) ve alt çizgi (_) içermelidir",
	"multiByte":      "{field} çok baytlı bir metin olmalıdır",
	"base64":         "{field} bir base64 metni olmalıdır",
	"dnsName":        "{field} bir DNS metni olmalıdır",
	"dataURI":        "{field} bir DataURL metni olmalıdır",
	"empty":          "{field} boş olmalıdır",
	"hexColor":       "{field} onaltılık (hex) bir renk kodu olmalıdır",
	"hexadecimal":    "{field} onaltılık (hex) bir metin olmalıdır",
	"json":           "{field} bir JSON metni olmalıdır",
	"lat":            "{field} bir enlem koordinatı olmalıdır",
	"lon":            "{field} bir boylam koordinatı olmalıdır",
	"num":            "{field} bir sayı metni (>=0) olmalıdır",
	"isNumeric":      "{field} bir sayı metni (>=0) olmalıdır",
	"isStringNumber": "{field} bir sayı metni (>=0) olmalıdır",
	"isIntString":    "{field} bir tam sayı metni olmalıdır",
	"mac":            "{field} bir MAC adresi olmalıdır",
	"cnMobile":       "{field} 11 haneli bir Çin cep telefonu numarası olmalıdır",
	"printableASCII": "{field} yazdırılabilir bir ASCII metni olmalıdır",
	"rgbColor":       "{field} bir RGB renk metni olmalıdır",
	"fullURL":        "{field} tam bir URL metni olmalıdır",
	"full":           "{field} bir URL metni olmalıdır",
	"ip":             "{field} bir IP (v4 veya v6) adresi olmalıdır",
	"ipv4":           "{field} bir IPv4 adresi olmalıdır",
	"ipv6":           "{field} bir IPv6 adresi olmalıdır",
	"CIDR":           "{field} bir CIDR metni olmalıdır",
	"CIDRv4":         "{field} bir CIDRv4 metni olmalıdır",
	"CIDRv6":         "{field} bir CIDRv6 metni olmalıdır",
	"uuid":           "{field} bir UUID metni olmalıdır",
	"uuid3":          "{field} bir UUID3 metni olmalıdır",
	"uuid4":          "{field} bir UUID4 metni olmalıdır",
	"uuid5":          "{field} bir UUID5 metni olmalıdır",
	"uuid7":          "{field} sürüm 7 UUID olmalıdır",
	"filePath":       "{field} var olan bir dosya yolu olmalıdır",
	"pathExists":     "{field} var olan bir yol olmalıdır",
	"unixPath":       "{field} bir Unix yol metni olmalıdır",
	"winPath":        "{field} bir Windows yol metni olmalıdır",
	"isbn10":         "{field} bir ISBN-10 metni olmalıdır",
	"isbn13":         "{field} bir ISBN-13 metni olmalıdır",
}
