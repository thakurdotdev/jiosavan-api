package utils

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// ValidLanguages list of supported languages
var ValidLanguages = []string{
	"hindi", "english", "punjabi", "tamil", "telugu", "marathi",
	"gujarati", "bengali", "kannada", "bhojpuri", "malayalam",
	"urdu", "haryanvi", "rajasthani", "odia", "assamese",
}

// TokenFromLink extracts the token from a JioSaavn link
func TokenFromLink(link string) string {
	parts := strings.Split(link, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return ""
}

// IsJioSaavnLink checks if the given URL is a valid JioSaavn link
func IsJioSaavnLink(url string) bool {
	pattern := `^(https?://)?(www.)?jiosaavn\.com/(song|shows|album|artist|featured|label|mix)/(.+)$`
	matched, _ := regexp.MatchString(pattern, url)
	return matched
}

// ParseBool parses a boolean value from a string or number
func ParseBool(value string) bool {
	return value == "true" || value == "1"
}

// ParseInt safely parses an integer from a string, returns 0 on error
func ParseInt(value string) int {
	if value == "" {
		return 0
	}
	i, _ := strconv.Atoi(value)
	return i
}

// ValidLangs filters and validates language parameters
func ValidLangs(langs string) string {
	if langs == "" {
		return ""
	}

	var validLangs []string
	for _, lang := range strings.Split(langs, ",") {
		lang = strings.TrimSpace(lang)
		for _, v := range ValidLanguages {
			if lang == v {
				validLangs = append(validLangs, lang)
				break
			}
		}
	}

	return strings.Join(validLangs, ",")
}

// DecodeHTML decodes HTML entities in a string
func DecodeHTML(s string) string {
	return html.UnescapeString(s)
}

// Capitalize capitalizes the first letter of a string
func Capitalize(s string) string {
	if len(s) == 0 {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// ToCamelCase converts a snake_case map to camelCase recursively
func ToCamelCase(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, value := range v {
			camelKey := snakeToCamel(key)
			result[camelKey] = ToCamelCase(value)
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

// snakeToCamel converts snake_case to camelCase
func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		parts[i] = Capitalize(parts[i])
	}
	return strings.Join(parts, "")
}
