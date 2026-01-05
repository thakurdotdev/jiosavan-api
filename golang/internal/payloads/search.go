package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// AllSearchPayload transforms all search results
func AllSearchPayload(data map[string]interface{}) models.SearchAllResponse {
	result := models.SearchAllResponse{}

	if albums := getMap(data, "albums"); albums != nil {
		result.Albums = transformSearchSection(albums, false)
	}
	if songs := getMap(data, "songs"); songs != nil {
		result.Songs = transformSearchSection(songs, true)
	}
	if playlists := getMap(data, "playlists"); playlists != nil {
		result.Playlists = transformSearchSection(playlists, false)
	}
	if artists := getMap(data, "artists"); artists != nil {
		result.Artists = transformSearchSection(artists, false)
	}
	if topQuery := getMap(data, "topquery"); topQuery != nil {
		result.TopQuery = transformSearchSection(topQuery, false)
	}
	if shows := getMap(data, "shows"); shows != nil {
		result.Shows = transformSearchSection(shows, false)
	}

	return result
}

func transformSearchSection(data map[string]interface{}, isSong bool) *models.SearchResultSection {
	results := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				if isSong {
					results = append(results, SongSearchPayload(m))
				} else {
					results = append(results, MiniPayload(m))
				}
			}
		}
	}

	return &models.SearchResultSection{
		Position: utils.ParseInt(getStringOrInt(data, "position")),
		Results:  results,
	}
}

// SongSearchPayload transforms song search results
func SongSearchPayload(data map[string]interface{}) interface{} {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":              getString(data, "id"),
		"name":            utils.DecodeHTML(getString(data, "title")),
		"subtitle":        utils.DecodeHTML(getString(data, "subtitle")),
		"type":            getString(data, "type"),
		"url":             getString(data, "perma_url"),
		"image":           utils.CreateImageLinks(getString(data, "image")),
		"language":        getString(moreInfo, "language"),
		"description":     utils.DecodeHTML(getString(data, "description")),
		"primary_artists": moreInfo["primary_artists"],
		"singers":         moreInfo["singers"],
		"album":           utils.DecodeHTML(getString(moreInfo, "album")),
		"album_id":        getString(moreInfo, "album_id"),
		"album_url":       getString(moreInfo, "album_url"),
	}
}

// AlbumSearchPayload transforms album search results
func AlbumSearchPayload(data map[string]interface{}) models.SearchXResponse {
	results := make([]interface{}, 0)

	if resultsArr := getArray(data, "results"); resultsArr != nil {
		for _, item := range resultsArr {
			if m, ok := item.(map[string]interface{}); ok {
				moreInfo := getMap(m, "more_info")
				if moreInfo == nil {
					moreInfo = map[string]interface{}{}
				}

				results = append(results, map[string]interface{}{
					"id":          getString(m, "id"),
					"name":        utils.DecodeHTML(getString(m, "title")),
					"subtitle":    utils.DecodeHTML(getString(m, "subtitle")),
					"type":        getString(m, "type"),
					"url":         getString(m, "perma_url"),
					"image":       utils.CreateImageLinks(getString(m, "image")),
					"language":    getString(moreInfo, "language"),
					"description": utils.DecodeHTML(getString(m, "description")),
					"year":        getString(moreInfo, "year"),
					"song_count":  getString(moreInfo, "song_count"),
					"artist":      moreInfo["music"],
					"music":       moreInfo["music"],
				})
			}
		}
	}

	return models.SearchXResponse{
		Total:   utils.ParseInt(getStringOrInt(data, "total")),
		Start:   utils.ParseInt(getStringOrInt(data, "start")),
		Results: results,
	}
}

// TopSearchesPayload transforms top search results
func TopSearchesPayload(data map[string]interface{}) models.TopSearchResult {
	return models.TopSearchResult{
		ID:       getString(data, "id"),
		Name:     utils.DecodeHTML(getString(data, "title")),
		Subtitle: utils.DecodeHTML(getString(data, "subtitle")),
		Type:     getString(data, "type"),
		Image:    utils.CreateImageLinks(getString(data, "image")),
		URL:      getString(data, "perma_url"),
		Explicit: utils.ParseBool(getString(data, "explicit_content")),
	}
}

// PlaylistSearchPayload transforms playlist search results
func PlaylistSearchPayload(data map[string]interface{}) models.SearchXResponse {
	results := make([]interface{}, 0)

	if resultsArr := getArray(data, "results"); resultsArr != nil {
		for _, item := range resultsArr {
			if m, ok := item.(map[string]interface{}); ok {
				results = append(results, MiniPayload(m))
			}
		}
	}

	return models.SearchXResponse{
		Total:   utils.ParseInt(getStringOrInt(data, "total")),
		Start:   utils.ParseInt(getStringOrInt(data, "start")),
		Results: results,
	}
}

// ArtistSearchPayload transforms artist search results
func ArtistSearchPayload(data map[string]interface{}) models.SearchXResponse {
	results := make([]interface{}, 0)

	if resultsArr := getArray(data, "results"); resultsArr != nil {
		for _, item := range resultsArr {
			if m, ok := item.(map[string]interface{}); ok {
				results = append(results, map[string]interface{}{
					"id":          getString(m, "id"),
					"name":        utils.DecodeHTML(getString(m, "title")),
					"image":       utils.CreateImageLinks(getString(m, "image")),
					"type":        getString(m, "type"),
					"url":         getString(m, "perma_url"),
					"description": utils.DecodeHTML(getString(m, "description")),
					"position":    utils.ParseInt(getStringOrInt(m, "position")),
				})
			}
		}
	}

	return models.SearchXResponse{
		Total:   utils.ParseInt(getStringOrInt(data, "total")),
		Start:   utils.ParseInt(getStringOrInt(data, "start")),
		Results: results,
	}
}
