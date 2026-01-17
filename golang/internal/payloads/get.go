package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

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

func ChartPayload(data map[string]interface{}) models.ChartResponse {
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

func FeaturedPlaylistsPayload(data map[string]interface{}, mini bool) models.FeaturedPlaylistsResponse {
	playlists := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				playlists = append(playlists, PlaylistPayload(m, mini))
			}
		}
	}

	return models.FeaturedPlaylistsResponse{
		Count:    len(playlists),
		LastPage: getBool(data, "last_page"),
		Data:     playlists,
	}
}

func TopAlbumsPayload(data map[string]interface{}, mini bool) models.TopAlbumsResponse {
	albums := make([]interface{}, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				entityType := getString(m, "type")
				if mini {
					albums = append(albums, MiniPayload(m))
				} else if entityType == "song" {
					albums = append(albums, SongPayload(m, false))
				} else {
					albums = append(albums, AlbumPayload(m, false))
				}
			}
		}
	}

	count := utils.ParseInt(getStringOrInt(data, "count"))
	if count == 0 {
		count = len(albums)
	}

	return models.TopAlbumsResponse{
		Count:    count,
		LastPage: getBool(data, "last_page"),
		Data:     albums,
	}
}

func TopArtistsPayload(data map[string]interface{}) []models.TopArtistResponse {
	artists := make([]models.TopArtistResponse, 0)

	if topArtists := getArray(data, "top_artists"); topArtists != nil {
		for _, item := range topArtists {
			if m, ok := item.(map[string]interface{}); ok {
				artists = append(artists, models.TopArtistResponse{
					ID:            getString(m, "artistid"),
					Name:          utils.DecodeHTML(getString(m, "name")),
					Image:         utils.CreateImageLinks(getString(m, "image")),
					URL:           getString(m, "perma_url"),
					IsFollowed:    getBool(m, "is_followed"),
					FollowerCount: utils.ParseInt(getStringOrInt(m, "follower_count")),
				})
			}
		}
	}

	return artists
}

func topShowPayload(data map[string]interface{}) models.TopShowResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	return models.TopShowResponse{
		ID:           getString(data, "id"),
		Name:         utils.DecodeHTML(getString(data, "title")),
		Subtitle:     utils.DecodeHTML(getString(data, "subtitle")),
		Type:         getString(data, "type"),
		Image:        utils.CreateImageLinks(getString(moreInfo, "square_image")),
		BannerImage:  utils.CreateImageLinks(getString(data, "image")),
		URL:          getString(data, "perma_url"),
		Explicit:     utils.ParseBool(getString(data, "explicit_content")),
		Badge:        getString(moreInfo, "badge"),
		ReleaseDate:  getString(moreInfo, "release_date"),
		SeasonNumber: utils.ParseInt(getString(moreInfo, "season_number")),
	}
}

func TopShowsPayload(data map[string]interface{}) models.TopShowsResponse {
	shows := make([]models.TopShowResponse, 0)

	if dataArr := getArray(data, "data"); dataArr != nil {
		for _, item := range dataArr {
			if m, ok := item.(map[string]interface{}); ok {
				shows = append(shows, topShowPayload(m))
			}
		}
	}

	var trendingPodcasts *models.TrendingPodcastsModule
	if tp := getArray(data, "trendingPodcasts"); tp != nil && len(tp) > 0 {
		if firstTp, ok := tp[0].(map[string]interface{}); ok {
			module := getMap(firstTp, "module")
			items := getArray(firstTp, "items")
			
			podcastData := make([]interface{}, 0)
			if items != nil {
				for _, item := range items {
					if m, ok := item.(map[string]interface{}); ok {
						podcastData = append(podcastData, map[string]interface{}{
							"id":       getString(m, "id"),
							"name":     utils.DecodeHTML(getString(m, "title")),
							"subtitle": utils.DecodeHTML(getString(m, "subtitle")),
							"type":     getString(m, "type"),
							"image":    utils.CreateImageLinks(getString(m, "image")),
							"url":      getString(m, "perma_url"),
							"explicit": utils.ParseBool(getString(m, "explicit_content")),
						})
					}
				}
			}

			if module != nil {
				trendingPodcasts = &models.TrendingPodcastsModule{
					Title:    getString(module, "title"),
					Subtitle: getString(module, "subtitle"),
					Source:   "trending_podcasts|trendingPodcasts",
					Data:     podcastData,
				}
			}
		}
	}

	return models.TopShowsResponse{
		Count:            len(shows),
		LastPage:         getBool(data, "last_page"),
		Data:             shows,
		TrendingPodcasts: trendingPodcasts,
	}
}

