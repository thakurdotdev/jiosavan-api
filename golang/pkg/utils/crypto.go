package utils

import (
	"crypto/des"
	"encoding/base64"
	"strings"
)

// Quality represents either a string URL or array of quality links
type QualityLink struct {
	Quality string `json:"quality"`
	Link    string `json:"link"`
}

// decryptDES decrypts data using DES-ECB mode
func decryptDES(encryptedData, key []byte) ([]byte, error) {
	block, err := des.NewCipher(key)
	if err != nil {
		return nil, err
	}

	if len(encryptedData)%block.BlockSize() != 0 {
		return nil, err
	}

	decrypted := make([]byte, len(encryptedData))
	for i := 0; i < len(encryptedData); i += block.BlockSize() {
		block.Decrypt(decrypted[i:i+block.BlockSize()], encryptedData[i:i+block.BlockSize()])
	}

	// Remove PKCS5 padding
	if len(decrypted) > 0 {
		padding := int(decrypted[len(decrypted)-1])
		if padding > 0 && padding <= block.BlockSize() {
			decrypted = decrypted[:len(decrypted)-padding]
		}
	}

	return decrypted, nil
}

// CreateDownloadLinks decrypts the encrypted media URL and generates download links for different bitrates
func CreateDownloadLinks(encryptedMediaURL string) interface{} {
	if encryptedMediaURL == "" {
		return ""
	}

	qualities := []struct {
		ID      string
		Bitrate string
	}{
		{"_12", "12kbps"},
		{"_48", "48kbps"},
		{"_96", "96kbps"},
		{"_160", "160kbps"},
		{"_320", "320kbps"},
	}

	key := []byte("38346591")

	// Decode base64
	encryptedData, err := base64.StdEncoding.DecodeString(encryptedMediaURL)
	if err != nil {
		return encryptedMediaURL
	}

	// Decrypt using DES-ECB
	decrypted, err := decryptDES(encryptedData, key)
	if err != nil {
		return encryptedMediaURL
	}

	decryptedLink := string(decrypted)

	// Find which quality ID exists in the link and replace with all qualities
	var links []QualityLink
	for _, q := range qualities {
		if strings.Contains(decryptedLink, q.ID) {
			for _, quality := range qualities {
				links = append(links, QualityLink{
					Quality: quality.Bitrate,
					Link:    strings.Replace(decryptedLink, q.ID, quality.ID, 1),
				})
			}
			return links
		}
	}

	return decryptedLink
}
