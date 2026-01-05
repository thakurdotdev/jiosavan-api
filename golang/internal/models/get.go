package models

// ModulesResponse represents the modules/launch data response
type ModulesResponse struct {
	History      []interface{} `json:"history,omitempty"`
	NewTrending  []interface{} `json:"new_trending,omitempty"`
	TopPlaylists []interface{} `json:"top_playlists,omitempty"`
	NewAlbums    []interface{} `json:"new_albums,omitempty"`
	Charts       []interface{} `json:"charts,omitempty"`
	Radio        []interface{} `json:"radio,omitempty"`
	ArtistRecos  []interface{} `json:"artist_recos,omitempty"`
	CityMod      []interface{} `json:"city_mod,omitempty"`
	TagMixes     []interface{} `json:"tag_mixes,omitempty"`
	TopShows     []interface{} `json:"top_shows,omitempty"`
	Discover     []interface{} `json:"discover,omitempty"`
	PromoVxData  []interface{} `json:"promo_vx_data_116,omitempty"`
	Modules      interface{}   `json:"modules,omitempty"`
}

// TrendingResponse represents a trending item
type TrendingResponse struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Subtitle string      `json:"subtitle"`
	Type     string      `json:"type"`
	Image    interface{} `json:"image"`
	URL      string      `json:"url"`
	Explicit bool        `json:"explicit"`
}

// LyricsResponse represents lyrics response
type LyricsResponse struct {
	Lyrics          string `json:"lyrics"`
	LyricsID        string `json:"lyrics_id,omitempty"`
	Snippet         string `json:"snippet,omitempty"`
	LyricsCopyright string `json:"lyrics_copyright,omitempty"`
}

// FooterDetailsResponse represents footer details
type FooterDetailsResponse struct {
	Playlist []interface{} `json:"playlist,omitempty"`
	Album    []interface{} `json:"album,omitempty"`
	Artist   []interface{} `json:"artist,omitempty"`
}

// LabelResponse represents a label details response
type LabelResponse struct {
	LabelID   string        `json:"label_id"`
	Name      string        `json:"name"`
	Image     interface{}   `json:"image"`
	TopSongs  []interface{} `json:"top_songs,omitempty"`
	TopAlbums []interface{} `json:"top_albums,omitempty"`
	URLs      interface{}   `json:"urls,omitempty"`
}

// MixResponse represents a mix details response
type MixResponse struct {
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
	SongCount     int           `json:"song_count"`
	FanCount      int           `json:"fan_count"`
	FollowerCount int           `json:"follower_count"`
	Songs         []interface{} `json:"songs,omitempty"`
}
