package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ShowPayload transforms show data
func ShowPayload(data map[string]interface{}) models.ShowResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	// Transform episodes if present
	var episodes []interface{}
	if episodesRaw := getArray(moreInfo, "episodes"); episodesRaw != nil {
		for _, e := range episodesRaw {
			if episodeMap, ok := e.(map[string]interface{}); ok {
				episodes = append(episodes, EpisodePayload(episodeMap))
			}
		}
	}

	// Transform seasons if present
	var seasons []interface{}
	if seasonsRaw := getArray(moreInfo, "seasons"); seasonsRaw != nil {
		for _, s := range seasonsRaw {
			if seasonMap, ok := s.(map[string]interface{}); ok {
				seasons = append(seasons, seasonMap)
			}
		}
	}

	return models.ShowResponse{
		ID:          getString(data, "id"),
		Name:        utils.DecodeHTML(getString(data, "title")),
		Subtitle:    utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:  utils.DecodeHTML(getString(data, "header_desc")),
		Type:        getString(data, "type"),
		URL:         getString(data, "perma_url"),
		Image:       utils.CreateImageLinks(getString(data, "image")),
		Language:    getString(moreInfo, "language"),
		Year:        utils.ParseInt(getString(data, "year")),
		PlayCount:   utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:    utils.ParseBool(getString(data, "explicit_content")),
		SquareImage: utils.CreateImageLinks(getString(moreInfo, "square_image")),
		Description: utils.DecodeHTML(getString(moreInfo, "description")),
		LabelID:     getString(moreInfo, "label_id"),
		Label:       utils.DecodeHTML(getString(moreInfo, "label")),
		LabelURL:    getString(moreInfo, "label_url"),
		ShowType:    getString(moreInfo, "show_type"),
		Episodes:    episodes,
		Seasons:     seasons,
	}
}

// EpisodePayload transforms episode data
func EpisodePayload(data map[string]interface{}) models.EpisodeResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.EpisodeResponse{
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
		Duration:      utils.ParseInt(getString(moreInfo, "duration")),
		Description:   utils.DecodeHTML(getString(moreInfo, "description")),
		ShowID:        getString(moreInfo, "show_id"),
		ShowTitle:     utils.DecodeHTML(getString(moreInfo, "show_title")),
		ShowURL:       getString(moreInfo, "show_url"),
		Season:        utils.ParseInt(getString(moreInfo, "season_no")),
		EpisodeNumber: utils.ParseInt(getString(moreInfo, "episode_number")),
		ReleaseDate:   getString(moreInfo, "release_date"),
		SquareImage:   utils.CreateImageLinks(getString(moreInfo, "square_image")),
		Label:         utils.DecodeHTML(getString(moreInfo, "label")),
		LabelID:       getString(moreInfo, "label_id"),
		LabelURL:      getString(moreInfo, "label_url"),
		DownloadURL:   utils.CreateDownloadLinks(getString(moreInfo, "encrypted_media_url")),
	}
}

// EpisodeDetailPayload transforms episode detail data (from list endpoint)
func EpisodeDetailPayload(data map[string]interface{}) models.EpisodeResponse {
	return EpisodePayload(data)
}
