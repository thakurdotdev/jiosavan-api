package models

// ShowResponse represents a show in the API response
type ShowResponse struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Subtitle    string        `json:"subtitle"`
	HeaderDesc  string        `json:"header_desc"`
	Type        string        `json:"type"`
	URL         string        `json:"url"`
	Image       interface{}   `json:"image"`
	Language    string        `json:"language"`
	Year        int           `json:"year"`
	PlayCount   int           `json:"play_count"`
	Explicit    bool          `json:"explicit"`
	SquareImage interface{}   `json:"square_image"`
	Description string        `json:"description"`
	LabelID     string        `json:"label_id"`
	Label       string        `json:"label"`
	LabelURL    string        `json:"label_url"`
	ShowType    string        `json:"show_type"`
	Episodes    []interface{} `json:"episodes,omitempty"`
	Seasons     []interface{} `json:"seasons,omitempty"`
}

// EpisodeResponse represents an episode in the API response
type EpisodeResponse struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Subtitle      string      `json:"subtitle"`
	HeaderDesc    string      `json:"header_desc"`
	Type          string      `json:"type"`
	URL           string      `json:"url"`
	Image         interface{} `json:"image"`
	Language      string      `json:"language"`
	Year          int         `json:"year"`
	PlayCount     int         `json:"play_count"`
	Explicit      bool        `json:"explicit"`
	Duration      int         `json:"duration"`
	Description   string      `json:"description"`
	ShowID        string      `json:"show_id"`
	ShowTitle     string      `json:"show_title"`
	ShowURL       string      `json:"show_url"`
	Season        int         `json:"season"`
	EpisodeNumber int         `json:"episode_number"`
	ReleaseDate   string      `json:"release_date"`
	SquareImage   interface{} `json:"square_image"`
	Label         string      `json:"label"`
	LabelID       string      `json:"label_id"`
	LabelURL      string      `json:"label_url"`
	DownloadURL   interface{} `json:"download_url"`
}
