package models

type AlbumResponse struct {
	ID             string           `json:"id"`
	Name           string           `json:"name"`
	Subtitle       string           `json:"subtitle"`
	HeaderDesc     string           `json:"header_desc"`
	Type           string           `json:"type"`
	URL            string           `json:"url"`
	Image          interface{}      `json:"image"`
	Language       string           `json:"language"`
	Year           int              `json:"year"`
	PlayCount      int              `json:"play_count"`
	Duration       int              `json:"duration"`
	Explicit       bool             `json:"explicit"`
	ListCount      int              `json:"list_count"`
	ListType       string           `json:"list_type"`
	ArtistMap      interface{}      `json:"artist_map,omitempty"`
	SongCount      int              `json:"song_count,omitempty"`
	IsDolbyContent bool             `json:"is_dolby_content,omitempty"`
	CopyrightText  string           `json:"copyright_text,omitempty"`
	LabelURL       string           `json:"label_url,omitempty"`
	Songs          []interface{}    `json:"songs,omitempty"`
	Modules        *AlbumModulesResponse `json:"modules,omitempty"`
}

type AlbumModulesResponse struct {
	Recommend            *AlbumModuleInfo `json:"recommend,omitempty"`
	CurrentlyTrending    *AlbumModuleInfo `json:"currently_trending,omitempty"`
	TopAlbumsFromSameYear *AlbumModuleInfo `json:"top_albums_from_same_year,omitempty"`
	Artists              *AlbumModuleInfo `json:"artists,omitempty"`
}

type AlbumModuleInfo struct {
	Title    string            `json:"title"`
	Subtitle string            `json:"subtitle"`
	Source   string            `json:"source"`
	Position int               `json:"position"`
	Params   map[string]string `json:"params,omitempty"`
}
