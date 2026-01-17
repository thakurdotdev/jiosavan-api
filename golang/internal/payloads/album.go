package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

func AlbumPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	var songs []interface{}
	var duration int
	var playCount int

	if songsRaw, ok := data["list"].([]interface{}); ok {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				songs = append(songs, SongPayload(songMap, mini))
				if songMoreInfo := getMap(songMap, "more_info"); songMoreInfo != nil {
					duration += utils.ParseInt(getString(songMoreInfo, "duration"))
				}
				playCount += utils.ParseInt(getStringOrInt(songMap, "play_count"))
			}
		}
	}

	if pc := utils.ParseInt(getStringOrInt(data, "play_count")); pc > 0 {
		playCount = pc
	}

	var artistMap interface{}
	if am := moreInfo["artistMap"]; am != nil {
		artistMap = ArtistMapPayload(am)
	}

	subtitle := getString(data, "subtitle")
	if subtitle == "" {
		if artistMapData, ok := moreInfo["artistMap"].(map[string]interface{}); ok {
			if artists := getArray(artistMapData, "artists"); artists != nil {
				names := make([]string, 0)
				for _, a := range artists {
					if artist, ok := a.(map[string]interface{}); ok {
						if name := getString(artist, "name"); name != "" {
							names = append(names, name)
						}
					}
				}
				if len(names) > 0 {
					for i, name := range names {
						if i > 0 {
							subtitle += ", "
						}
						subtitle += name
					}
				}
			}
		}
	}

	var modulesResponse *models.AlbumModulesResponse
	if modulesRaw := getMap(data, "modules"); modulesRaw != nil {
		modulesResponse = albumModulesPayload(modulesRaw)
	}

	album := models.AlbumResponse{
		ID:             getString(data, "id"),
		Name:           utils.DecodeHTML(getString(data, "title")),
		Subtitle:       utils.DecodeHTML(subtitle),
		HeaderDesc:     utils.DecodeHTML(getString(data, "header_desc")),
		Type:           getString(data, "type"),
		URL:            getString(data, "perma_url"),
		Image:          utils.CreateImageLinks(getString(data, "image")),
		Language:       getString(data, "language"),
		Year:           utils.ParseInt(getString(data, "year")),
		PlayCount:      playCount,
		Duration:       duration,
		Explicit:       utils.ParseBool(getString(data, "explicit_content")),
		ListCount:      utils.ParseInt(getString(data, "list_count")),
		ListType:       getString(data, "list_type"),
		ArtistMap:      artistMap,
		SongCount:      utils.ParseInt(getString(moreInfo, "song_count")),
		IsDolbyContent: getBool(moreInfo, "is_dolby_content"),
		CopyrightText:  getString(moreInfo, "copyright_text"),
		LabelURL:       getString(moreInfo, "label_url"),
		Songs:          songs,
		Modules:        modulesResponse,
	}

	return album
}

func albumModulesPayload(data map[string]interface{}) *models.AlbumModulesResponse {
	modules := &models.AlbumModulesResponse{}

	if reco := getMap(data, "reco"); reco != nil {
		sourceParams := getMap(reco, "source_params")
		if sourceParams == nil {
			sourceParams = map[string]interface{}{}
		}
		modules.Recommend = &models.AlbumModuleInfo{
			Title:    getString(reco, "title"),
			Subtitle: getString(reco, "subtitle"),
			Position: getInt(reco, "position"),
			Source:   "/album/recommend",
			Params: map[string]string{
				"id": getString(sourceParams, "albumid"),
			},
		}
	}

	if ct := getMap(data, "currentlyTrending"); ct != nil {
		sourceParams := getMap(ct, "source_params")
		if sourceParams == nil {
			sourceParams = map[string]interface{}{}
		}
		modules.CurrentlyTrending = &models.AlbumModuleInfo{
			Title:    getString(ct, "title"),
			Subtitle: getString(ct, "subtitle"),
			Position: getInt(ct, "position"),
			Source:   "/get/trending",
			Params: map[string]string{
				"type": getString(sourceParams, "entity_type"),
				"lang": getString(sourceParams, "entity_language"),
			},
		}
	}

	if t := getMap(data, "topAlbumsFromSameYear"); t != nil {
		sourceParams := getMap(t, "source_params")
		if sourceParams == nil {
			sourceParams = map[string]interface{}{}
		}
		modules.TopAlbumsFromSameYear = &models.AlbumModuleInfo{
			Title:    getString(t, "title"),
			Subtitle: getString(t, "subtitle"),
			Position: getInt(t, "position"),
			Source:   "/album/same-year",
			Params: map[string]string{
				"year": getString(sourceParams, "album_year"),
				"lang": getString(sourceParams, "album_lang"),
			},
		}
	}

	if ar := getMap(data, "artists"); ar != nil {
		modules.Artists = &models.AlbumModuleInfo{
			Title:    getString(ar, "title"),
			Subtitle: getString(ar, "subtitle"),
			Position: getInt(ar, "position"),
			Source:   "artist_map|artistMap > artists",
		}
	}

	return modules
}
