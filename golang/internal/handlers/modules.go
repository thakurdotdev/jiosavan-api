package handlers

import (
	"net/http"

	"github.com/thakur/jiosavan-api/internal/payloads"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// ModulesHandler handles modules routes
type ModulesHandler struct {
	client *api.Client
}

// NewModulesHandler creates a new modules handler
func NewModulesHandler(client *api.Client) *ModulesHandler {
	return &ModulesHandler{client: client}
}

// GetModules - GET /modules
func (h *ModulesHandler) GetModules(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	lang := query.Get("lang")
	mini := query.Get("mini")
	raw := query.Get("raw")

	result, err := h.client.Request(config.Endpoints.Modules.LaunchData, map[string]string{
		"language": utils.ValidLangs(lang),
	}, true)

	if err != nil {
		sendError(w, "Something went wrong")
		return
	}

	if _, hasError := result["error"]; hasError {
		sendError(w, "Something went wrong")
		return
	}

	if utils.ParseBool(raw) {
		sendJSON(w, 200, result)
		return
	}

	data := payloads.ModulesPayload(result, utils.ParseBool(mini))
	sendSuccess(w, "✅ Home Data fetched successfully", data)
}
