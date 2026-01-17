package handlers

import (
	"fmt"
	"net/http"
	"strings"

	json "github.com/goccy/go-json"
)

// Ping handler - GET /ping
func Ping(w http.ResponseWriter, r *http.Request) {
	var text strings.Builder

	text.WriteString("Pong! 🏓\n")
	text.WriteString(fmt.Sprintf("\nurl: %s\n\nheaders:\n", r.URL.String()))

	for key, values := range r.Header {
		text.WriteString(fmt.Sprintf("\n%s: %s", key, strings.Join(values, ", ")))
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(text.String()))
}

// Helper to send JSON response
func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// Helper to send error response
func sendError(w http.ResponseWriter, message string) {
	sendJSON(w, 400, map[string]interface{}{
		"status":  "Failed",
		"message": fmt.Sprintf("❌ %s", message),
		"data":    nil,
	})
}

// Helper to send success response
func sendSuccess(w http.ResponseWriter, message string, data interface{}) {
	sendJSON(w, 200, map[string]interface{}{
		"status":  "Success",
		"message": message,
		"data":    data,
	})
}
