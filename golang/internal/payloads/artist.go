package payloads

import (
	"strings"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

func ArtistPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

	modules := getMap(data, "modules")
	if modules == nil {
		modules = map[string]interface{}{}
	}

	var topSongs []interface{}
	if songsRaw := getArray(data, "topSongs"); songsRaw != nil {
		for _, s := range songsRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				topSongs = append(topSongs, SongPayload(songMap, mini))
			}
		}
	}

	var topAlbums []interface{}
	if albumsRaw := getArray(data, "topAlbums"); albumsRaw != nil {
		for _, a := range albumsRaw {
			if albumMap, ok := a.(map[string]interface{}); ok {
				if mini {
					topAlbums = append(topAlbums, MiniPayload(albumMap))
				} else {
					topAlbums = append(topAlbums, AlbumPayload(albumMap, false))
				}
			}
		}
	}

	var dedicatedPlaylist []interface{}
	if playlistsRaw := getArray(data, "dedicated_artist_playlist"); playlistsRaw != nil {
		for _, p := range playlistsRaw {
			if playlistMap, ok := p.(map[string]interface{}); ok {
				if mini {
					dedicatedPlaylist = append(dedicatedPlaylist, MiniPayload(playlistMap))
				} else {
					dedicatedPlaylist = append(dedicatedPlaylist, PlaylistPayload(playlistMap, false))
				}
			}
		}
	}

	var featuredPlaylist []interface{}
	if playlistsRaw := getArray(data, "featured_artist_playlist"); playlistsRaw != nil {
		for _, p := range playlistsRaw {
			if playlistMap, ok := p.(map[string]interface{}); ok {
				if mini {
					featuredPlaylist = append(featuredPlaylist, MiniPayload(playlistMap))
				} else {
					featuredPlaylist = append(featuredPlaylist, PlaylistPayload(playlistMap, false))
				}
			}
		}
	}

	var singles []interface{}
	if singlesRaw := getArray(data, "singles"); singlesRaw != nil {
		for _, s := range singlesRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				singles = append(singles, artistSongPayload(songMap))
			}
		}
	}

	var latestRelease []interface{}
	if releaseRaw := getArray(data, "latest_release"); releaseRaw != nil {
		for _, r := range releaseRaw {
			if songMap, ok := r.(map[string]interface{}); ok {
				latestRelease = append(latestRelease, artistSongPayload(songMap))
			}
		}
	}

	var similarArtists []models.SimilarArtistResponse
	if similarRaw := getArray(data, "similarArtists"); similarRaw != nil {
		for _, s := range similarRaw {
			if artistMap, ok := s.(map[string]interface{}); ok {
				similarArtists = append(similarArtists, similarArtistPayload(artistMap))
			}
		}
	}

	var bio []models.ArtistBio
	bioStr := getString(data, "bio")
	if bioStr != "" && bioStr != "[]" {
		json.Unmarshal([]byte(bioStr), &bio)
	}
	if bio == nil {
		bio = []models.ArtistBio{}
	}

	var availableLanguages []string
	if langs := getArray(data, "availableLanguages"); langs != nil {
		for _, l := range langs {
			if lang, ok := l.(string); ok {
				availableLanguages = append(availableLanguages, lang)
			}
		}
	}
	if availableLanguages == nil {
		availableLanguages = []string{}
	}

	if topSongs == nil {
		topSongs = []interface{}{}
	}
	if topAlbums == nil {
		topAlbums = []interface{}{}
	}
	if dedicatedPlaylist == nil {
		dedicatedPlaylist = []interface{}{}
	}
	if featuredPlaylist == nil {
		featuredPlaylist = []interface{}{}
	}
	if singles == nil {
		singles = []interface{}{}
	}
	if latestRelease == nil {
		latestRelease = []interface{}{}
	}
	if similarArtists == nil {
		similarArtists = []models.SimilarArtistResponse{}
	}

	artist := models.ArtistResponse{
		ID:                      getString(data, "artistId"),
		Name:                    utils.DecodeHTML(getString(data, "name")),
		Subtitle:                utils.DecodeHTML(getString(data, "subtitle")),
		Image:                   utils.CreateImageLinks(getString(data, "image")),
		FollowerCount:           utils.ParseInt(getStringOrInt(data, "follower_count")),
		Type:                    "artist",
		IsVerified:              getBool(data, "isVerified"),
		DominantLanguage:        getString(data, "dominantLanguage"),
		DominantType:            getString(data, "dominantType"),
		TopSongs:                topSongs,
		TopAlbums:               topAlbums,
		DedicatedArtistPlaylist: dedicatedPlaylist,
		FeaturedArtistPlaylist:  featuredPlaylist,
		Singles:                 singles,
		LatestRelease:           latestRelease,
		SimilarArtists:          similarArtists,
		IsRadioPresent:          getBool(data, "isRadioPresent"),
		Bio:                     bio,
		DOB:                     getString(data, "dob"),
		FB:                      getString(data, "fb"),
		Twitter:                 getString(data, "twitter"),
		Wiki:                    getString(data, "wiki"),
		URLs:                    data["urls"],
		AvailableLanguages:      availableLanguages,
		FanCount:                utils.ParseInt(getStringOrInt(data, "fan_count")),
		IsFollowed:              getBool(data, "is_followed"),
		Modules:                 artistModulesPayload(modules),
	}

	return artist
}

