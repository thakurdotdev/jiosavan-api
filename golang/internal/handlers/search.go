package handlers

import (
	"net/http"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// SearchHandler handles search routes
type SearchHandler struct {
	client *api.Client
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(client *api.Client) *SearchHandler {
	return &SearchHandler{client: client}
}

// SearchAll - GET /search
func (h *SearchHandler) SearchAll(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	q := query.Get("q")
	raw := query.Get("raw")

	// Make API request
	result, err := h.client.Request(config.Endpoints.Search.All, map[string]string{
		"query": q,
	}, false) // isVersion4 = false for autocomplete

	if err != nil {
		sendError(w, "No search results found")
		return
	}

	if result["albums"] == nil {
		sendError(w, "No search results found")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.AllSearchPayload(result)
	sendSuccess(w, "✅ Search results fetched successfully", data)
}

// SearchTop - GET /search/top
func (h *SearchHandler) SearchTop(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	raw := query.Get("raw")

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Search.TopSearch, map[string]string{}, true)

	if err != nil || len(result) == 0 {
		sendError(w, "No top searches found")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	items := make([]interface{}, 0)
	for _, item := range result {
		items = append(items, payloads.TopSearchesPayload(item))
	}

	sendSuccess(w, "✅ Top searches fetched successfully", items)
}

// SearchSongs - GET /search/songs
func (h *SearchHandler) SearchSongs(w http.ResponseWriter, r *http.Request) {
	h.searchEntity(w, r, "songs", config.Endpoints.Search.Songs)
}

// SearchAlbums - GET /search/albums
func (h *SearchHandler) SearchAlbums(w http.ResponseWriter, r *http.Request) {
	h.searchEntity(w, r, "albums", config.Endpoints.Search.Albums)
}

// SearchPlaylists - GET /search/playlists
func (h *SearchHandler) SearchPlaylists(w http.ResponseWriter, r *http.Request) {
	h.searchEntity(w, r, "playlists", config.Endpoints.Search.Playlists)
}

// SearchArtists - GET /search/artists
func (h *SearchHandler) SearchArtists(w http.ResponseWriter, r *http.Request) {
	h.searchEntity(w, r, "artists", config.Endpoints.Search.Artists)
}

func (h *SearchHandler) searchEntity(w http.ResponseWriter, r *http.Request, entityType, endpoint string) {
	query := r.URL.Query()

	q := query.Get("q")
	page := query.Get("page")
	n := query.Get("n")
	raw := query.Get("raw")

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"q": q,
		"p": page,
		"n": n,
	}, true)

	if err != nil {
		sendError(w, "No search results found")
		return
	}

	results, _ := result["results"].([]interface{})
	if len(results) == 0 {
		sendError(w, "No search results found")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform based on entity type
	var data interface{}
	switch entityType {
	case "songs":
		// For songs, use mini payload
		items := make([]interface{}, 0)
		for _, item := range results {
			if m, ok := item.(map[string]interface{}); ok {
				items = append(items, payloads.SongSearchPayload(m))
			}
		}
		data = map[string]interface{}{
			"total":   result["total"],
			"start":   result["start"],
			"results": items,
		}
	case "albums":
		data = payloads.AlbumSearchPayload(result)
	case "playlists":
		data = payloads.PlaylistSearchPayload(result)
	case "artists":
		data = payloads.ArtistSearchPayload(result)
	}

	sendSuccess(w, "✅ Search results fetched successfully", data)
}

// SearchPodcasts - GET /search/podcasts
func (h *SearchHandler) SearchPodcasts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	q := query.Get("q")
	page := query.Get("page")
	n := query.Get("n")
	raw := query.Get("raw")

	// Make API request
	result, err := h.client.Request(config.Endpoints.Search.More, map[string]string{
		"query":  q,
		"p":      page,
		"n":      n,
		"params": `{ "type": "podcasts" }`,
	}, true)

	if err != nil {
		sendError(w, "No search results found")
		return
	}

	results, _ := result["results"].([]interface{})
	if len(results) == 0 {
		sendError(w, "No search results found")
		return
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	items := make([]interface{}, 0)
	for _, item := range results {
		if m, ok := item.(map[string]interface{}); ok {
			items = append(items, map[string]interface{}{
				"id":          getString(m, "id"),
				"name":        utils.DecodeHTML(getString(m, "title")),
				"subtitle":    utils.DecodeHTML(getString(m, "subtitle")),
				"type":        getString(m, "type"),
				"image":       utils.CreateImageLinks(getString(m, "image")),
				"url":         getString(m, "perma_url"),
				"description": utils.DecodeHTML(getString(m, "description")),
			})
		}
	}

	data := map[string]interface{}{
		"total":   result["total"],
		"start":   result["start"],
		"results": items,
	}

	sendSuccess(w, "✅ Search results fetched successfully", data)
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
