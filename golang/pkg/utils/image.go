package utils

import "strings"

var imageQualities = []string{"50x50", "150x150", "500x500"}

func CreateImageLinks(link string) interface{} {
	if link == "" {
		return ""
	}

	for _, q := range imageQualities {
		if strings.Contains(link, q) {
			links := make([]QualityLink, len(imageQualities))
			for i, quality := range imageQualities {
				links[i] = QualityLink{
					Quality: quality,
					Link:    strings.Replace(link, q, quality, 1),
				}
			}
			return links
		}
	}

	return link
}