func similarArtistPayload(data map[string]interface{}) models.SimilarArtistResponse {
	var roles map[string]string
	rolesStr := getString(data, "roles")
	if rolesStr != "" && rolesStr != "{}" {
		json.Unmarshal([]byte(rolesStr), &roles)
	}
	if roles == nil {
		roles = map[string]string{}
	}

	var similar []models.SimilarItem
	similarStr := getString(data, "similar")
	if similarStr != "" && similarStr != "[]" {
		json.Unmarshal([]byte(similarStr), &similar)
	}
	if similar == nil {
		similar = []models.SimilarItem{}
	}

	var languages map[string]string
	languagesStr := getString(data, "languages")
	if languagesStr != "" && languagesStr != "{}" {
		json.Unmarshal([]byte(languagesStr), &languages)
	}
	if languages == nil {
		languages = map[string]string{}
	}

	return models.SimilarArtistResponse{
		ID:              getString(data, "id"),
		Name:            utils.DecodeHTML(getString(data, "name")),
		Roles:           roles,
		Aka:             getString(data, "aka"),
		FB:              getString(data, "fb"),
		Twitter:         getString(data, "twitter"),
		Wiki:            getString(data, "wiki"),
		Similar:         similar,
		DOB:             getString(data, "dob"),
		Image:           utils.CreateImageLinks(getString(data, "image_url")),
		SearchKeywords:  getString(data, "search_keywords"),
		PrimaryArtistID: getString(data, "primary_artist_id"),
		Languages:       languages,
		URL:             getString(data, "perma_url"),
		Type:            "artist",
		IsRadioPresent:  getBool(data, "isRadioPresent"),
		DominantType:    getString(data, "dominantType"),
	}
}

func artistSongPayload(data map[string]interface{}) models.ArtistSongResponse {
	moreInfo := getMap(data, "more_info")
	if moreInfo == nil {
		moreInfo = map[string]interface{}{}
	}

	var artistMap interface{}
	if am := moreInfo["artistMap"]; am != nil {
		artistMap = ArtistMapPayload(am)
	}

	subtitle := getString(data, "subtitle")
	parts := strings.Split(subtitle, "-")
	if len(parts) > 0 {
		subtitle = strings.TrimSpace(parts[0])
	}

	return models.ArtistSongResponse{
		ID:        getString(data, "id"),
		Name:      utils.DecodeHTML(getString(data, "title")),
		URL:       getString(data, "perma_url"),
		Type:      getString(data, "type"),
		Image:     utils.CreateImageLinks(getString(data, "image")),
		Subtitle:  utils.DecodeHTML(subtitle),
		Language:  getString(data, "language"),
		Year:      utils.ParseInt(getString(data, "year")),
		PlayCount: utils.ParseInt(getStringOrInt(data, "play_count")),
		Explicit:  utils.ParseBool(getString(data, "explicit_content")),
		ListCount: utils.ParseInt(getString(data, "list_count")),
		ListType:  getString(data, "list_type"),
		ArtistMap: artistMap,
		Query:     getString(moreInfo, "query"),
		SongCount: utils.ParseInt(getString(moreInfo, "song_count")),
		Text:      getString(moreInfo, "text"),
		Music:     getString(moreInfo, "music"),
	}
}

