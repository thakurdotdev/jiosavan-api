package handlers

import (
	"net/http"
	"strings"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// SongHandler handles song routes
type SongHandler struct {
	client *api.Client
}

// NewSongHandler creates a new song handler
func NewSongHandler(client *api.Client) *SongHandler {
	return &SongHandler{client: client}
}

// GetSong - GET /song
func (h *SongHandler) GetSong(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	link := query.Get("link")
	token := query.Get("token")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" && link == "" && token == "" {
		sendError(w, "Please provide song id(s), link or a token")
		return
	}

	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "song")) {
		sendError(w, "Please provide a valid JioSaavn link")
		return
	}

	// Determine endpoint and token
	endpoint := config.Endpoints.Song.ID
	if id == "" {
		endpoint = config.Endpoints.Song.Link
	}

	finalToken := token
	if finalToken == "" && link != "" {
		finalToken = utils.TokenFromLink(link)
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"pids":  id,
		"token": finalToken,
		"type":  "song",
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch song details")
		return
	}

	// Check if songs exist
	if _, ok := result["songs"]; !ok {
		sendError(w, "Song not found, please check the id, link or token")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.SongObjPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Song(s) Details fetched successfully", data)
}

// GetSongRecommend - GET /song/recommend
func (h *SongHandler) GetSongRecommend(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" {
		sendError(w, "Please provide song id")
		return
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Song.Recommend, map[string]string{
		"pid":      id,
		"language": utils.ValidLangs(lang),
	}, true)

	if err != nil || result == nil {
		sendError(w, "No recommendations found, please check the id")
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

	sendSuccess(w, "✅ Song Recommendations fetched successfully", songs)
}
