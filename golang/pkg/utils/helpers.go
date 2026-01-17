package utils

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var ValidLanguages = []string{
	"hindi", "english", "punjabi", "tamil", "telugu", "marathi",
	"gujarati", "bengali", "kannada", "bhojpuri", "malayalam",
	"urdu", "haryanvi", "rajasthani", "odia", "assamese",
}

var validLanguagesMap = make(map[string]bool)

var jioSaavnLinkPattern = regexp.MustCompile(`^(https?://)?(www\.)?jiosaavn\.com/(song|shows|album|artist|featured|label|mix)/(.+)$`)

func init() {
	for _, lang := range ValidLanguages {
		validLanguagesMap[lang] = true
	}
}

func TokenFromLink(link string) string {
	if idx := strings.LastIndex(link, "/"); idx >= 0 && idx < len(link)-1 {
		return link[idx+1:]
	}
	return ""
}

func IsJioSaavnLink(url string) bool {
	return jioSaavnLinkPattern.MatchString(url)
}

func ParseBool(value string) bool {
	return value == "true" || value == "1"
}

func ParseInt(value string) int {
	if value == "" {
		return 0
	}
	i, _ := strconv.Atoi(value)
	return i
}

func ValidLangs(langs string) string {
	if langs == "" {
		return ""
	}

	parts := strings.Split(langs, ",")
	validLangs := make([]string, 0, len(parts))

	for _, lang := range parts {
		lang = strings.TrimSpace(lang)
		if validLanguagesMap[lang] {
			validLangs = append(validLangs, lang)
		}
	}

	return strings.Join(validLangs, ",")
}

func DecodeHTML(s string) string {
	return html.UnescapeString(s)
}

func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func ToCamelCase(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{}, len(v))
		for key, value := range v {
			result[snakeToCamel(key)] = ToCamelCase(value)
		}
		return result
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = ToCamelCase(item)
		}
		return result
	default:
		return data
	}
}

func snakeToCamel(s string) string {
	if !strings.Contains(s, "_") {
		return s
	}
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		parts[i] = Capitalize(parts[i])
	}
	return strings.Join(parts, "")
}
