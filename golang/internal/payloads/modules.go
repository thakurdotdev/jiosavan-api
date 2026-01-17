package payloads

import (
	"sort"
	"strings"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

func ModulesPayload(data map[string]interface{}, mini bool) map[string]interface{} {
	result := make(map[string]interface{})
	modules := getMap(data, "modules")
	if modules == nil {
		modules = map[string]interface{}{}
	}

	if arr := getArray(data, "new_trending"); arr != nil {
		mod := getMap(modules, "new_trending")
		result["trending"] = createModule(mod, "/get/trending", transformTrendingItems(arr, mini))
	}

	if arr := getArray(data, "charts"); arr != nil {
		mod := getMap(modules, "charts")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, chartPayloadForModules(m))
			}
		}
		result["charts"] = createModule(mod, "/get/charts", items)
	}

	if arr := getArray(data, "new_albums"); arr != nil {
		mod := getMap(modules, "new_albums")
		items := transformModuleItemsByType(arr, mini)
		result["albums"] = createModule(mod, "/get/albums", items)
	}

	if arr := getArray(data, "top_playlists"); arr != nil {
		mod := getMap(modules, "top_playlists")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, PlaylistPayload(m, mini))
			}
		}
		result["playlists"] = createModule(mod, "/get/featured-playlists", items)
	}

	if arr := getArray(data, "radio"); arr != nil {
		mod := getMap(modules, "radio")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, radioPayloadForModules(m))
			}
		}
		result["radio"] = createModule(mod, "/get/featured-stations", items)
	}

	if arr := getArray(data, "artist_recos"); arr != nil {
		mod := getMap(modules, "artist_recos")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				if mini {
					items = append(items, MiniPayload(m))
				} else {
					items = append(items, artistRecoPayload(m))
				}
			}
		}
		result["artist_recos"] = createModule(mod, "artist_recos|artistRecos", items)
	}

	if arr := getArray(data, "browse_discover"); arr != nil {
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				if mini {
					items = append(items, MiniPayload(m))
				} else {
					items = append(items, discoverPayload(m))
				}
			}
		}
		result["discover"] = map[string]interface{}{
			"title":    "",
			"subtitle": "",
			"position": 0,
			"source":   "discover",
			"data":     items,
		}
	}

	if arr := getArray(data, "city_mod"); arr != nil {
		mod := getMap(modules, "city_mod")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				if mini {
					items = append(items, MiniPayload(m))
				} else {
					items = append(items, cityModPayload(m))
				}
			}
		}
		result["city_mod"] = createModule(mod, "city_mod|cityMod", items)
	}

	if arr := getArray(data, "tag_mixes"); arr != nil {
		mod := getMap(modules, "tag_mixes")
		items := make([]interface{}, 0)
		for _, item := range arr {
			if m, ok := item.(map[string]interface{}); ok {
				if mini {
					items = append(items, MiniPayload(m))
				} else {
					items = append(items, tagMixPayload(m))
				}
			}
		}
		result["mixes"] = createModule(mod, "mixes", items)
	}

	promoKeys := extractPromoKeys(data)
	for i, key := range promoKeys {
		if arr := getArray(data, key); arr != nil {
			mod := getMap(modules, key)
			items := make([]interface{}, 0)
			for _, item := range arr {
				if m, ok := item.(map[string]interface{}); ok {
					if mini {
						items = append(items, MiniPayload(m))
					} else {
						items = append(items, promoPayload(m))
					}
				}
			}
			promoKey := "promo" + string(rune('0'+i))
			result[promoKey] = createModuleWithFeaturedText(mod, promoKey, items)
		}
	}

	if gc := getMap(data, "global_config"); gc != nil {
		result["global_config"] = map[string]interface{}{
			"random_songs_listid":     gc["random_songs_listid"],
			"weekly_top_songs_listid": gc["weekly_top_songs_listid"],
		}
	}

	return result
}