func artistModulesPayload(modules map[string]interface{}) *models.ArtistModulesResponse {
	result := &models.ArtistModulesResponse{}

	if ts := getMap(modules, "topSongs"); ts != nil {
		result.TopSongs = &models.ArtistModuleInfo{
			Title:    getString(ts, "title"),
			Subtitle: getString(ts, "subtitle"),
			Position: getInt(ts, "position"),
			Source:   "/artist/top-songs",
		}
	}

	if lr := getMap(modules, "latest_release"); lr != nil {
		result.LatestRelease = &models.ArtistModuleInfo{
			Title:    getString(lr, "title"),
			Subtitle: getString(lr, "subtitle"),
			Position: getInt(lr, "position"),
			Source:   "latest_release|latestRelease",
		}
	}

	if ta := getMap(modules, "topAlbums"); ta != nil {
		result.TopAlbums = &models.ArtistModuleInfo{
			Title:    getString(ta, "title"),
			Subtitle: getString(ta, "subtitle"),
			Position: getInt(ta, "position"),
			Source:   "top_albums|topAlbums",
		}
	}

	if s := getMap(modules, "singles"); s != nil {
		result.Singles = &models.ArtistModuleInfo{
			Title:    getString(s, "title"),
			Subtitle: getString(s, "subtitle"),
			Position: getInt(s, "position"),
			Source:   "singles",
		}
	}

	if f := getMap(modules, "featured_artist_playlist"); f != nil {
		result.FeaturedArtistPlaylist = &models.ArtistModuleInfo{
			Title:    getString(f, "title"),
			Subtitle: getString(f, "subtitle"),
			Position: getInt(f, "position"),
			Source:   "featured_artist_playlist|featuredArtistPlaylist",
		}
	}

	if d := getMap(modules, "dedicated_artist_playlist"); d != nil {
		result.DedicatedArtistPlaylist = &models.ArtistModuleInfo{
			Title:    getString(d, "title"),
			Subtitle: getString(d, "subtitle"),
			Position: getInt(d, "position"),
			Source:   "dedicated_artist_playlist|dedicatedArtistPlaylist",
		}
	}

	if sa := getMap(modules, "similarArtists"); sa != nil {
		result.SimilarArtists = &models.ArtistModuleInfo{
			Title:    getString(sa, "title"),
			Subtitle: getString(sa, "subtitle"),
			Position: getInt(sa, "position"),
			Source:   "similar_artists|similarArtists",
		}
	}

	return result
}

func ArtistTopSongsOrAlbumsPayload(data map[string]interface{}, mini bool, isSongs bool) models.ArtistSongsOrAlbumsResponse {
	result := models.ArtistSongsOrAlbumsResponse{
		ID:               getString(data, "artistId"),
		Name:             utils.DecodeHTML(getString(data, "name")),
		Image:            utils.CreateImageLinks(getString(data, "image")),
		FollowerCount:    utils.ParseInt(getStringOrInt(data, "follower_count")),
		Type:             "artist",
		IsVerified:       getBool(data, "isVerified"),
		DominantLanguage: getString(data, "dominantLanguage"),
		DominantType:     getString(data, "dominantType"),
	}

	if isSongs {
		if topSongs := getMap(data, "topSongs"); topSongs != nil {
			songs := make([]interface{}, 0)
			if songsRaw := getArray(topSongs, "songs"); songsRaw != nil {
				for _, s := range songsRaw {
					if songMap, ok := s.(map[string]interface{}); ok {
						songs = append(songs, SongPayload(songMap, mini))
					}
				}
			}
			result.TopSongs = &models.ArtistTopSongsData{
				Total:    utils.ParseInt(getStringOrInt(topSongs, "total")),
				LastPage: getBool(topSongs, "last_page"),
				Songs:    songs,
			}
		}
	} else {
		if topAlbums := getMap(data, "topAlbums"); topAlbums != nil {
			albums := make([]interface{}, 0)
			if albumsRaw := getArray(topAlbums, "albums"); albumsRaw != nil {
				for _, a := range albumsRaw {
					if albumMap, ok := a.(map[string]interface{}); ok {
						if mini {
							albums = append(albums, MiniPayload(albumMap))
						} else {
							albums = append(albums, AlbumPayload(albumMap, false))
						}
					}
				}
			}
			result.TopAlbums = &models.ArtistTopAlbumsData{
				Total:    utils.ParseInt(getStringOrInt(topAlbums, "total")),
				LastPage: getBool(topAlbums, "last_page"),
				Albums:   albums,
			}
		}
	}

	return result
}

func getStringArray(data map[string]interface{}, key string) []string {
	result := make([]string, 0)
	if arr := getArray(data, key); arr != nil {
		for _, v := range arr {
			if s, ok := v.(string); ok {
				result = append(result, s)
			}
		}
	}
	return result
}
