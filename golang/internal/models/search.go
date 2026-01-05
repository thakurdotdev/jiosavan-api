package models

// SearchAllResponse represents the all search results
type SearchAllResponse struct {
	Albums    *SearchResultSection `json:"albums,omitempty"`
	Songs     *SearchResultSection `json:"songs,omitempty"`
	Playlists *SearchResultSection `json:"playlists,omitempty"`
	Artists   *SearchResultSection `json:"artists,omitempty"`
	TopQuery  *SearchResultSection `json:"top_query,omitempty"`
	Shows     *SearchResultSection `json:"shows,omitempty"`
}

// SearchResultSection represents a section in search results
type SearchResultSection struct {
	Position int           `json:"position"`
	Results  []interface{} `json:"results"`
}

// SearchXResponse represents paginated search results for songs/albums/playlists/artists
type SearchXResponse struct {
	Total   int           `json:"total"`
	Start   int           `json:"start"`
	Results []interface{} `json:"results"`
}

// TopSearchResult represents a top search item
type TopSearchResult struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Subtitle string      `json:"subtitle"`
	Type     string      `json:"type"`
	Image    interface{} `json:"image"`
	URL      string      `json:"url"`
	Explicit bool        `json:"explicit"`
}
