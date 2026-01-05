package handlers

import (
	"net/http"
	"strings"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// AlbumHandler handles album routes
type AlbumHandler struct {
	client *api.Client
}

// NewAlbumHandler creates a new album handler
func NewAlbumHandler(client *api.Client) *AlbumHandler {
	return &AlbumHandler{client: client}
}

// GetAlbum - GET /album
func (h *AlbumHandler) GetAlbum(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	link := query.Get("link")
	token := query.Get("token")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" && link == "" && token == "" {
		sendError(w, "Please provide album id, link or a token")
		return
	}

	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "album")) {
		sendError(w, "Please provide a valid JioSaavn link")
		return
	}

	// Determine endpoint
	endpoint := config.Endpoints.Album.ID
	if id == "" {
		endpoint = config.Endpoints.Album.Link
	}

	finalToken := token
	if finalToken == "" && link != "" {
		finalToken = utils.TokenFromLink(link)
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"albumid": id,
		"token":   finalToken,
		"type":    "album",
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch album details")
		return
	}

	// Check if album exists
	if result["id"] == nil || result["id"] == "" {
		sendError(w, "No album found, please check the id, link or token")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.AlbumPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Album Details fetched successfully", data)
}

// GetAlbumRecommend - GET /album/recommend
func (h *AlbumHandler) GetAlbumRecommend(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if id == "" {
		sendError(w, "Please provide album id")
		return
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Album.Recommend, map[string]string{
		"albumid":  id,
		"language": utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch album recommendations")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	albums := make([]interface{}, 0)
	for _, a := range result {
		albums = append(albums, payloads.AlbumPayload(a, utils.ParseBool(mini)))
	}

	sendSuccess(w, "✅ Album Recommendations fetched successfully", albums)
}

// GetAlbumSameYear - GET /album/same-year
func (h *AlbumHandler) GetAlbumSameYear(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	year := query.Get("year")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if year == "" {
		sendError(w, "Please provide album year")
		return
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Album.SameYear, map[string]string{
		"album_year": year,
		"album_lang": utils.ValidLangs(lang),
	}, true)

	if err != nil || len(result) == 0 {
		sendError(w, "No albums found, please check the year")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	albums := make([]interface{}, 0)
	for _, a := range result {
		albums = append(albums, payloads.AlbumPayload(a, utils.ParseBool(mini)))
	}

	sendSuccess(w, "✅ Albums from "+year+" fetched successfully", albums)
}
