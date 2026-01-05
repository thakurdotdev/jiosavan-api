package handlers

import (
	"fmt"
	"net/http"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// RadioHandler handles radio routes
type RadioHandler struct {
	client *api.Client
}

// NewRadioHandler creates a new radio handler
func NewRadioHandler(client *api.Client) *RadioHandler {
	return &RadioHandler{client: client}
}

// CreateStation - GET /radio/create/featured, /radio/create/artist, /radio/create/entity
// Also handles: /radio/featured, /radio/artist, /radio/entity
func (h *RadioHandler) CreateStation(w http.ResponseWriter, r *http.Request, stationType string) {
	query := r.URL.Query()

	songID := query.Get("song_id")
	artistID := query.Get("artist_id")
	entityID := query.Get("id")
	entityType := query.Get("type")
	name := query.Get("name")
	q := query.Get("q")
	mode := query.Get("mode")
	lang := query.Get("lang")
	raw := query.Get("raw")

	// Validation
	if stationType == "entity" {
		if entityID == "" {
			sendError(w, "Radio Station ID is Required!")
			return
		}
		if entityType == "" {
			sendError(w, "Radio Station Type is Required!")
			return
		}
	} else {
		if name == "" {
			sendError(w, "Radio Station Name is Required!")
			return
		}
	}

	// Determine endpoint
	var endpoint string
	switch stationType {
	case "featured":
		endpoint = config.Endpoints.Radio.Featured
	case "artist":
		endpoint = config.Endpoints.Radio.Artist
	case "entity":
		endpoint = config.Endpoints.Radio.Entity
	}

	queryStr := q
	if queryStr == "" {
		queryStr = name
	}

	// Make API request
	result, err := h.client.Request(endpoint, map[string]string{
		"pid":         songID,
		"artistid":    artistID,
		"entity_id":   entityID,
		"entity_type": entityType,
		"name":        name,
		"query":       queryStr,
		"mode":        mode,
		"language":    utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Failed to create radio station")
		return
	}

	// Check for error in response
	if errVal := result["error"]; errVal != nil {
		switch e := errVal.(type) {
		case string:
			sendError(w, e)
		case map[string]interface{}:
			if msg, ok := e["msg"].(string); ok {
				sendError(w, msg)
			} else {
				sendError(w, "Failed to create radio station")
			}
		default:
			sendError(w, "Failed to create radio station")
		}
		return
	}

	stationID := ""
	if sid, ok := result["stationid"].(string); ok {
		stationID = sid
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, stationID)
		return
	}

	stationTypeName := stationType
	if len(stationTypeName) > 0 {
		stationTypeName = string(stationTypeName[0]-32) + stationTypeName[1:]
	}

	sendSuccess(w, fmt.Sprintf("✅ %s Radio Station Created Successfully!", stationTypeName), map[string]interface{}{
		"station_id": stationID,
	})
}

// GetSongs - GET /radio/songs
func (h *RadioHandler) GetSongs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	stationID := query.Get("id")
	n := query.Get("n")
	raw := query.Get("raw")
	mini := query.Get("mini")

	if n == "" {
		n = "10"
	}

	if stationID == "" {
		sendError(w, "Radio Station ID is Required!")
		return
	}

	result, err := h.client.Request(config.Endpoints.Radio.Songs, map[string]string{
		"stationid": stationID,
		"k":         n,
	}, true)

	if err != nil {
		sendError(w, "Failed to fetch radio songs")
		return
	}

	if errVal := result["error"]; errVal != nil {
		if errStr, ok := errVal.(string); ok {
			sendError(w, errStr)
		} else {
			sendError(w, "Failed to fetch radio songs")
		}
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.RadioSongsPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Radio Station Songs Fetched Successfully!", data)
}