func RadioPayload(data map[string]interface{}) models.RadioResponse {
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

func MixPayload(data map[string]interface{}, mini bool) models.MixResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	var songs []interface{}
	if songsRaw := getArray(data, "list"); songsRaw != nil {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				songs = append(songs, SongPayload(songMap, mini))
			}
		}
	}

	return models.MixResponse{
		ID:          getString(data, "id"),
		Name:        utils.DecodeHTML(getString(data, "title")),
		Subtitle:    utils.DecodeHTML(getString(data, "subtitle")),
		HeaderDesc:  utils.DecodeHTML(getString(data, "header_desc")),
		Type:        getString(data, "type"),
		URL:         getString(data, "perma_url"),
		Image:       utils.CreateImageLinks(getString(data, "image")),
		Language:    getString(data, "language"),
		Year:        utils.ParseInt(getString(data, "year")),
		PlayCount:   utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:    utils.ParseBool(getString(data, "explicit_content")),
		ListCount:   utils.ParseInt(getString(data, "list_count")),
		ListType:    getString(data, "list_type"),
		Songs:       songs,
		UserID:      getString(moreInfo, "uid"),
		LastUpdated: getString(moreInfo, "last_updated"),
		Username:    getString(moreInfo, "username"),
		Firstname:   getString(moreInfo, "firstname"),
		Lastname:    getString(moreInfo, "lastname"),
		IsFollowed:  utils.ParseBool(getString(moreInfo, "is_followed")),
		Share:       utils.ParseInt(getStringOrInt(moreInfo, "share")),
	}
}

func LabelPayload(data map[string]interface{}, mini bool) models.LabelResponse {
	var topSongsData *models.LabelTopSongs
	if topSongsRaw := getMap(data, "topSongs"); topSongsRaw != nil {
		songs := make([]interface{}, 0)
		if songsArr := getArray(topSongsRaw, "songs"); songsArr != nil {
			for _, s := range songsArr {
				if songMap, ok := s.(map[string]interface{}); ok {
					songs = append(songs, SongPayload(songMap, mini))
				}
			}
		}
		topSongsData = &models.LabelTopSongs{
			Songs: songs,
			Total: utils.ParseInt(getStringOrInt(topSongsRaw, "total")),
		}
	}

	var topAlbumsData *models.LabelTopAlbums
	if topAlbumsRaw := getMap(data, "topAlbums"); topAlbumsRaw != nil {
		albums := make([]interface{}, 0)
		if albumsArr := getArray(topAlbumsRaw, "albums"); albumsArr != nil {
			for _, a := range albumsArr {
				if albumMap, ok := a.(map[string]interface{}); ok {
					if mini {
						albums = append(albums, MiniPayload(albumMap))
					} else {
						albums = append(albums, AlbumPayload(albumMap, false))
					}
				}
			}
		}
		topAlbumsData = &models.LabelTopAlbums{
			Albums: albums,
			Total:  utils.ParseInt(getStringOrInt(topAlbumsRaw, "total")),
		}
	}

	var availableLanguages []string
	if langs := getArray(data, "availableLanguages"); langs != nil {
		for _, l := range langs {
			if lang, ok := l.(string); ok {
				availableLanguages = append(availableLanguages, lang)
			}
		}
	}

	return models.LabelResponse{
		ID:                 getString(data, "labelId"),
		Name:               utils.DecodeHTML(getString(data, "name")),
		Type:               "label",
		Image:              utils.CreateImageLinks(getString(data, "image")),
		TopSongs:           topSongsData,
		TopAlbums:          topAlbumsData,
		URLs:               data["urls"],
		AvailableLanguages: availableLanguages,
	}
}

func MegaMenuPayload(data map[string]interface{}) models.MegaMenuResponse {
	megaMenu := getMap(data, "mega_menu")
	if megaMenu == nil {
		megaMenu = data
	}

	return models.MegaMenuResponse{
		NewReleases:  megaMenuItemPayload(getArray(megaMenu, "new_releases")),
		TopArtists:   megaMenuItemPayload(getArray(megaMenu, "top_artists")),
		TopPlaylists: megaMenuItemPayload(getArray(megaMenu, "top_playlists")),
	}
}

func megaMenuItemPayload(items []interface{}) []models.MegaMenuItemResponse {
	result := make([]models.MegaMenuItemResponse, 0)
	if items == nil {
		return result
	}

	for _, item := range items {
		if m, ok := item.(map[string]interface{}); ok {
			result = append(result, models.MegaMenuItemResponse{
				Name: utils.DecodeHTML(getString(m, "title")),
				URL:  getString(m, "perma_url"),
			})
		}
	}

	return result
}
