package handlers

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// GetHandler handles get routes
type GetHandler struct {
	client *api.Client
}

// NewGetHandler creates a new get handler
func NewGetHandler(client *api.Client) *GetHandler {
	return &GetHandler{client: client}
}

// GetTrending - GET /get/trending
func (h *GetHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	entityType := query.Get("type")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	// Validation
	if entityType != "" && entityType != "song" && entityType != "album" && entityType != "playlist" {
		sendError(w, "Invalid entity type")
		return
	}

	validLang := utils.ValidLangs(lang)
	if validLang != "" {
		parts := strings.Split(validLang, ",")
		validLang = parts[0]
	}

	// Make API request
	result, err := h.client.RequestArray(config.Endpoints.Get.Trending, map[string]string{
		"entity_type":     entityType,
		"entity_language": validLang,
	}, true)

	if err != nil || len(result) == 0 {
		// Try without entity_type
		result, err = h.client.RequestArray(config.Endpoints.Get.Trending, map[string]string{
			"entity_language": validLang,
		}, true)

		if err != nil || len(result) == 0 {
			sendError(w, "Failed to fetch trending items")
			return
		}

		// Filter by entity type if specified
		if entityType != "" {
			filtered := make([]map[string]interface{}, 0)
			for _, item := range result {
				if item["type"] == entityType {
					filtered = append(filtered, item)
				}
			}
			result = filtered
		}

		if len(result) == 0 {
			sendError(w, "Failed to fetch trending items")
			return
		}
	}

	// Return raw if requested
	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	// Transform and return
	data := payloads.TrendingPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Currently Trending fetched successfully", data)
}

// GetFeaturedPlaylists - GET /get/featured-playlists
func (h *GetHandler) GetFeaturedPlaylists(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "featured-playlists", config.Endpoints.Get.FeaturedPlaylists)
}

// GetCharts - GET /get/charts
func (h *GetHandler) GetCharts(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "charts", config.Endpoints.Get.Charts)
}

// GetTopShows - GET /get/top-shows
func (h *GetHandler) GetTopShows(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "top-shows", config.Endpoints.Get.TopShows)
}

// GetTopArtists - GET /get/top-artists
func (h *GetHandler) GetTopArtists(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "top-artists", config.Endpoints.Get.TopArtists)
}

// GetTopAlbums - GET /get/top-albums
func (h *GetHandler) GetTopAlbums(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "top-albums", config.Endpoints.Get.TopAlbums)
}

// GetFeaturedStations - GET /get/featured-stations
func (h *GetHandler) GetFeaturedStations(w http.ResponseWriter, r *http.Request) {
	h.getGeneric(w, r, "featured-stations", config.Endpoints.Get.FeaturedStations)
}

