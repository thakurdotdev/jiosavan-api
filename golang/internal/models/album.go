package models

// AlbumResponse represents an album in the API response
type AlbumResponse struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Subtitle          string        `json:"subtitle"`
	HeaderDesc        string        `json:"header_desc"`
	Type              string        `json:"type"`
	URL               string        `json:"url"`
	Image             interface{}   `json:"image"`
	Language          string        `json:"language"`
	Year              int           `json:"year"`
	PlayCount         int           `json:"play_count"`
	Explicit          bool          `json:"explicit"`
	List              string        `json:"list"`
	ListType          string        `json:"list_type"`
	ListCount         int           `json:"list_count"`
	SongCount         int           `json:"song_count"`
	PrimaryArtistID   string        `json:"primary_artist_id"`
	PrimaryArtistName string        `json:"primary_artist_name"`
	PrimaryArtistURL  string        `json:"primary_artist_url"`
	ReleaseDate       string        `json:"release_date,omitempty"`
	LabelURL          string        `json:"label_url,omitempty"`
	Songs             []interface{} `json:"songs,omitempty"`
	Modules           interface{}   `json:"modules,omitempty"`
}
