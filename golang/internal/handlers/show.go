package handlers

import (
	"net/http"
	"strings"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ShowHandler handles show routes
type ShowHandler struct {
	client *api.Client
}

// NewShowHandler creates a new show handler
func NewShowHandler(client *api.Client) *ShowHandler {
	return &ShowHandler{client: client}
}

// GetShow - GET /show
func (h *ShowHandler) GetShow(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	token := query.Get("token")
	link := query.Get("link")
	seasonNumber := query.Get("season")
	sortOrder := query.Get("sort")
	raw := query.Get("raw")

	// Validation
	if link == "" && token == "" {
		sendError(w, "Please provide show token or link")
		return
	}

	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "shows")) {
		sendError(w, "Please provide valid show link")
		return
	}

	finalToken := token
	if finalToken == "" {
		finalToken = utils.TokenFromLink(link)
	}

	result, err := h.client.Request(config.Endpoints.Show.ShowDetails, map[string]string{
		"token":         finalToken,
		"type":          "show",
		"season_number": seasonNumber,
		"sort_order":    sortOrder,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch show details")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.ShowPayload(result)
	sendSuccess(w, "✅ Show details fetched successfully", data)
}

// GetEpisodes - GET /show/episodes
func (h *ShowHandler) GetEpisodes(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	showID := query.Get("id")
	seasonNumber := query.Get("season")
	page := query.Get("page")
	sortOrder := query.Get("sort")
	raw := query.Get("raw")

	// Validation
	if showID == "" {
		sendError(w, "Please provide show id")
		return
	}

	result, err := h.client.RequestArray(config.Endpoints.Show.Episodes, map[string]string{
		"show_id":       showID,
		"season_number": seasonNumber,
		"p":             page,
		"sort_order":    sortOrder,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch episodes")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	episodes := make([]interface{}, 0)
	for _, ep := range result {
		episodes = append(episodes, payloads.EpisodeDetailPayload(ep))
	}

	sendSuccess(w, "✅ Episodes fetched successfully", episodes)
}

// GetEpisode - GET /show/episode
func (h *ShowHandler) GetEpisode(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	token := query.Get("token")
	link := query.Get("link")
	seasonNumber := query.Get("season")
	sortOrder := query.Get("sort")
	raw := query.Get("raw")

	// Validation
	if link == "" && token == "" {
		sendError(w, "Please provide episode token or link")
		return
	}

	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "shows")) {
		sendError(w, "Please provide valid episode link")
		return
	}

	finalToken := token
	if finalToken == "" {
		finalToken = utils.TokenFromLink(link)
	}

	result, err := h.client.Request(config.Endpoints.Show.EpisodeDetails, map[string]string{
		"token":         finalToken,
		"type":          "episode",
		"season_number": seasonNumber,
		"sort_order":    sortOrder,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch episode details")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.EpisodePayload(result)
	sendSuccess(w, "✅ Episode details fetched successfully", data)
}