func (h *GetHandler) getGeneric(w http.ResponseWriter, r *http.Request, pathName, endpoint string) {
	query := r.URL.Query()

	page := query.Get("page")
	n := query.Get("n")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if page == "" {
		page = "1"
	}
	if n == "" {
		n = "20"
	}

	// Make API request (could be array or object depending on endpoint)
	if pathName == "charts" || pathName == "featured-stations" {
		result, err := h.client.RequestArray(endpoint, map[string]string{
			"p":         page,
			"n":         n,
			"languages": utils.ValidLangs(lang),
		}, true)

		if err != nil || len(result) == 0 {
			sendError(w, fmt.Sprintf("Failed to fetch %s", formatPathName(pathName)))
			return
		}

		if utils.ParseBool(raw) {
			sendJSON(w, 200, result)
			return
		}

		var data interface{}
		if pathName == "charts" {
			items := make([]interface{}, 0)
			for _, item := range result {
				if utils.ParseBool(mini) {
					items = append(items, payloads.MiniPayload(item))
				} else {
					items = append(items, payloads.ChartPayload(item))
				}
			}
			data = items
		} else {
			items := make([]interface{}, 0)
			for _, item := range result {
				items = append(items, payloads.RadioPayload(item))
			}
			data = items
		}

		sendSuccess(w, fmt.Sprintf("✅ %s fetched successfully", formatPathName(pathName)), data)
		return
	}

	result, err := h.client.Request(endpoint, map[string]string{
		"p":         page,
		"n":         n,
		"languages": utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, fmt.Sprintf("Failed to fetch %s", formatPathName(pathName)))
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	var data interface{}
	switch pathName {
	case "featured-playlists":
		data = payloads.FeaturedPlaylistsPayload(result, utils.ParseBool(mini))
	case "top-shows":
		data = payloads.TopShowsPayload(result)
	case "top-artists":
		data = payloads.TopArtistsPayload(result)
	case "top-albums":
		data = payloads.TopAlbumsPayload(result, utils.ParseBool(mini))
	}

	sendSuccess(w, fmt.Sprintf("✅ %s fetched successfully", formatPathName(pathName)), data)
}

func formatPathName(path string) string {
	parts := strings.Split(path, "-")
	for i, p := range parts {
		parts[i] = strings.Title(p)
	}
	return strings.Join(parts, " ")
}

// GetActorTopSongs - GET /get/actor-top-songs
func (h *GetHandler) GetActorTopSongs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	actorID := query.Get("actor_id")
	songID := query.Get("song_id")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if actorID == "" {
		sendError(w, "Actor ID(s) param is required")
		return
	}
	if songID == "" {
		sendError(w, "Song ID param is required")
		return
	}

	result, err := h.client.RequestArray(config.Endpoints.Get.ActorTopSongs, map[string]string{
		"actor_ids": actorID,
		"song_id":   songID,
		"language":  utils.ValidLangs(lang),
	}, true)

	if err != nil || len(result) == 0 {
		sendError(w, "Failed to fetch actor top songs, please provide a valid ID(s)")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	songs := make([]interface{}, 0)
	for _, s := range result {
		songs = append(songs, payloads.SongPayload(s, utils.ParseBool(mini)))
	}

	sendSuccess(w, "✅ Actor Top Songs fetched successfully", songs)
}

// GetLyrics - GET /get/lyrics
func (h *GetHandler) GetLyrics(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	id := query.Get("id")
	raw := query.Get("raw")

	if id == "" {
		sendError(w, "Songs/Lyrics ID is required")
		return
	}

	result, err := h.client.Request(config.Endpoints.Get.Lyrics, map[string]string{
		"lyrics_id": id,
	}, true)

	if err != nil {
		sendError(w, "Invalid ID or Lyrics not available for the song")
		return
	}

	if result["lyrics"] == nil || result["lyrics"] == "" {
		sendError(w, "Invalid ID or Lyrics not available for the song")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	sendSuccess(w, "✅ Footer Details fetched successfully", result)
}

// GetMix - GET /get/mix
func (h *GetHandler) GetMix(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	token := query.Get("token")
	link := query.Get("link")
	page := query.Get("page")
	n := query.Get("n")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if n == "" {
		n = "20"
	}

	if link == "" && token == "" {
		sendError(w, "Please provide a valid token or link")
		return
	}
	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "mix")) {
		sendError(w, "Please provide a valid link")
		return
	}

	finalToken := token
	if finalToken == "" {
		finalToken = utils.TokenFromLink(link)
	}

	result, err := h.client.Request(config.Endpoints.Get.MixDetails, map[string]string{
		"token":    finalToken,
		"type":     "mix",
		"p":        page,
		"n":        n,
		"language": utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch mix details, please provide a valid token or link")
		return
	}

	if result["id"] == nil || result["id"] == "" {
		sendError(w, "Failed to fetch mix details, please provide a valid token or link")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.MixPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Mix Details fetched successfully", data)
}

// GetLabel - GET /get/label
func (h *GetHandler) GetLabel(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	token := query.Get("token")
	link := query.Get("link")
	page := query.Get("page")
	nSong := query.Get("n_song")
	nAlbum := query.Get("n_album")
	cat := query.Get("cat")
	sort := query.Get("sort")
	lang := query.Get("lang")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if nSong == "" {
		nSong = "10"
	}
	if nAlbum == "" {
		nAlbum = "10"
	}

	if link == "" && token == "" {
		sendError(w, "Please provide a token or a link")
		return
	}
	if link != "" && !(utils.IsJioSaavnLink(link) && strings.Contains(link, "label")) {
		sendError(w, "Please provide a valid link")
		return
	}

	finalToken := token
	if finalToken == "" {
		finalToken = utils.TokenFromLink(link)
	}

	result, err := h.client.Request(config.Endpoints.Get.LabelDetails, map[string]string{
		"token":      finalToken,
		"type":       "label",
		"p":          page,
		"n_song":     nSong,
		"n_album":    nAlbum,
		"category":   cat,
		"sort_order": sort,
		"language":   utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch label details, please provide a valid token or link")
		return
	}

	if result["labelId"] == nil || result["labelId"] == "" {
		sendError(w, "Failed to fetch label details, please provide a valid token or link")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.LabelPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Label Details fetched successfully", data)
}

// GetFooterDetails - GET /get/footer-details
func (h *GetHandler) GetFooterDetails(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	lang := query.Get("lang")
	page := query.Get("page")
	n := query.Get("n")
	raw := query.Get("raw")

	if lang == "" {
		sendError(w, "Language param is required")
		return
	}

	validLang := utils.ValidLangs(lang)
	if validLang != "" {
		parts := strings.Split(validLang, ",")
		validLang = parts[0]
	} else {
		validLang = "hindi"
	}

	result, err := h.client.Request(config.Endpoints.Get.FooterDetails, map[string]string{
		"language": validLang,
		"p":        page,
		"n":        n,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch footer details")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	sendSuccess(w, "✅ Footer Details fetched successfully", result)
}

// GetMegaMenu - GET /get/mega-menu
func (h *GetHandler) GetMegaMenu(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	entity := query.Get("entity")
	lang := query.Get("lang")
	raw := query.Get("raw")

	isEntity := "false"
	if utils.ParseBool(entity) {
		isEntity = "true"
	}

	result, err := h.client.Request(config.Endpoints.Get.MegaMenu, map[string]string{
		"is_entity_page": isEntity,
		"language":       utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch mega menu")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.MegaMenuPayload(result)
	sendSuccess(w, "✅ Mega Menu Details fetched successfully", data)
}
