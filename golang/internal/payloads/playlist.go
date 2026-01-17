package payloads

import (
	"strconv"
	"strings"
	"time"

	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

func PlaylistPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	var songs []interface{}
	if songsRaw, ok := data["list"].([]interface{}); ok {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				songs = append(songs, SongPayload(songMap, mini))
			}
		}
	}

	var artists []models.ArtistMiniResponse
	if artistsRaw := getArray(moreInfo, "artists"); artistsRaw != nil {
		for _, a := range artistsRaw {
			if artistMap, ok := a.(map[string]interface{}); ok {
				artists = append(artists, transformArtistMini(artistMap))
			}
		}
		artists = dedupArtists(artists)
	}

	var lastUpdated string
	if lu := getString(moreInfo, "last_updated"); lu != "" {
		if timestamp, err := strconv.ParseInt(lu, 10, 64); err == nil {
			lastUpdated = time.Unix(timestamp, 0).UTC().Format(time.RFC3339)
		}
	}

	fanCountStr := getString(moreInfo, "fan_count")
	fanCountStr = strings.ReplaceAll(fanCountStr, ",", "")
	fanCount := utils.ParseInt(fanCountStr)

	var subtitleDesc []string
	if sd := getArray(moreInfo, "subtitle_desc"); sd != nil {
		for _, s := range sd {
			if str, ok := s.(string); ok {
				subtitleDesc = append(subtitleDesc, str)
			}
		}
	}

	var modulesResponse *models.PlaylistModulesResponse
	if modulesRaw := getMap(data, "modules"); modulesRaw != nil {
		modulesResponse = playlistModulesPayload(modulesRaw)
	}

	year := utils.ParseInt(getString(data, "year"))
	playCount := utils.ParseInt(getStringOrInt(data, "play_count"))
	listCount := utils.ParseInt(getString(data, "list_count"))
	followerCount := utils.ParseInt(getStringOrInt(moreInfo, "follower_count"))
	share := utils.ParseInt(getStringOrInt(moreInfo, "share"))
	videoCount := utils.ParseInt(getStringOrInt(moreInfo, "video_count"))

	playlist := models.PlaylistResponse{
		ID:             getString(data, "id"),
		Name:           utils.DecodeHTML(getString(data, "title")),
		Subtitle:       utils.DecodeHTML(getString(data, "subtitle")),
		Type:           getString(data, "type"),
		HeaderDesc:     utils.DecodeHTML(getString(data, "header_desc")),
		URL:            getString(data, "perma_url"),
		Image:          getString(data, "image"),
		Language:       getString(data, "language"),
		Explicit:       utils.ParseBool(getString(data, "explicit_content")),
		ListType:       getString(data, "list_type"),
		UserID:         getString(moreInfo, "uid"),
		IsDolbyContent: getBool(moreInfo, "is_dolby_content"),
		LastUpdated:    lastUpdated,
		Username:       getString(moreInfo, "username"),
		Firstname:      getString(moreInfo, "firstname"),
		Lastname:       getString(moreInfo, "lastname"),
		Artists:        artists,
		Songs:          songs,
		SubtitleDesc:   subtitleDesc,
		Modules:        modulesResponse,
	}

	if year > 0 {
		playlist.Year = year
	}
	if playCount > 0 {
		playlist.PlayCount = playCount
	}
	if listCount > 0 {
		playlist.ListCount = listCount
	}
	if followerCount > 0 {
		playlist.FollowerCount = followerCount
	}
	if fanCount > 0 {
		playlist.FanCount = fanCount
	}
	if share > 0 {
		playlist.Share = share
	}
	if videoCount > 0 {
		playlist.VideoCount = videoCount
	}

	return playlist
}

func playlistModulesPayload(data map[string]interface{}) *models.PlaylistModulesResponse {
	modules := &models.PlaylistModulesResponse{}

	if r := getMap(data, "relatedPlaylist"); r != nil {
		sourceParams := getMap(r, "source_params")
		if sourceParams == nil {
			sourceParams = map[string]interface{}{}
		}
		modules.RelatedPlaylist = &models.PlaylistModuleInfo{
			Title:    getString(r, "title"),
			Subtitle: getString(r, "subtitle"),
			Position: getInt(r, "position"),
			Source:   "/playlist/recommend",
			Params: map[string]string{
				"id": getString(sourceParams, "listid"),
			},
		}
	}

	if c := getMap(data, "currentlyTrendingPlaylists"); c != nil {
		sourceParams := getMap(c, "source_params")
		if sourceParams == nil {
			sourceParams = map[string]interface{}{}
		}
		modules.CurrentlyTrendingPlaylists = &models.PlaylistModuleInfo{
			Title:    getString(c, "title"),
			Subtitle: getString(c, "subtitle"),
			Position: getInt(c, "position"),
			Source:   "/get/trending",
			Params: map[string]string{
				"type": getString(sourceParams, "entity_type"),
				"lang": getString(sourceParams, "entity_language"),
			},
		}
	}

	if a := getMap(data, "artists"); a != nil {
		modules.Artists = &models.PlaylistModuleInfo{
			Title:    getString(a, "title"),
			Subtitle: getString(a, "subtitle"),
			Position: getInt(a, "position"),
			Source:   getString(a, "source"),
		}
	}

	return modules
}

func transformArtistMini(data map[string]interface{}) models.ArtistMiniResponse {
	url := getString(data, "perma_url")
	if url == "" {
		url = getString(data, "url")
	}

	return models.ArtistMiniResponse{
		ID:    getString(data, "id"),
		Name:  utils.DecodeHTML(getString(data, "name")),
		Role:  utils.Capitalize(getString(data, "role")),
		Image: utils.CreateImageLinks(getString(data, "image")),
		Type:  getString(data, "type"),
		URL:   url,
	}
}

func dedupArtists(artists []models.ArtistMiniResponse) []models.ArtistMiniResponse {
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
