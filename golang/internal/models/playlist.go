package models

// PlaylistResponse represents a playlist in the API response
type PlaylistResponse struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	Subtitle      string        `json:"subtitle"`
	HeaderDesc    string        `json:"header_desc"`
	Type          string        `json:"type"`
	URL           string        `json:"url"`
	Image         interface{}   `json:"image"`
	Language      string        `json:"language"`
	Year          int           `json:"year"`
	PlayCount     int           `json:"play_count"`
	Explicit      bool          `json:"explicit"`
	ListCount     int           `json:"list_count"`
	ListType      string        `json:"list_type"`
	UserID        string        `json:"user_id"`
	IsMovie       bool          `json:"is_movie"`
	LastUpdated   string        `json:"last_updated"`
	Username      string        `json:"username"`
	Firstname     string        `json:"firstname"`
	Lastname      string        `json:"lastname"`
	Followercount int           `json:"follower_count"`
	UID           string        `json:"uid"`
	SongCount     int           `json:"song_count"`
	FanCount      int           `json:"fan_count"`
	Shares        int           `json:"shares"`
	Artists       interface{}   `json:"artists"`
	Songs         []interface{} `json:"songs,omitempty"`
	Modules       interface{}   `json:"modules,omitempty"`
}
