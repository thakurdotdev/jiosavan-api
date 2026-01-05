package models

// ArtistMapResponse represents the artist map in responses
type ArtistMapResponse struct {
	PrimaryArtists  []ArtistMiniResponse `json:"primary_artists"`
	FeaturedArtists []ArtistMiniResponse `json:"featured_artists"`
	Artists         []ArtistMiniResponse `json:"artists"`
}

// ArtistMiniResponse represents a minimal artist entry
type ArtistMiniResponse struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Role  string      `json:"role"`
	Image interface{} `json:"image"`
	Type  string      `json:"type"`
	URL   string      `json:"url"`
}

// ArtistResponse represents a full artist in the API response
type ArtistResponse struct {
	ID                      string      `json:"id"`
	Name                    string      `json:"name"`
	Subtitle                string      `json:"subtitle"`
	Image                   interface{} `json:"image"`
	FollowerCount           int         `json:"follower_count"`
	Type                    string      `json:"type"`
	IsVerified              bool        `json:"is_verified"`
	DominantLanguage        string      `json:"dominant_language"`
	DominantType            string      `json:"dominant_type"`
	Bio                     interface{} `json:"bio"`
	DOB                     string      `json:"dob"`
	FB                      string      `json:"fb"`
	Twitter                 string      `json:"twitter"`
	Wiki                    string      `json:"wiki"`
	URLs                    interface{} `json:"urls"`
	AvailableLanguages      []string    `json:"available_languages"`
	FanCount                int         `json:"fan_count"`
	IsRadioPresent          bool        `json:"is_radio_present"`
	TopSongs                interface{} `json:"top_songs,omitempty"`
	TopAlbums               interface{} `json:"top_albums,omitempty"`
	DedicatedArtistPlaylist interface{} `json:"dedicated_artist_playlist,omitempty"`
	FeaturedArtistPlaylist  interface{} `json:"featured_artist_playlist,omitempty"`
	Singles                 interface{} `json:"singles,omitempty"`
	LatestRelease           interface{} `json:"latest_release,omitempty"`
	Modules                 interface{} `json:"modules,omitempty"`
}

// ArtistSongsOrAlbumsResponse represents artist's songs or albums response
type ArtistSongsOrAlbumsResponse struct {
	Total    int           `json:"total"`
	LastPage bool          `json:"last_page"`
	Results  []interface{} `json:"results"`
}
