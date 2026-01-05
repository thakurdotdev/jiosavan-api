package utils

import "strings"

// CreateImageLinks generates image links for different qualities (50x50, 150x150, 500x500)
func CreateImageLinks(link string) interface{} {
	if link == "" {
		return ""
	}

	qualities := []string{"50x50", "150x150", "500x500"}

	for _, q := range qualities {
		if strings.Contains(link, q) {
			var links []QualityLink
			for _, quality := range qualities {
				links = append(links, QualityLink{
					Quality: quality,
					Link:    strings.Replace(link, q, quality, 1),
				})
			}
			return links
		}
	}

	return link
}
