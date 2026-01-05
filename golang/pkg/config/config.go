package config

// URLs for JioSaavn API
var URLs = struct {
	BaseURL string
	DocsURL string
	SiteURL string
}{
	BaseURL: "https://www.jiosaavn.com/api.php",
	DocsURL: "https://docs.jiosaavn.rajputhemant.me",
	SiteURL: "https://jiosaavn.rajputhemant.me",
}

// Endpoints for different API calls
var Endpoints = struct {
	Modules  ModulesEndpoints
	Song     SongEndpoints
	Album    AlbumEndpoints
	Playlist PlaylistEndpoints
	Artist   ArtistEndpoints
	Search   SearchEndpoints
	Radio    RadioEndpoints
	Show     ShowEndpoints
	Get      GetEndpoints
}{
	Modules: ModulesEndpoints{
		LaunchData:    "webapi.getLaunchData",
		BrowseModules: "content.getBrowseModules",
	},
	Song: SongEndpoints{
		ID:        "song.getDetails",
		Link:      "webapi.get",
		Recommend: "reco.getreco",
	},
	Album: AlbumEndpoints{
		ID:        "content.getAlbumDetails",
		Link:      "webapi.get",
		Recommend: "reco.getAlbumReco",
		SameYear:  "search.topAlbumsoftheYear",
	},
	Playlist: PlaylistEndpoints{
		ID:        "playlist.getDetails",
		Link:      "webapi.get",
		Recommend: "reco.getPlaylistReco",
	},
	Artist: ArtistEndpoints{
		ID:       "artist.getArtistPageDetails",
		Link:     "webapi.get",
		Songs:    "artist.getArtistMoreSong",
		Albums:   "artist.getArtistMoreAlbum",
		TopSongs: "search.artistOtherTopSongs",
	},
	Search: SearchEndpoints{
		TopSearch: "content.getTopSearches",
		All:       "autocomplete.get",
		Songs:     "search.getResults",
		Albums:    "search.getAlbumResults",
		Artists:   "search.getArtistResults",
		Playlists: "search.getPlaylistResults",
		More:      "search.getMoreResults",
	},
	Radio: RadioEndpoints{
		Featured: "webradio.createFeaturedStation",
		Artist:   "webradio.createArtistStation",
		Entity:   "webradio.createEntityStation",
		Songs:    "webradio.getSong",
	},
	Show: ShowEndpoints{
		ShowDetails:    "webapi.get",
		Episodes:       "show.getAllEpisodes",
		EpisodeDetails: "webapi.get",
	},
	Get: GetEndpoints{
		Trending:          "content.getTrending",
		FeaturedPlaylists: "content.getFeaturedPlaylists",
		Charts:            "content.getCharts",
		TopShows:          "content.getTopShows",
		TopArtists:        "social.getTopArtists",
		TopAlbums:         "content.getAlbums",
		MixDetails:        "webapi.get",
		LabelDetails:      "webapi.get",
		FeaturedStations:  "webradio.getFeaturedStations",
		ActorTopSongs:     "search.actorOtherTopSongs",
		Lyrics:            "lyrics.getLyrics",
		FooterDetails:     "webapi.getFooterDetails",
		MegaMenu:          "webapi.getBrowseHoverDetails",
	},
}

type ModulesEndpoints struct {
	LaunchData    string
	BrowseModules string
}

type SongEndpoints struct {
	ID        string
	Link      string
	Recommend string
}

type AlbumEndpoints struct {
	ID        string
	Link      string
	Recommend string
	SameYear  string
}

type PlaylistEndpoints struct {
	ID        string
	Link      string
	Recommend string
}

type ArtistEndpoints struct {
	ID       string
	Link     string
	Songs    string
	Albums   string
	TopSongs string
}

type SearchEndpoints struct {
	TopSearch string
	All       string
	Songs     string
	Albums    string
	Artists   string
	Playlists string
	More      string
}

type RadioEndpoints struct {
	Featured string
	Artist   string
	Entity   string
	Songs    string
}

type ShowEndpoints struct {
	ShowDetails    string
	Episodes       string
	EpisodeDetails string
}

type GetEndpoints struct {
	Trending          string
	FeaturedPlaylists string
	Charts            string
	TopShows          string
	TopArtists        string
	TopAlbums         string
	MixDetails        string
	LabelDetails      string
	FeaturedStations  string
	ActorTopSongs     string
	Lyrics            string
	FooterDetails     string
	MegaMenu          string
}
