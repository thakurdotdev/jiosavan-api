package models

type Module struct {
	Title        string      `json:"title"`
	Subtitle     string      `json:"subtitle"`
	Position     int         `json:"position"`
	Source       string      `json:"source"`
	FeaturedText string      `json:"featured_text,omitempty"`
	Data         interface{} `json:"data"`
}

type GlobalConfigItem struct {
	Count  int    `json:"count"`
	Image  string `json:"image"`
	ListID string `json:"listid"`
	Title  string `json:"title,omitempty"`
}

type GlobalConfig struct {
	RandomSongsListID    map[string]GlobalConfigItem `json:"random_songs_listid"`
	WeeklyTopSongsListID map[string]GlobalConfigItem `json:"weekly_top_songs_listid"`
}

type ModulesResponse struct {
	Trending     *Module       `json:"trending,omitempty"`
	Charts       *Module       `json:"charts,omitempty"`
	Albums       *Module       `json:"albums,omitempty"`
	Playlists    *Module       `json:"playlists,omitempty"`
	Radio        *Module       `json:"radio,omitempty"`
	ArtistRecos  *Module       `json:"artist_recos,omitempty"`
	Discover     *Module       `json:"discover,omitempty"`
	CityMod      *Module       `json:"city_mod,omitempty"`
	Mixes        *Module       `json:"mixes,omitempty"`
	Promos       map[string]*Module `json:"-"`
	GlobalConfig *GlobalConfig `json:"global_config,omitempty"`
}

type TrendingResponse struct {
	ID       string      `json:"id"`
	Name     string      `json:"name"`
	Subtitle string      `json:"subtitle"`
	Type     string      `json:"type"`
	Image    interface{} `json:"image"`
	URL      string      `json:"url"`
	Explicit bool        `json:"explicit"`
}

type ChartResponse struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Listname  string      `json:"listname,omitempty"`
	Subtitle  string      `json:"subtitle"`
	Type      string      `json:"type"`
	URL       string      `json:"url"`
	Explicit  bool        `json:"explicit"`
	Image     interface{} `json:"image"`
	FirstName string      `json:"first_name,omitempty"`
	Language  string      `json:"language,omitempty"`
	Count     int         `json:"count,omitempty"`
}

type RadioResponse struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Subtitle            string      `json:"subtitle"`
	Type                string      `json:"type"`
	URL                 string      `json:"url"`
	Explicit            bool        `json:"explicit"`
	Image               interface{} `json:"image"`
	FeaturedStationType string      `json:"featured_station_type,omitempty"`
	Language            string      `json:"language,omitempty"`
	StationDisplayText  string      `json:"station_display_text,omitempty"`
	Color               string      `json:"color,omitempty"`
	Description         string      `json:"description,omitempty"`
	Query               string      `json:"query,omitempty"`
}

type ArtistRecoResponse struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Subtitle            string      `json:"subtitle"`
	Type                string      `json:"type"`
	URL                 string      `json:"url"`
	Image               interface{} `json:"image"`
	Explicit            bool        `json:"explicit"`
	Query               string      `json:"query,omitempty"`
	FeaturedStationType string      `json:"featured_station_type,omitempty"`
	StationDisplayText  string      `json:"station_display_text,omitempty"`
}

type DiscoverResponse struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	Subtitle       string                 `json:"subtitle"`
	Type           string                 `json:"type"`
	URL            string                 `json:"url"`
	Explicit       bool                   `json:"explicit"`
	Image          interface{}            `json:"image"`
	Badge          string                 `json:"badge,omitempty"`
	IsFeatured     bool                   `json:"is_featured"`
	SubType        string                 `json:"sub_type,omitempty"`
	Tags           map[string][]string    `json:"tags,omitempty"`
	VideoThumbnail string                 `json:"video_thumbnail,omitempty"`
	VideoURL       string                 `json:"video_url,omitempty"`
}

type CityModResponse struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name"`
	Subtitle            string      `json:"subtitle"`
	Type                string      `json:"type"`
	URL                 string      `json:"url"`
	Image               interface{} `json:"image"`
	Explicit            bool        `json:"explicit"`
	AlbumID             string      `json:"album_id,omitempty"`
	FeaturedStationType string      `json:"featured_station_type,omitempty"`
	Query               string      `json:"query,omitempty"`
}

type TagMixResponse struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Subtitle  string      `json:"subtitle"`
	Type      string      `json:"type"`
	URL       string      `json:"url"`
	Explicit  bool        `json:"explicit"`
	Image     interface{} `json:"image"`
	FirstName string      `json:"first_name,omitempty"`
	LastName  string      `json:"last_name,omitempty"`
	Language  string      `json:"language,omitempty"`
	List      string      `json:"list,omitempty"`
	ListCount int         `json:"list_count,omitempty"`
	ListType  string      `json:"list_type,omitempty"`
	PlayCount int         `json:"play_count,omitempty"`
	Year      int         `json:"year,omitempty"`
}

