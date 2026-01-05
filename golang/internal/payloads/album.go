package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// AlbumPayload transforms raw album data to API response format
func AlbumPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	// Transform songs if present
	var songs []interface{}
	if songsRaw, ok := data["list"].([]interface{}); ok {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				songs = append(songs, SongPayload(songMap, mini))
			}
		}
	}

	album := models.AlbumResponse{
		ID:                getString(data, "id"),
		Name:              utils.DecodeHTML(getString(data, "title")),
		Subtitle:          utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:        utils.DecodeHTML(getString(data, "header_desc")),
		Type:              getString(data, "type"),
		URL:               getString(data, "perma_url"),
		Image:             utils.CreateImageLinks(getString(data, "image")),
		Language:          getString(data, "language"),
		Year:              utils.ParseInt(getString(data, "year")),
		PlayCount:         utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:          utils.ParseBool(getString(data, "explicit_content")),
		List:              getString(data, "list"),
		ListType:          getString(data, "list_type"),
		ListCount:         utils.ParseInt(getString(data, "list_count")),
		SongCount:         utils.ParseInt(getString(moreInfo, "song_count")),
		PrimaryArtistID:   getString(moreInfo, "primary_artist_id"),
		PrimaryArtistName: utils.DecodeHTML(getString(moreInfo, "primary_artists")),
		PrimaryArtistURL:  getString(moreInfo, "primary_artists_url"),
		ReleaseDate:       getString(moreInfo, "release_date"),
		LabelURL:          getString(moreInfo, "label_url"),
		Songs:             songs,
	}

	return album
}
