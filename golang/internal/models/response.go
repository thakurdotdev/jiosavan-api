package models

// Response is the standard API response structure
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SuccessResponse creates a success response
func SuccessResponse(message string, data interface{}) Response {
	return Response{
		Status:  "Success",
		Message: message,
		Data:    data,
	}
}

// FailedResponse creates a failed response
func FailedResponse(message string) Response {
	return Response{
		Status:  "Failed",
		Message: message,
		Data:    nil,
	}
}

// Quality represents either a string URL or structured quality links
type Quality interface{}

// QualityLink represents a quality link with quality and URL
type QualityLink struct {
	Quality string `json:"quality"`
	Link    string `json:"link"`
}

// Rights represents content rights information
type Rights struct {
	Code               string `json:"code"`
	Cacheable          string `json:"cacheable"`
	DeleteCachedObject string `json:"delete_cached_object"`
	Reason             string `json:"reason"`
}

// EntityType represents different entity types
type EntityType string

const (
	EntityTypeArtist       EntityType = "artist"
	EntityTypeAlbum        EntityType = "album"
	EntityTypePlaylist     EntityType = "playlist"
	EntityTypeRadio        EntityType = "radio"
	EntityTypeRadioStation EntityType = "radio_station"
	EntityTypeSong         EntityType = "song"
	EntityTypeChannel      EntityType = "channel"
	EntityTypeMix          EntityType = "mix"
	EntityTypeShow         EntityType = "show"
	EntityTypeEpisode      EntityType = "episode"
	EntityTypeSeason       EntityType = "season"
	EntityTypeLabel        EntityType = "label"
)

// MiniResponse is a minimal response for abbreviated data
type MiniResponse struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Subtitle    string      `json:"subtitle,omitempty"`
	HeaderDesc  string      `json:"header_desc,omitempty"`
	Type        string      `json:"type"`
	URL         string      `json:"url"`
	Image       interface{} `json:"image"`
	Color       string      `json:"color,omitempty"`
	Duration    int         `json:"duration,omitempty"`
	Album       string      `json:"album,omitempty"`
	AlbumID     string      `json:"album_id,omitempty"`
	AlbumURL    string      `json:"album_url,omitempty"`
	DownloadURL interface{} `json:"download_url,omitempty"`
	ArtistMap   interface{} `json:"artist_map,omitempty"`
	Explicit    bool        `json:"explicit,omitempty"`
	List        string      `json:"list,omitempty"`
}
