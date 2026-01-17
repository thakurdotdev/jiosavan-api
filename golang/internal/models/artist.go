package models

type ArtistMapResponse struct {
	PrimaryArtists  []ArtistMiniResponse `json:"primary_artists"`
	FeaturedArtists []ArtistMiniResponse `json:"featured_artists"`
	Artists         []ArtistMiniResponse `json:"artists"`
}

type ArtistMiniResponse struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Role  string      `json:"role"`
	Image interface{} `json:"image"`
	Type  string      `json:"type"`
	URL   string      `json:"url"`
}

type ArtistResponse struct {
	ID                      string                  `json:"id"`
	Name                    string                  `json:"name"`
	Subtitle                string                  `json:"subtitle"`
	Image                   interface{}             `json:"image"`
	FollowerCount           int                     `json:"follower_count"`
	Type                    string                  `json:"type"`
	IsVerified              bool                    `json:"is_verified"`
	DominantLanguage        string                  `json:"dominant_language"`
	DominantType            string                  `json:"dominant_type"`
	TopSongs                []interface{}           `json:"top_songs"`
	TopAlbums               []interface{}           `json:"top_albums"`
	DedicatedArtistPlaylist []interface{}           `json:"dedicated_artist_playlist"`
	FeaturedArtistPlaylist  []interface{}           `json:"featured_artist_playlist"`
	Singles                 []interface{}           `json:"singles"`
	LatestRelease           []interface{}           `json:"latest_release"`
	SimilarArtists          []SimilarArtistResponse `json:"similar_artists"`
	IsRadioPresent          bool                    `json:"is_radio_present"`
	Bio                     []ArtistBio             `json:"bio"`
	DOB                     string                  `json:"dob"`
	FB                      string                  `json:"fb"`
	Twitter                 string                  `json:"twitter"`
	Wiki                    string                  `json:"wiki"`
	URLs                    interface{}             `json:"urls"`
	AvailableLanguages      []string                `json:"available_languages"`
	FanCount                int                     `json:"fan_count"`
	IsFollowed              bool                    `json:"is_followed"`
	Modules                 *ArtistModulesResponse  `json:"modules,omitempty"`
}

type ArtistBio struct {
	Title    string `json:"title"`
	Text     string `json:"text"`
	Sequence int    `json:"sequence"`
}

type SimilarArtistResponse struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Roles           map[string]string `json:"roles"`
	Aka             string            `json:"aka"`
	FB              string            `json:"fb"`
	Twitter         string            `json:"twitter"`
	Wiki            string            `json:"wiki"`
	Similar         []SimilarItem     `json:"similar"`
	DOB             string            `json:"dob"`
	Image           interface{}       `json:"image"`
	SearchKeywords  string            `json:"search_keywords"`
	PrimaryArtistID string            `json:"primary_artist_id"`
	Languages       map[string]string `json:"languages"`
	URL             string            `json:"url"`
	Type            string            `json:"type"`
	IsRadioPresent  bool              `json:"is_radio_present"`
	DominantType    string            `json:"dominant_type"`
}

type SimilarItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ArtistModulesResponse struct {
	TopSongs                 *ArtistModuleInfo `json:"top_songs,omitempty"`
	LatestRelease            *ArtistModuleInfo `json:"latest_release,omitempty"`
	TopAlbums                *ArtistModuleInfo `json:"top_albums,omitempty"`
	DedicatedArtistPlaylist  *ArtistModuleInfo `json:"dedicated_artist_playlist,omitempty"`
	FeaturedArtistPlaylist   *ArtistModuleInfo `json:"featured_artist_playlist,omitempty"`
	Singles                  *ArtistModuleInfo `json:"singles,omitempty"`
	SimilarArtists           *ArtistModuleInfo `json:"similar_artists,omitempty"`
}

type ArtistModuleInfo struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Source   string `json:"source"`
	Position int    `json:"position"`
}

type ArtistSongResponse struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	URL       string      `json:"url"`
	Type      string      `json:"type"`
	Image     interface{} `json:"image"`
	Subtitle  string      `json:"subtitle"`
	Language  string      `json:"language"`
	Year      int         `json:"year"`
	PlayCount int         `json:"play_count"`
	Explicit  bool        `json:"explicit"`
	ListCount int         `json:"list_count"`
	ListType  string      `json:"list_type"`
	ArtistMap interface{} `json:"artist_map"`
	Query     string      `json:"query,omitempty"`
	SongCount int         `json:"song_count,omitempty"`
	Text      string      `json:"text,omitempty"`
	Music     string      `json:"music,omitempty"`
}

type ArtistSongsOrAlbumsResponse struct {
	ID               string                  `json:"id"`
	Name             string                  `json:"name"`
	Image            interface{}             `json:"image"`
	FollowerCount    int                     `json:"follower_count"`
	Type             string                  `json:"type"`
	IsVerified       bool                    `json:"is_verified"`
	DominantLanguage string                  `json:"dominant_language"`
	DominantType     string                  `json:"dominant_type"`
	TopSongs         *ArtistTopSongsData     `json:"top_songs,omitempty"`
	TopAlbums        *ArtistTopAlbumsData    `json:"top_albums,omitempty"`
}

type ArtistTopSongsData struct {
	Total    int           `json:"total"`
	LastPage bool          `json:"last_page"`
	Songs    []interface{} `json:"songs"`
}

type ArtistTopAlbumsData struct {
	Total    int           `json:"total"`
	LastPage bool          `json:"last_page"`
	Albums   []interface{} `json:"albums"`
}