func extractPromoKeys(data map[string]interface{}) []string {
	keys := make([]string, 0)
	for key := range data {
		if strings.Contains(key, "promo") {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

func createModule(mod map[string]interface{}, source string, data []interface{}) map[string]interface{} {
	if mod == nil {
		mod = map[string]interface{}{}
	}
	return map[string]interface{}{
		"title":         utils.DecodeHTML(getString(mod, "title")),
		"subtitle":      utils.DecodeHTML(getString(mod, "subtitle")),
		"position":      getInt(mod, "position"),
		"source":        source,
		"featured_text": utils.DecodeHTML(getString(mod, "featured_text")),
		"data":          data,
	}
}

func createModuleWithFeaturedText(mod map[string]interface{}, source string, data []interface{}) map[string]interface{} {
	if mod == nil {
		mod = map[string]interface{}{}
	}
	return map[string]interface{}{
		"title":         utils.DecodeHTML(getString(mod, "title")),
		"subtitle":      utils.DecodeHTML(getString(mod, "subtitle")),
		"position":      getInt(mod, "position"),
		"source":        source,
		"featured_text": utils.DecodeHTML(getString(mod, "featured_text")),
		"data":          data,
	}
}

func getInt(data map[string]interface{}, key string) int {
	if val, ok := data[key]; ok {
		switch v := val.(type) {
		case float64:
			return int(v)
		case int:
			return v
		}
	}
	return 0
}

func transformTrendingItems(arr []interface{}, mini bool) []interface{} {
	items := make([]interface{}, 0)
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			if mini {
				items = append(items, MiniPayload(m))
			} else {
				entityType := getString(m, "type")
				switch entityType {
				case "song":
					items = append(items, SongPayload(m, false))
				case "album":
					items = append(items, AlbumPayload(m, false))
				case "playlist":
					items = append(items, PlaylistPayload(m, false))
				default:
					items = append(items, MiniPayload(m))
				}
			}
		}
	}
	return items
}

func transformModuleItemsByType(arr []interface{}, mini bool) []interface{} {
	items := make([]interface{}, 0)
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			if mini {
				items = append(items, MiniPayload(m))
			} else {
				entityType := getString(m, "type")
				switch entityType {
				case "song":
					items = append(items, SongPayload(m, false))
				case "album":
					items = append(items, AlbumPayload(m, false))
				case "playlist":
					items = append(items, PlaylistPayload(m, false))
				default:
					items = append(items, AlbumPayload(m, false))
				}
			}
		}
	}
	return items
}

func chartPayloadForModules(data map[string]interface{}) models.ChartResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	count := 0
	if c := getString(data, "count"); c != "" {
		count = utils.ParseInt(c)
	} else {
		count = utils.ParseInt(getStringOrInt(moreInfo, "song_count"))
	}

	return models.ChartResponse{
		ID:        getString(data, "id"),
		Name:      utils.DecodeHTML(getString(data, "title")),
		Listname:  getString(data, "listname"),
		Subtitle:  utils.DecodeHTML(getString(data, "subtitle")),
		Type:      getString(data, "type"),
		URL:       getString(data, "perma_url"),
		Explicit:  utils.ParseBool(getString(data, "explicit_content")),
		Image:     utils.CreateImageLinks(getString(data, "image")),
		FirstName: utils.DecodeHTML(getString(moreInfo, "firstname")),
		Language:  getString(data, "language"),
		Count:     count,
	}
}

func radioPayloadForModules(data map[string]interface{}) models.RadioResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.RadioResponse{
		ID:                  getString(data, "id"),
		Name:                utils.DecodeHTML(getString(data, "title")),
		Subtitle:            utils.DecodeHTML(getString(data, "subtitle")),
		Type:                getString(data, "type"),
		URL:                 getString(data, "perma_url"),
		Explicit:            utils.ParseBool(getString(data, "explicit_content")),
		Image:               utils.CreateImageLinks(getString(data, "image")),
		FeaturedStationType: getString(moreInfo, "featured_station_type"),
		Language:            getString(moreInfo, "language"),
		StationDisplayText:  getString(moreInfo, "station_display_text"),
		Color:               getString(moreInfo, "color"),
		Description:         getString(moreInfo, "description"),
		Query:               getString(moreInfo, "query"),
	}
}

