package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// PlaylistPayload transforms raw playlist data to API response format
func PlaylistPayload(data map[string]interface{}, mini bool) interface{} {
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

	playlist := models.PlaylistResponse{
		ID:            getString(data, "id"),
		Name:          utils.DecodeHTML(getString(data, "title")),
		Subtitle:      utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:    utils.DecodeHTML(getString(data, "header_desc")),
		Type:          getString(data, "type"),
		URL:           getString(data, "perma_url"),
		Image:         utils.CreateImageLinks(getString(data, "image")),
		Language:      getString(data, "language"),
		Year:          utils.ParseInt(getString(data, "year")),
		PlayCount:     utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:      utils.ParseBool(getString(data, "explicit_content")),
		ListCount:     utils.ParseInt(getString(data, "list_count")),
		ListType:      getString(data, "list_type"),
		UserID:        getString(moreInfo, "uid"),
		IsMovie:       getBool(moreInfo, "is_movie"),
		LastUpdated:   getString(moreInfo, "last_updated"),
		Username:      getString(moreInfo, "username"),
		Firstname:     getString(moreInfo, "firstname"),
		Lastname:      getString(moreInfo, "lastname"),
		Followercount: utils.ParseInt(getStringOrInt(moreInfo, "follower_count")),
		UID:           getString(moreInfo, "uid"),
		SongCount:     utils.ParseInt(getStringOrInt(moreInfo, "song_count")),
		FanCount:      utils.ParseInt(getStringOrInt(moreInfo, "fan_count")),
		Shares:        utils.ParseInt(getStringOrInt(moreInfo, "share")),
		Artists:       moreInfo["artists"],
		Songs:         songs,
	}

	return playlist
}
