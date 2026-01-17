package middleware

import (
	"bytes"
	"net/http"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/pkg/utils"
)

// CamelCase middleware converts response keys to camelCase when ?camel query param is present
func CamelCase(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if camel query param is present
		if _, hasCamel := r.URL.Query()["camel"]; !hasCamel {
			next.ServeHTTP(w, r)
			return
		}

		// Create a new response writer that doesn't write directly
		captureWriter := &captureResponseWriter{
			ResponseWriter: w,
			body:           &bytes.Buffer{},
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(captureWriter, r)

		// Check if content type is JSON
		contentType := captureWriter.Header().Get("Content-Type")
		if contentType == "" || contentType != "application/json" {
			// Not JSON, write original response
			w.WriteHeader(captureWriter.statusCode)
			w.Write(captureWriter.body.Bytes())
			return
		}

		// Parse JSON
		var data interface{}
		if err := json.Unmarshal(captureWriter.body.Bytes(), &data); err != nil {
			// Failed to parse, write original response
			w.WriteHeader(captureWriter.statusCode)
			w.Write(captureWriter.body.Bytes())
			return
		}

		// Convert to camelCase
		camelData := utils.ToCamelCase(data)

		// Write camelCase response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(captureWriter.statusCode)
		json.NewEncoder(w).Encode(camelData)
	})
}

type captureResponseWriter struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (crw *captureResponseWriter) Write(b []byte) (int, error) {
	return crw.body.Write(b)
}

func (crw *captureResponseWriter) WriteHeader(statusCode int) {
	crw.statusCode = statusCode
}
