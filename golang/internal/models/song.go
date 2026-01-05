package models

// SongResponse represents a song in the API response
type SongResponse struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Subtitle         string      `json:"subtitle"`
	HeaderDesc       string      `json:"header_desc"`
	Type             string      `json:"type"`
	URL              string      `json:"url"`
	Image            interface{} `json:"image"`
	Language         string      `json:"language"`
	Year             int         `json:"year"`
	PlayCount        int         `json:"play_count"`
	Explicit         bool        `json:"explicit"`
	List             string      `json:"list"`
	ListType         string      `json:"list_type"`
	ListCount        int         `json:"list_count"`
	Music            string      `json:"music"`
	Song             string      `json:"song,omitempty"`
	Album            string      `json:"album"`
	AlbumID          string      `json:"album_id"`
	AlbumURL         string      `json:"album_url"`
	Label            string      `json:"label"`
	LabelURL         string      `json:"label_url"`
	Origin           string      `json:"origin"`
	IsDolbyContent   bool        `json:"is_dolby_content"`
	Is320Kbps        bool        `json:"320kbps"`
	DownloadURL      interface{} `json:"download_url"`
	Duration         int         `json:"duration"`
	Rights           interface{} `json:"rights"`
	HasLyrics        bool        `json:"has_lyrics"`
	LyricsID         string      `json:"lyrics_id,omitempty"`
	LyricsSnippet    string      `json:"lyrics_snippet"`
	Starred          bool        `json:"starred"`
	CopyrightText    string      `json:"copyright_text"`
	ArtistMap        interface{} `json:"artist_map"`
	ReleaseDate      string      `json:"release_date,omitempty"`
	Vcode            string      `json:"vcode"`
	Vlink            string      `json:"vlink"`
	TrillerAvailable bool        `json:"triller_available"`
}

// SongObjResponse represents song(s) with optional modules
type SongObjResponse struct {
	Songs   []interface{} `json:"songs"`
	Modules interface{}   `json:"modules,omitempty"`
}

// SongModulesResponse represents song-related modules
type SongModulesResponse struct {
	Recommend          *ModuleInfo `json:"recommend,omitempty"`
	CurrentlyTrending  *ModuleInfo `json:"currently_trending,omitempty"`
	SongsBySameArtists *ModuleInfo `json:"songs_by_same_artists,omitempty"`
	SongsBySameActors  *ModuleInfo `json:"songs_by_same_actors,omitempty"`
	Artists            *ModuleInfo `json:"artists,omitempty"`
}

// ModuleInfo represents module metadata
type ModuleInfo struct {
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Source   string            `json:"source"`
	Position int               `json:"position"`
	Params   map[string]string `json:"params,omitempty"`
}
