package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ArtistPayload transforms raw artist data to API response format
func ArtistPayload(data map[string]interface{}, mini bool) interface{} {
	if mini {
		return MiniPayload(data)
	}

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

	// Transform singles if present
	var singles []interface{}
	if singlesRaw := getArray(data, "singles"); singlesRaw != nil {
		for _, s := range singlesRaw {
			if songMap, ok := s.(map[string]interface{}); ok {
				singles = append(singles, SongPayload(songMap, mini))
			}
		}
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
		Bio:                     data["bio"],
		DOB:                     getString(data, "dob"),
		FB:                      getString(data, "fb"),
		Twitter:                 getString(data, "twitter"),
		Wiki:                    getString(data, "wiki"),
		URLs:                    data["urls"],
		AvailableLanguages:      getStringArray(data, "availableLanguages"),
		FanCount:                utils.ParseInt(getStringOrInt(data, "fan_count")),
		IsRadioPresent:          getBool(data, "isRadioPresent"),
		TopSongs:                topSongs,
		TopAlbums:               topAlbums,
		DedicatedArtistPlaylist: data["dedicated_artist_playlist"],
		FeaturedArtistPlaylist:  data["featured_artist_playlist"],
		Singles:                 singles,
		LatestRelease:           data["latest_release"],
		Modules:                 data["modules"],
	}

	return artist
}

// ArtistTopSongsOrAlbumsPayload transforms artist songs/albums list
func ArtistTopSongsOrAlbumsPayload(data map[string]interface{}, mini bool, isSongs bool) models.ArtistSongsOrAlbumsResponse {
	var total int
	var lastPage bool
	var results []interface{}

	if isSongs {
		if topSongs := getMap(data, "topSongs"); topSongs != nil {
			total = utils.ParseInt(getStringOrInt(topSongs, "total"))
			lastPage = getBool(topSongs, "last_page")
			if songsRaw := getArray(topSongs, "songs"); songsRaw != nil {
				for _, s := range songsRaw {
					if songMap, ok := s.(map[string]interface{}); ok {
						results = append(results, SongPayload(songMap, mini))
					}
				}
			}
		}
	} else {
		if topAlbums := getMap(data, "topAlbums"); topAlbums != nil {
			total = utils.ParseInt(getStringOrInt(topAlbums, "total"))
			lastPage = getBool(topAlbums, "last_page")
			if albumsRaw := getArray(topAlbums, "albums"); albumsRaw != nil {
				for _, a := range albumsRaw {
					if albumMap, ok := a.(map[string]interface{}); ok {
						results = append(results, AlbumPayload(albumMap, mini))
					}
				}
			}
		}
	}

	return models.ArtistSongsOrAlbumsResponse{
		Total:    total,
		LastPage: lastPage,
		Results:  results,
	}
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
