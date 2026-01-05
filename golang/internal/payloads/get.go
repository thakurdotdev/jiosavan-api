package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// TrendingPayload transforms trending data
func TrendingPayload(data []map[string]interface{}, mini bool) []interface{} {
	result := make([]interface{}, 0)

	for _, item := range data {
		if mini {
			result = append(result, MiniPayload(item))
		} else {
			entityType := getString(item, "type")
			switch entityType {
			case "song":
				result = append(result, SongPayload(item, false))
			case "album":
				result = append(result, AlbumPayload(item, false))
			case "playlist":
				result = append(result, PlaylistPayload(item, false))
			default:
				result = append(result, MiniPayload(item))
			}
		}
	}

	return result
}

// ChartPayload transforms chart data
func ChartPayload(data map[string]interface{}) interface{} {
	return map[string]interface{}{
		"id":       getString(data, "id"),
		"name":     utils.DecodeHTML(getString(data, "title")),
		"subtitle": utils.DecodeHTML(getString(data, "subtitle")),
		"type":     getString(data, "type"),
		"image":    utils.CreateImageLinks(getString(data, "image")),
		"url":      getString(data, "perma_url"),
		"explicit": utils.ParseBool(getString(data, "explicit_content")),
		"language": getString(data, "language"),
	}
}

// FeaturedPlaylistsPayload transforms featured playlists data
func FeaturedPlaylistsPayload(data map[string]interface{}, mini bool) interface{} {
	playlists := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				playlists = append(playlists, PlaylistPayload(m, mini))
			}
		}
	}

	return map[string]interface{}{
		"last_page": getBool(data, "last_page"),
		"playlists": playlists,
	}
}

// TopAlbumsPayload transforms top albums data
func TopAlbumsPayload(data map[string]interface{}, mini bool) interface{} {
	albums := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				albums = append(albums, AlbumPayload(m, mini))
			}
		}
	}

	return map[string]interface{}{
		"last_page": getBool(data, "last_page"),
		"albums":    albums,
	}
}

// TopArtistsPayload transforms top artists data
func TopArtistsPayload(data map[string]interface{}) interface{} {
	artists := make([]interface{}, 0)

	if topArtists := getArray(data, "top_artists"); topArtists != nil {
		for _, item := range topArtists {
			if m, ok := item.(map[string]interface{}); ok {
				artists = append(artists, map[string]interface{}{
					"id":             getString(m, "artistid"),
					"name":           utils.DecodeHTML(getString(m, "name")),
					"image":          utils.CreateImageLinks(getString(m, "image")),
					"type":           "artist",
					"url":            getString(m, "perma_url"),
					"follower_count": utils.ParseInt(getStringOrInt(m, "follower_count")),
				})
			}
		}
	}

	return artists
}

// TopShowsPayload transforms top shows data
func TopShowsPayload(data map[string]interface{}) interface{} {
	shows := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				shows = append(shows, MiniPayload(m))
			}
		}
	}

	return map[string]interface{}{
		"last_page": getBool(data, "last_page"),
		"shows":     shows,
	}
}

// RadioPayload transforms radio station data
func RadioPayload(data map[string]interface{}) interface{} {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":       getString(data, "id"),
		"name":     utils.DecodeHTML(getString(data, "title")),
		"subtitle": utils.DecodeHTML(getString(data, "subtitle")),
		"type":     getString(data, "type"),
		"image":    utils.CreateImageLinks(getString(data, "image")),
		"url":      getString(data, "perma_url"),
		"explicit": utils.ParseBool(getString(data, "explicit_content")),
		"color":    getString(moreInfo, "color"),
	}
}

// MixPayload transforms mix details data
func MixPayload(data map[string]interface{}, mini bool) models.MixResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	// Transform songs if present
	var songs []interface{}
	if songsRaw := getArray(data, "list"); songsRaw != nil {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				songs = append(songs, SongPayload(songMap, mini))
			}
		}
	}

	return models.MixResponse{
		ID:            getString(data, "id"),
		Name:          utils.DecodeHTML(getString(data, "title")),
		Subtitle:      utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:    utils.DecodeHTML(getString(data, "header_desc")),
		Type:          getString(data, "type"),
		URL:           getString(data, "perma_url"),
		Image:         utils.CreateImageLinks(getString(data, "image")),
		Language:      getString(moreInfo, "language"),
		Year:          utils.ParseInt(getString(data, "year")),
		PlayCount:     utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:      utils.ParseBool(getString(data, "explicit_content")),
		ListCount:     utils.ParseInt(getString(data, "list_count")),
		ListType:      getString(data, "list_type"),
		SongCount:     utils.ParseInt(getStringOrInt(moreInfo, "song_count")),
		FanCount:      utils.ParseInt(getStringOrInt(moreInfo, "fan_count")),
		FollowerCount: utils.ParseInt(getStringOrInt(moreInfo, "follower_count")),
		Songs:         songs,
	}
}

// LabelPayload transforms label details data
func LabelPayload(data map[string]interface{}, mini bool) models.LabelResponse {
	// Transform top songs if present
	var topSongs []interface{}
	if songsRaw := getArray(data, "topSongs"); songsRaw != nil {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				topSongs = append(topSongs, SongPayload(songMap, mini))
			}
		}
	}

	// Transform top albums if present
	var topAlbums []interface{}
	if albumsRaw := getArray(data, "topAlbums"); albumsRaw != nil {
		for _, a := range albumsRaw {
			if albumMap, ok := a.(map[string]interface{}); ok {
				topAlbums = append(topAlbums, AlbumPayload(albumMap, mini))
			}
		}
	}

	return models.LabelResponse{
		LabelID:   getString(data, "labelId"),
		Name:      utils.DecodeHTML(getString(data, "name")),
		Image:     utils.CreateImageLinks(getString(data, "image")),
		TopSongs:  topSongs,
		TopAlbums: topAlbums,
		URLs:      data["urls"],
	}
}

// MegaMenuPayload transforms mega menu data
func MegaMenuPayload(data map[string]interface{}) interface{} {
	result := make(map[string]interface{})

	for key, value := range data {
		if arr, ok := value.([]interface{}); ok {
			items := make([]interface{}, 0)
			for _, item := range arr {
				if m, ok := item.(map[string]interface{}); ok {
					items = append(items, map[string]interface{}{
						"id":    getString(m, "id"),
						"name":  utils.DecodeHTML(getString(m, "title")),
						"type":  getString(m, "type"),
						"image": utils.CreateImageLinks(getString(m, "image")),
						"url":   getString(m, "perma_url"),
					})
				}
			}
			result[key] = items
		}
	}

	return result
}
