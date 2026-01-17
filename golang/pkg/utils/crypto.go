package utils

import (
	"crypto/des"
	"encoding/base64"
	"strings"
)

type QualityLink struct {
	Quality string `json:"quality"`
	Link    string `json:"link"`
}

var downloadQualities = []struct {
	ID      string
	Bitrate string
}{
	{"_12", "12kbps"},
	{"_48", "48kbps"},
	{"_96", "96kbps"},
	{"_160", "160kbps"},
	{"_320", "320kbps"},
}

var desKey = []byte("38346591")

func decryptDES(encryptedData, key []byte) ([]byte, error) {
	block, err := des.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	if len(encryptedData)%blockSize != 0 {
		return nil, err
	}

	decrypted := make([]byte, len(encryptedData))
	for i := 0; i < len(encryptedData); i += blockSize {
		block.Decrypt(decrypted[i:i+blockSize], encryptedData[i:i+blockSize])
	}

	if len(decrypted) > 0 {
		padding := int(decrypted[len(decrypted)-1])
		if padding > 0 && padding <= blockSize {
			decrypted = decrypted[:len(decrypted)-padding]
		}
	}

	return decrypted, nil
}

func CreateDownloadLinks(encryptedMediaURL string) interface{} {
	if encryptedMediaURL == "" {
		return ""
	}

	encryptedData, err := base64.StdEncoding.DecodeString(encryptedMediaURL)
	if err != nil {
		return encryptedMediaURL
	}

	decrypted, err := decryptDES(encryptedData, desKey)
	if err != nil {
		return encryptedMediaURL
	}

	decryptedLink := string(decrypted)

	for _, q := range downloadQualities {
		if strings.Contains(decryptedLink, q.ID) {
			links := make([]QualityLink, len(downloadQualities))
			for i, quality := range downloadQualities {
				links[i] = QualityLink{
					Quality: quality.Bitrate,
					Link:    strings.Replace(decryptedLink, q.ID, quality.ID, 1),
				}
			}
			return links
		}
	}

	return decryptedLink
}
