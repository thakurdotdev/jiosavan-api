package handlers

import (
	"net/http"
	"strings"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// PlaylistHandler handles playlist routes
type PlaylistHandler struct {
	client *api.Client
}

// NewPlaylistHandler creates a new playlist handler
func NewPlaylistHandler(client *api.Client) *PlaylistHandler {
	return &PlaylistHandler{client: client}
}

// GetPlaylist - GET /playlist
func (h *PlaylistHandler) GetPlaylist(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	link := query.Get("link")
	token := query.Get("token")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" && link == "" && token == "" {
		sendError(w, "Please provide playlist id, link or a token")
		return
	}

	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "featured")) {
		sendError(w, "Please provide a valid JioSaavn link")
		return
	}

	// Determine endpoint
	endpoint := config.Endpoints.Playlist.ID
	if id == "" {
		endpoint = config.Endpoints.Playlist.Link
	}

	finalToken := token
	if finalToken == "" && link != "" {
		finalToken = utils.TokenFromLink(link)
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"listid": id,
		"token":  finalToken,
		"type":   "playlist",
		"p":      "1",
		"n":      "50",
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch playlist details")
		return
	}

	// Check if playlist exists
	if result["id"] == nil || result["id"] == "" {
		sendError(w, "No playlist found, please check the id, link or token")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.PlaylistPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Playlist Details fetched successfully", data)
}

// GetPlaylistRecommend - GET /playlist/recommend
func (h *PlaylistHandler) GetPlaylistRecommend(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" {
		sendError(w, "Please provide playlist id")
		return
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Playlist.Recommend, map[string]string{
		"listid":   id,
		"language": utils.ValidLangs(lang),
	}, true)

	if err != nil || len(result) == 0 {
		sendError(w, "No recommendations found, please check the id")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	playlists := make([]interface{}, 0)
	for _, p := range result {
		playlists = append(playlists, payloads.PlaylistPayload(p, utils.ParseBool(mini)))
	}

	sendSuccess(w, "✅ Playlist Recommendations fetched successfully", playlists)
}
