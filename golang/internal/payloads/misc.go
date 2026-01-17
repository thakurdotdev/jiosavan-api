package payloads

import (
	"fmt"
	"strings"

	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

func MiniPayload(data map[string]interface{}) models.MiniResponse {
	moreInfo, _ := data["more_info"].(map[string]interface{})
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	entityType := getString(data, "type")
	subtitle := getString(data, "subtitle")

	mini := models.MiniResponse{
		ID:         getString(data, "id"),
		Name:       utils.DecodeHTML(getString(data, "title")),
		Subtitle:   utils.DecodeHTML(subtitle),
		Type:       entityType,
		URL:        getString(data, "perma_url"),
		Image:      utils.CreateImageLinks(getString(data, "image")),
		HeaderDesc: utils.DecodeHTML(getString(data, "header_desc")),
	}

	if explicit := getString(data, "explicit_content"); explicit != "" {
		mini.Explicit = utils.ParseBool(explicit)
	}

	if entityType == "song" {
		if dur := getString(moreInfo, "duration"); dur != "" {
			mini.Duration = utils.ParseInt(dur)
		}
		if enc := getString(moreInfo, "encrypted_media_url"); enc != "" {
			mini.DownloadURL = utils.CreateDownloadLinks(enc)
		}
		mini.Album = utils.DecodeHTML(getString(moreInfo, "album"))
		mini.AlbumID = getString(moreInfo, "album_id")
		mini.AlbumURL = getString(moreInfo, "album_url")

		parts := strings.Split(subtitle, "-")
		if len(parts) > 0 {
			mini.Subtitle = strings.TrimSpace(parts[0])
		}
	}

	if entityType == "album" {
		if artistMapData, ok := moreInfo["artistMap"].(map[string]interface{}); ok {
			if artists := getArray(artistMapData, "artists"); artists != nil {
				names := make([]string, 0)
				for _, a := range artists {
					if artist, ok := a.(map[string]interface{}); ok {
						if name := getString(artist, "name"); name != "" {
							names = append(names, strings.TrimSpace(name))
						}
					}
				}
				if len(names) > 0 {
					mini.Subtitle = strings.Join(names, ",")
				}
			}
		}
	}

	if entityType == "album" || entityType == "song" {
		if artistMap := moreInfo["artistMap"]; artistMap != nil {
			mini.ArtistMap = ArtistMapPayload(artistMap)
		}
	}

	if entityType == "radio_station" {
		mini.Color = getString(moreInfo, "color")
	}

	if list, ok := data["list"].([]interface{}); ok {
		ids := make([]string, 0)
		for _, item := range list {
			if m, ok := item.(map[string]interface{}); ok {
				ids = append(ids, getString(m, "id"))
			}
		}
		mini.List = strings.Join(ids, ",")
	}

	return mini
}

func ArtistMapPayload(data interface{}) *models.ArtistMapResponse {
	if data == nil {
		return &models.ArtistMapResponse{
			PrimaryArtists:  []models.ArtistMiniResponse{},
			FeaturedArtists: []models.ArtistMiniResponse{},
			Artists:         []models.ArtistMiniResponse{},
		}
	}

	if _, ok := data.(string); ok {
		return &models.ArtistMapResponse{
			PrimaryArtists:  []models.ArtistMiniResponse{},
			FeaturedArtists: []models.ArtistMiniResponse{},
			Artists:         []models.ArtistMiniResponse{},
		}
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return &models.ArtistMapResponse{
			PrimaryArtists:  []models.ArtistMiniResponse{},
			FeaturedArtists: []models.ArtistMiniResponse{},
			Artists:         []models.ArtistMiniResponse{},
		}
	}

	result := &models.ArtistMapResponse{
		PrimaryArtists:  dedupArtistsFromRaw(transformArtists(dataMap["primary_artists"])),
		FeaturedArtists: dedupArtistsFromRaw(transformArtists(dataMap["featured_artists"])),
		Artists:         dedupArtistsFromRaw(transformArtists(dataMap["artists"])),
	}

	return result
}

func transformArtists(data interface{}) []models.ArtistMiniResponse {
	artists := make([]models.ArtistMiniResponse, 0)

	arr, ok := data.([]interface{})
	if !ok {
		return artists
	}

	for _, a := range arr {
		artistMap, ok := a.(map[string]interface{})
		if !ok {
			continue
		}

		url := getString(artistMap, "perma_url")
		if url == "" {
			url = getString(artistMap, "url")
		}

		artist := models.ArtistMiniResponse{
			ID:    getString(artistMap, "id"),
			Name:  utils.DecodeHTML(getString(artistMap, "name")),
			Role:  getString(artistMap, "role"),
			Image: utils.CreateImageLinks(getString(artistMap, "image")),
			Type:  getString(artistMap, "type"),
			URL:   url,
		}

		artists = append(artists, artist)
	}

	return artists
}

func dedupArtistsFromRaw(artists []models.ArtistMiniResponse) []models.ArtistMiniResponse {
	seen := make(map[string]bool)
	result := make([]models.ArtistMiniResponse, 0)
	for _, artist := range artists {
		if !seen[artist.ID] {
			seen[artist.ID] = true
			result = append(result, artist)
		}
	}
	return result
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getStringOrInt(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		switch v := val.(type) {
		case string:
			return v
		case float64:
			return fmt.Sprintf("%.0f", v)
		case int:
			return fmt.Sprintf("%d", v)
		}
	}
	return ""
}

func getBool(data map[string]interface{}, key string) bool {
	if val, ok := data[key]; ok {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}

func getArray(data map[string]interface{}, key string) []interface{} {
	if val, ok := data[key]; ok {
		if arr, ok := val.([]interface{}); ok {
			return arr
		}
	}
	return nil
}

func getMap(data map[string]interface{}, key string) map[string]interface{} {
	if val, ok := data[key]; ok {
		if m, ok := val.(map[string]interface{}); ok {
			return m
		}
	}
	return nil
}
