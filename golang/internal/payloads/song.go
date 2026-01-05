package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// SongPayload transforms raw song data to API response format
func SongPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

	moreInfo, _ := data["more_info"].(map[string]interface{})
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	artistMap := ArtistMapPayload(moreInfo["artistMap"])

	song := models.SongResponse{
		ID:               getString(data, "id"),
		Name:             utils.DecodeHTML(getString(data, "title")),
		Subtitle:         utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:       utils.DecodeHTML(getString(data, "header_desc")),
		Type:             getString(data, "type"),
		URL:              getString(data, "perma_url"),
		Image:            utils.CreateImageLinks(getString(data, "image")),
		Language:         getString(data, "language"),
		Year:             utils.ParseInt(getString(data, "year")),
		PlayCount:        utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:         utils.ParseBool(getString(data, "explicit_content")),
		List:             getString(data, "list"),
		ListType:         getString(data, "list_type"),
		ListCount:        utils.ParseInt(getString(data, "list_count")),
		Music:            utils.DecodeHTML(getString(moreInfo, "music")),
		Song:             getString(moreInfo, "song"),
		Album:            utils.DecodeHTML(getString(moreInfo, "album")),
		AlbumID:          getString(moreInfo, "album_id"),
		AlbumURL:         getString(moreInfo, "album_url"),
		Label:            utils.DecodeHTML(getString(moreInfo, "label")),
		LabelURL:         getString(moreInfo, "label_url"),
		Origin:           getString(moreInfo, "origin"),
		IsDolbyContent:   getBool(moreInfo, "is_dolby_content"),
		Is320Kbps:        utils.ParseBool(getString(moreInfo, "320kbps")),
		DownloadURL:      utils.CreateDownloadLinks(getString(moreInfo, "encrypted_media_url")),
		Duration:         utils.ParseInt(getString(moreInfo, "duration")),
		Rights:           moreInfo["rights"],
		HasLyrics:        utils.ParseBool(getString(moreInfo, "has_lyrics")),
		LyricsID:         getString(moreInfo, "lyrics_id"),
		LyricsSnippet:    getString(moreInfo, "lyrics_snippet"),
		Starred:          utils.ParseBool(getString(moreInfo, "starred")),
		ReleaseDate:      getString(moreInfo, "release_date"),
		TrillerAvailable: getBool(moreInfo, "triller_available"),
		CopyrightText:    getString(moreInfo, "copyright_text"),
		ArtistMap:        artistMap,
		Vcode:            getString(moreInfo, "vcode"),
		Vlink:            getString(moreInfo, "vlink"),
	}

	return song
}

// SongObjPayload transforms songs object with modules
func SongObjPayload(data map[string]interface{}, mini bool) models.SongObjResponse {
	songsRaw, _ := data["songs"].([]interface{})
	songs := make([]interface{}, 0)

	for _, s := range songsRaw {
		if songMap, ok := s.(map[string]interface{}); ok {
			songs = append(songs, SongPayload(songMap, mini))
		}
	}

	var modules interface{}
	if modulesRaw, ok := data["modules"].(map[string]interface{}); ok && modulesRaw != nil {
		modules = SongModulesPayload(modulesRaw)
	}

	return models.SongObjResponse{
		Songs:   songs,
		Modules: modules,
	}
}

// SongModulesPayload transforms song modules
func SongModulesPayload(data map[string]interface{}) *models.SongModulesResponse {
	modules := &models.SongModulesResponse{}

	if reco, ok := data["reco"].(map[string]interface{}); ok {
		sourceParams, _ := reco["source_params"].(map[string]interface{})
		modules.Recommend = &models.ModuleInfo{
			Title:    getString(reco, "title"),
			Subtitle: getString(reco, "subtitle"),
			Position: utils.ParseInt(getStringOrInt(reco, "position")),
			Source:   "/song/recommend",
			Params: map[string]string{
				"id":   getString(sourceParams, "pid"),
				"lang": getString(sourceParams, "language"),
			},
		}
	}

	if ct, ok := data["currentlyTrending"].(map[string]interface{}); ok {
		sourceParams, _ := ct["source_params"].(map[string]interface{})
		modules.CurrentlyTrending = &models.ModuleInfo{
			Title:    getString(ct, "title"),
			Subtitle: getString(ct, "subtitle"),
			Position: utils.ParseInt(getStringOrInt(ct, "position")),
			Source:   "/get/trending",
			Params: map[string]string{
				"type": getString(sourceParams, "entity_type"),
				"lang": getString(sourceParams, "entity_language"),
			},
		}
	}

	if sa, ok := data["songsBysameArtists"].(map[string]interface{}); ok {
		sourceParams, _ := sa["source_params"].(map[string]interface{})
		modules.SongsBySameArtists = &models.ModuleInfo{
			Title:    getString(sa, "title"),
			Subtitle: getString(sa, "subtitle"),
			Position: utils.ParseInt(getStringOrInt(sa, "position")),
			Source:   "/artist/top-songs",
			Params: map[string]string{
				"artist_id": getString(sourceParams, "artist_ids"),
				"song_id":   getString(sourceParams, "song_id"),
				"lang":      getString(sourceParams, "language"),
			},
		}
	}

	if sac, ok := data["songsBysameActors"].(map[string]interface{}); ok {
		sourceParams, _ := sac["source_params"].(map[string]interface{})
		modules.SongsBySameActors = &models.ModuleInfo{
			Title:    getString(sac, "title"),
			Subtitle: getString(sac, "subtitle"),
			Position: utils.ParseInt(getStringOrInt(sac, "position")),
			Source:   "/get/actor-top-songs",
			Params: map[string]string{
				"actor_id": getString(sourceParams, "actor_ids"),
				"song_id":  getString(sourceParams, "song_id"),
				"lang":     getString(sourceParams, "language"),
			},
		}
	}

	if a, ok := data["artists"].(map[string]interface{}); ok {
		modules.Artists = &models.ModuleInfo{
			Title:    getString(a, "title"),
			Subtitle: getString(a, "subtitle"),
			Position: utils.ParseInt(getStringOrInt(a, "position")),
			Source:   getString(a, "source"),
		}
	}

	return modules
}
