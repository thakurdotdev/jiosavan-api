package models

type PlaylistResponse struct {
	ID             string                    `json:"id"`
	Name           string                    `json:"name"`
	Subtitle       string                    `json:"subtitle"`
	Type           string                    `json:"type"`
	HeaderDesc     string                    `json:"header_desc,omitempty"`
	URL            string                    `json:"url"`
	Image          interface{}               `json:"image"`
	Language       string                    `json:"language,omitempty"`
	Year           int                       `json:"year,omitempty"`
	PlayCount      int                       `json:"play_count,omitempty"`
	Explicit       bool                      `json:"explicit"`
	ListCount      int                       `json:"list_count,omitempty"`
	ListType       string                    `json:"list_type,omitempty"`
	UserID         string                    `json:"user_id,omitempty"`
	IsDolbyContent bool                      `json:"is_dolby_content,omitempty"`
	LastUpdated    string                    `json:"last_updated,omitempty"`
	Username       string                    `json:"username,omitempty"`
	Firstname      string                    `json:"firstname,omitempty"`
	Lastname       string                    `json:"lastname,omitempty"`
	FollowerCount  int                       `json:"follower_count,omitempty"`
	FanCount       int                       `json:"fan_count,omitempty"`
	Share          int                       `json:"share,omitempty"`
	VideoCount     int                       `json:"video_count,omitempty"`
	Artists        []ArtistMiniResponse      `json:"artists,omitempty"`
	Songs          []interface{}             `json:"songs,omitempty"`
	SubtitleDesc   []string                  `json:"subtitle_desc,omitempty"`
	Modules        *PlaylistModulesResponse  `json:"modules,omitempty"`
}

type PlaylistModulesResponse struct {
	RelatedPlaylist            *PlaylistModuleInfo `json:"related_playlist,omitempty"`
	CurrentlyTrendingPlaylists *PlaylistModuleInfo `json:"currently_trending_playlists,omitempty"`
	Artists                    *PlaylistModuleInfo `json:"artists,omitempty"`
}

type PlaylistModuleInfo struct {
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Source   string            `json:"source"`
	Position int               `json:"position"`
	Params   map[string]string `json:"params,omitempty"`
}
