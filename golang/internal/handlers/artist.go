package handlers

import (
	"net/http"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ArtistHandler handles artist routes
type ArtistHandler struct {
	client *api.Client
}

// NewArtistHandler creates a new artist handler
func NewArtistHandler(client *api.Client) *ArtistHandler {
	return &ArtistHandler{client: client}
}

// GetArtist - GET /artist
func (h *ArtistHandler) GetArtist(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	link := query.Get("link")
	token := query.Get("token")
	page := query.Get("page")
	nSong := query.Get("n_song")
	nAlbum := query.Get("n_album")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if nSong == "" {
		nSong = "10"
	}
	if nAlbum == "" {
		nAlbum = "10"
	}

	// Validation
	if id == "" && link == "" && token == "" {
		sendError(w, "Please provide Artist id, link or token")
		return
	}

	if id != "" && link != "" {
		sendError(w, "Please provide either Artist id or link")
		return
	}

	if link != "" && !utils.IsJioSaavnLink(link) {
		sendError(w, "Please provide a valid JioSaavn link")
		return
	}

	// Determine endpoint
	endpoint := config.Endpoints.Artist.ID
	if id == "" {
		endpoint = config.Endpoints.Artist.Link
	}

	finalToken := token
	if finalToken == "" && link != "" {
		finalToken = utils.TokenFromLink(link)
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"artistId": id,
		"token":    finalToken,
		"type": func() string {
			if id != "" {
				return ""
			}
			return "artist"
		}(),
		"p":       page,
		"n_song":  nSong,
		"n_album": nAlbum,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch artist details")
		return
	}

	// Check if artist exists
	if result["artistId"] == nil || result["artistId"] == "" {
		sendError(w, "Artist not found, please check the id or link")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.ArtistPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Artist Details fetched successfully", data)
}

// GetArtistSongs - GET /artist/songs
func (h *ArtistHandler) GetArtistSongs(w http.ResponseWriter, r *http.Request) {
	h.getArtistSongsOrAlbums(w, r, true)
}

// GetArtistAlbums - GET /artist/albums
func (h *ArtistHandler) GetArtistAlbums(w http.ResponseWriter, r *http.Request) {
	h.getArtistSongsOrAlbums(w, r, false)
}

func (h *ArtistHandler) getArtistSongsOrAlbums(w http.ResponseWriter, r *http.Request, isSongs bool) {
	query := r.URL.Query()

	id := query.Get("id")
	page := query.Get("page")
	cat := query.Get("cat")
	sort := query.Get("sort")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" {
		sendError(w, "Please provide artist id.")
		return
	}

	endpoint := config.Endpoints.Artist.Songs
	if !isSongs {
		endpoint = config.Endpoints.Artist.Albums
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"artistId":   id,
		"page":       page,
		"category":   cat,
		"sort_order": sort,
		"n_song":     "50",
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch artist's content")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	entityName := "songs"
	if !isSongs {
		entityName = "albums"
	}

	data := payloads.ArtistTopSongsOrAlbumsPayload(result, utils.ParseBool(mini), isSongs)
	sendSuccess(w, "✅ Artist's "+entityName+" fetched successfully", data)
}

// GetArtistTopSongs - GET /artist/top-songs or /artist/recommend
func (h *ArtistHandler) GetArtistTopSongs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	artistID := query.Get("artist_id")
	songID := query.Get("song_id")
	page := query.Get("page")
	lang := query.Get("lang")
	cat := query.Get("cat")
	sort := query.Get("sort")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if artistID == "" {
		sendError(w, "Please provide artist id.")
		return
	}
	if songID == "" {
		sendError(w, "Please provide song id.")
		return
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Artist.TopSongs, map[string]string{
		"artist_ids": artistID,
		"song_id":    songID,
		"page":       page,
		"category":   cat,
		"sort_order": sort,
		"language":   utils.ValidLangs(lang),
	}, true)

	if err != nil || len(result) == 0 {
		sendError(w, "Artist not found, please check the ids")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	songs := make([]interface{}, 0)
	for _, s := range result {
		songs = append(songs, payloads.SongPayload(s, utils.ParseBool(mini)))
	}

	sendSuccess(w, "✅ Artist's top songs fetched successfully", songs)
}
