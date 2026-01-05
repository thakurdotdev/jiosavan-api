package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ModulesPayload transforms modules/launch data
func ModulesPayload(data map[string]interface{}, mini bool) models.ModulesResponse {
	result := models.ModulesResponse{}

	// Transform new_trending
	if arr := getArray(data, "new_trending"); arr != nil {
		result.NewTrending = transformModuleItems(arr, mini)
	}

	// Transform top_playlists
	if arr := getArray(data, "top_playlists"); arr != nil {
		result.TopPlaylists = transformModuleItems(arr, mini)
	}

	// Transform new_albums
	if arr := getArray(data, "new_albums"); arr != nil {
		result.NewAlbums = transformModuleItems(arr, mini)
	}

	// Transform charts
	if arr := getArray(data, "charts"); arr != nil {
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, ChartPayload(m))
			}
		}
		result.Charts = items
	}

	// Transform radio
	if arr := getArray(data, "radio"); arr != nil {
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, RadioPayload(m))
			}
		}
		result.Radio = items
	}

	// Transform artist_recos
	if arr := getArray(data, "artist_recos"); arr != nil {
		result.ArtistRecos = transformModuleItems(arr, mini)
	}

	// Transform city_mod
	if arr := getArray(data, "city_mod"); arr != nil {
		result.CityMod = transformModuleItems(arr, mini)
	}

	// Transform tag_mixes
	if arr := getArray(data, "tag_mixes"); arr != nil {
		result.TagMixes = transformModuleItems(arr, mini)
	}

	// Transform top_shows
	if arr := getArray(data, "top_shows"); arr != nil {
		result.TopShows = transformModuleItems(arr, mini)
	}

	// Transform discover
	if arr := getArray(data, "discover"); arr != nil {
		result.Discover = transformModuleItems(arr, mini)
	}

	// Transform promo vx data
	if arr := getArray(data, "promo_vx_data_116"); arr != nil {
		result.PromoVxData = transformModuleItems(arr, mini)
	}

	// Add modules metadata
	result.Modules = data["modules"]

	return result
}

func transformModuleItems(arr []interface{}, mini bool) []interface{} {
	items := make([]interface{}, 0)

	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			entityType := getString(m, "type")

			if mini {
				items = append(items, MiniPayload(m))
			} else {
				switch entityType {
				case "song":
					items = append(items, SongPayload(m, false))
				case "album":
					items = append(items, AlbumPayload(m, false))
				case "playlist":
					items = append(items, PlaylistPayload(m, false))
				default:
					items = append(items, map[string]interface{}{
						"id":       getString(m, "id"),
						"name":     utils.DecodeHTML(getString(m, "title")),
						"subtitle": utils.DecodeHTML(getString(m, "subtitle")),
						"type":     entityType,
						"image":    utils.CreateImageLinks(getString(m, "image")),
						"url":      getString(m, "perma_url"),
						"explicit": utils.ParseBool(getString(m, "explicit_content")),
					})
				}
			}
		}
	}

	return items
}
