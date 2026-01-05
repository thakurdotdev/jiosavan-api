package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/constants"
)

// Client handles API requests to JioSaavn
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new API client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{},
	}
}

// Request makes a request to the JioSaavn API
func (c *Client) Request(path string, query map[string]string, isVersion4 bool) (map[string]interface{}, error) {
	// Build query parameters
	params := url.Values{}
	params.Set("_format", "json")
	params.Set("_marker", "0")
	params.Set("ctx", "web6dot0")

	if isVersion4 {
		params.Set("api_version", "4")
	}

	// Add custom query parameters
	for key, value := range query {
		if value != "" {
			params.Set(key, value)
		}
	}

	// Build full URL
	fullURL := fmt.Sprintf("%s?__call=%s&%s", config.URLs.BaseURL, path, params.Encode())

	// Get language from params for cookie
	langs := params.Get("language")
	if langs == "" {
		langs = "hindi"
	}

	// Create request
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	// Set headers
	req.Header.Set("User-Agent", constants.GetRandomUserAgent())
	req.Header.Set("Cookie", fmt.Sprintf("L=%s; gdpr_acceptance=true; DL=english", langs))

	// Make request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parse JSON
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		// Try parsing as array
		var arrResult []interface{}
		if err := json.Unmarshal(body, &arrResult); err != nil {
			return nil, err
		}
		return map[string]interface{}{"data": arrResult}, nil
	}

	return result, nil
}

// RequestArray makes a request that returns an array
func (c *Client) RequestArray(path string, query map[string]string, isVersion4 bool) ([]map[string]interface{}, error) {
	params := url.Values{}
	params.Set("_format", "json")
	params.Set("_marker", "0")
	params.Set("ctx", "web6dot0")

	if isVersion4 {
		params.Set("api_version", "4")
	}

	for key, value := range query {
		if value != "" {
			params.Set(key, value)
		}
	}

	fullURL := fmt.Sprintf("%s?__call=%s&%s", config.URLs.BaseURL, path, params.Encode())

	langs := params.Get("language")
	if langs == "" {
		langs = "hindi"
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", constants.GetRandomUserAgent())
	req.Header.Set("Cookie", fmt.Sprintf("L=%s; gdpr_acceptance=true; DL=english", langs))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

// RequestRaw makes a request and returns raw bytes
func (c *Client) RequestRaw(path string, query map[string]string, isVersion4 bool) ([]byte, error) {
	params := url.Values{}
	params.Set("_format", "json")
	params.Set("_marker", "0")
	params.Set("ctx", "web6dot0")

	if isVersion4 {
		params.Set("api_version", "4")
	}

	for key, value := range query {
		if value != "" {
			params.Set(key, value)
		}
	}

	fullURL := fmt.Sprintf("%s?__call=%s&%s", config.URLs.BaseURL, path, params.Encode())

	langs := params.Get("language")
	if langs == "" {
		langs = "hindi"
	}

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", constants.GetRandomUserAgent())
	req.Header.Set("Cookie", fmt.Sprintf("L=%s; gdpr_acceptance=true; DL=english", langs))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}
