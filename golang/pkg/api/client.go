package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/pkg/config"
	"github.com/thakur/jiosavan-api/pkg/constants"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		MaxConnsPerHost:     100,
		IdleConnTimeout:     90 * time.Second,
		DisableCompression:  false,
		ForceAttemptHTTP2:   true,
	}

	return &Client{
		httpClient: &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
		},
	}
}

func (c *Client) Request(path string, query map[string]string, isVersion4 bool) (map[string]interface{}, error) {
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

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		var arrResult []interface{}
		if err := json.Unmarshal(body, &arrResult); err != nil {
			return nil, err
		}
		return map[string]interface{}{"data": arrResult}, nil
	}

	return result, nil
}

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
	req.Header.Set("Accept-Encoding", "gzip, deflate")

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