func artistRecoPayload(data map[string]interface{}) models.ArtistRecoResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.ArtistRecoResponse{
		ID:                  getString(data, "id"),
		Name:                utils.DecodeHTML(getString(data, "title")),
		Subtitle:            utils.DecodeHTML(getString(data, "subtitle")),
		Type:                getString(data, "type"),
		URL:                 getString(data, "perma_url"),
		Image:               utils.CreateImageLinks(getString(data, "image")),
		Explicit:            utils.ParseBool(getString(data, "explicit_content")),
		Query:               getString(moreInfo, "query"),
		FeaturedStationType: getString(moreInfo, "featured_station_type"),
		StationDisplayText:  utils.DecodeHTML(getString(moreInfo, "station_display_text")),
	}
}

func discoverPayload(data map[string]interface{}) models.DiscoverResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	var tags map[string][]string
	if tagsRaw := moreInfo["tags"]; tagsRaw != nil {
		if tagsBytes, err := json.Marshal(tagsRaw); err == nil {
			json.Unmarshal(tagsBytes, &tags)
		}
	}

	return models.DiscoverResponse{
		ID:             getString(data, "id"),
		Name:           utils.DecodeHTML(getString(data, "title")),
		Subtitle:       utils.DecodeHTML(getString(data, "subtitle")),
		Type:           getString(data, "type"),
		URL:            getString(data, "perma_url"),
		Explicit:       utils.ParseBool(getString(data, "explicit_content")),
		Image:          getString(data, "image"),
		Badge:          getString(moreInfo, "badge"),
		IsFeatured:     utils.ParseBool(getString(moreInfo, "is_featured")),
		SubType:        getString(moreInfo, "sub_type"),
		Tags:           tags,
		VideoThumbnail: getString(moreInfo, "video_thumbnail"),
		VideoURL:       getString(moreInfo, "video_url"),
	}
}

func cityModPayload(data map[string]interface{}) models.CityModResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.CityModResponse{
		ID:                  getString(data, "id"),
		Name:                utils.DecodeHTML(getString(data, "title")),
		Subtitle:            utils.DecodeHTML(getString(data, "subtitle")),
		Type:                getString(data, "type"),
		URL:                 getString(data, "perma_url"),
		Image:               utils.CreateImageLinks(getString(data, "image")),
		Explicit:            utils.ParseBool(getString(data, "explicit_content")),
		Query:               getString(moreInfo, "query"),
		AlbumID:             getString(moreInfo, "album_id"),
		FeaturedStationType: getString(moreInfo, "featured_station_type"),
	}
}

func tagMixPayload(data map[string]interface{}) models.TagMixResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.TagMixResponse{
		ID:        getString(data, "id"),
		Name:      utils.DecodeHTML(getString(data, "title")),
		Subtitle:  utils.DecodeHTML(getString(data, "subtitle")),
		Type:      getString(data, "type"),
		URL:       getString(data, "perma_url"),
		Explicit:  utils.ParseBool(getString(data, "explicit_content")),
		Image:     utils.CreateImageLinks(getString(data, "image")),
		FirstName: getString(moreInfo, "firstname"),
		LastName:  getString(moreInfo, "lastname"),
		Language:  getString(data, "language"),
		List:      getString(data, "list"),
		ListCount: utils.ParseInt(getString(data, "list_count")),
		ListType:  getString(data, "list_type"),
		PlayCount: utils.ParseInt(getStringOrInt(data, "play_count")),
		Year:      utils.ParseInt(getString(data, "year")),
	}
}

func promoPayload(data map[string]interface{}) models.PromoResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	image := getString(moreInfo, "square_image")
	if image == "" {
		image = getString(data, "image")
	}

	return models.PromoResponse{
		ID:                getString(data, "id"),
		Name:              utils.DecodeHTML(getString(data, "title")),
		Subtitle:          utils.DecodeHTML(getString(data, "subtitle")),
		Type:              getString(data, "type"),
		URL:               getString(data, "perma_url"),
		Explicit:          utils.ParseBool(getString(data, "explicit_content")),
		Image:             utils.CreateImageLinks(image),
		EditorialLanguage: getString(moreInfo, "editorial_language"),
		Language:          getString(data, "language"),
		ListCount:         utils.ParseInt(getString(data, "list_count")),
		ListType:          getString(data, "list_type"),
		List:              getString(data, "list"),
		PlayCount:         utils.ParseInt(getStringOrInt(data, "play_count")),
		ReleaseYear:       utils.ParseInt(getStringOrInt(moreInfo, "release_year")),
		Year:              utils.ParseInt(getString(data, "year")),
	}
}