type PromoResponse struct {
	ID                string      `json:"id"`
	Name              string      `json:"name"`
	Subtitle          string      `json:"subtitle"`
	Type              string      `json:"type"`
	URL               string      `json:"url"`
	Explicit          bool        `json:"explicit"`
	Image             interface{} `json:"image"`
	EditorialLanguage string      `json:"editorial_language,omitempty"`
	Language          string      `json:"language,omitempty"`
	ListCount         int         `json:"list_count,omitempty"`
	ListType          string      `json:"list_type,omitempty"`
	List              string      `json:"list,omitempty"`
	PlayCount         int         `json:"play_count,omitempty"`
	ReleaseYear       int         `json:"release_year,omitempty"`
	Year              int         `json:"year,omitempty"`
}

type LyricsResponse struct {
	Lyrics          string `json:"lyrics"`
	LyricsID        string `json:"lyrics_id,omitempty"`
	Snippet         string `json:"snippet,omitempty"`
	LyricsCopyright string `json:"lyrics_copyright,omitempty"`
}

type FooterDetailsResponse struct {
	Playlist []interface{} `json:"playlist,omitempty"`
	Album    []interface{} `json:"album,omitempty"`
	Artist   []interface{} `json:"artist,omitempty"`
}

type LabelResponse struct {
	ID                 string      `json:"id"`
	Name               string      `json:"name"`
	Type               string      `json:"type"`
	Image              interface{} `json:"image"`
	TopSongs           *LabelTopSongs  `json:"top_songs,omitempty"`
	TopAlbums          *LabelTopAlbums `json:"top_albums,omitempty"`
	URLs               interface{} `json:"urls,omitempty"`
	AvailableLanguages []string    `json:"available_languages,omitempty"`
}

type LabelTopSongs struct {
	Songs []interface{} `json:"songs"`
	Total int           `json:"total"`
}

type LabelTopAlbums struct {
	Albums []interface{} `json:"albums"`
	Total  int           `json:"total"`
}

type MixResponse struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Subtitle    string        `json:"subtitle"`
	HeaderDesc  string        `json:"header_desc"`
	Type        string        `json:"type"`
	URL         string        `json:"url"`
	Image       interface{}   `json:"image"`
	Language    string        `json:"language"`
	Year        int           `json:"year"`
	PlayCount   int           `json:"play_count"`
	Explicit    bool          `json:"explicit"`
	ListCount   int           `json:"list_count"`
	ListType    string        `json:"list_type"`
	Songs       []interface{} `json:"songs,omitempty"`
	UserID      string        `json:"user_id,omitempty"`
	LastUpdated string        `json:"last_updated,omitempty"`
	Username    string        `json:"username,omitempty"`
	Firstname   string        `json:"firstname,omitempty"`
	Lastname    string        `json:"lastname,omitempty"`
	IsFollowed  bool          `json:"is_followed"`
	Share       int           `json:"share,omitempty"`
}

type FeaturedPlaylistsResponse struct {
	Count    int           `json:"count"`
	LastPage bool          `json:"last_page"`
	Data     []interface{} `json:"data"`
}

type TopAlbumsResponse struct {
	Count    int           `json:"count"`
	LastPage bool          `json:"last_page"`
	Data     []interface{} `json:"data"`
}

type TopShowResponse struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Subtitle     string      `json:"subtitle"`
	Type         string      `json:"type"`
	Image        interface{} `json:"image"`
	BannerImage  interface{} `json:"banner_image,omitempty"`
	URL          string      `json:"url"`
	Explicit     bool        `json:"explicit"`
	Badge        string      `json:"badge,omitempty"`
	ReleaseDate  string      `json:"release_date,omitempty"`
	SeasonNumber int         `json:"season_number,omitempty"`
}

type TopShowsResponse struct {
	Count            int                     `json:"count"`
	LastPage         bool                    `json:"last_page"`
	Data             []TopShowResponse       `json:"data"`
	TrendingPodcasts *TrendingPodcastsModule `json:"trending_podcasts,omitempty"`
}

type TrendingPodcastsModule struct {
	Title    string        `json:"title"`
	Subtitle string        `json:"subtitle"`
	Source   string        `json:"source"`
	Data     []interface{} `json:"data"`
}

type TopArtistResponse struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Image         interface{} `json:"image"`
	URL           string      `json:"url"`
	IsFollowed    bool        `json:"is_followed"`
	FollowerCount int         `json:"follower_count"`
}

type MegaMenuResponse struct {
	NewReleases  []MegaMenuItemResponse `json:"new_releases"`
	TopArtists   []MegaMenuItemResponse `json:"top_artists"`
	TopPlaylists []MegaMenuItemResponse `json:"top_playlists"`
}

type MegaMenuItemResponse struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
