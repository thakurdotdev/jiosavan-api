package handlers

import (
	"net/http"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/internal/models"
)

// Home handler - GET /
func Home(w http.ResponseWriter, r *http.Request) {
	response := models.SuccessResponse(
		"Welcome to Jiosavan API",
		nil,
	)
	response.Data = nil // Explicitly set data to nil to match TypeScript

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "Success",
		"message": "Welcome to Jiosavan API",
	})
}
