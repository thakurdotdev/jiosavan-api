package main

import (
	"fmt"
	"log"
	"net/http"

	json "github.com/goccy/go-json"
	"github.com/thakur/jiosavan-api/internal/handlers"
	"github.com/thakur/jiosavan-api/internal/middleware"
	"github.com/thakur/jiosavan-api/pkg/api"
	"github.com/thakur/jiosavan-api/pkg/config"
)

func main() {
	// Create API client
	client := api.NewClient()

	// Create handlers
	songHandler := handlers.NewSongHandler(client)
	albumHandler := handlers.NewAlbumHandler(client)
	artistHandler := handlers.NewArtistHandler(client)
	playlistHandler := handlers.NewPlaylistHandler(client)
	searchHandler := handlers.NewSearchHandler(client)
	getHandler := handlers.NewGetHandler(client)
	radioHandler := handlers.NewRadioHandler(client)
	showHandler := handlers.NewShowHandler(client)
	modulesHandler := handlers.NewModulesHandler(client)

	// Create router
	mux := http.NewServeMux()

	// Home route
	mux.HandleFunc("GET /", handlers.Home)

	// Ping route
	mux.HandleFunc("GET /ping", handlers.Ping)
	mux.HandleFunc("GET /ping/", handlers.Ping)

	// Song routes
	mux.HandleFunc("GET /song", songHandler.GetSong)
	mux.HandleFunc("GET /song/", songHandler.GetSong)
	mux.HandleFunc("GET /song/recommend", songHandler.GetSongRecommend)

	// Album routes
	mux.HandleFunc("GET /album", albumHandler.GetAlbum)
	mux.HandleFunc("GET /album/", albumHandler.GetAlbum)
	mux.HandleFunc("GET /album/recommend", albumHandler.GetAlbumRecommend)
	mux.HandleFunc("GET /album/same-year", albumHandler.GetAlbumSameYear)

	// Artist routes
	mux.HandleFunc("GET /artist", artistHandler.GetArtist)
	mux.HandleFunc("GET /artist/", artistHandler.GetArtist)
	mux.HandleFunc("GET /artist/songs", artistHandler.GetArtistSongs)
	mux.HandleFunc("GET /artist/albums", artistHandler.GetArtistAlbums)
	mux.HandleFunc("GET /artist/top-songs", artistHandler.GetArtistTopSongs)
	mux.HandleFunc("GET /artist/recommend", artistHandler.GetArtistTopSongs)

	// Playlist routes
	mux.HandleFunc("GET /playlist", playlistHandler.GetPlaylist)
	mux.HandleFunc("GET /playlist/", playlistHandler.GetPlaylist)
	mux.HandleFunc("GET /playlist/recommend", playlistHandler.GetPlaylistRecommend)

	// Search routes
	mux.HandleFunc("GET /search", searchHandler.SearchAll)
	mux.HandleFunc("GET /search/", searchHandler.SearchAll)
	mux.HandleFunc("GET /search/top", searchHandler.SearchTop)
	mux.HandleFunc("GET /search/songs", searchHandler.SearchSongs)
	mux.HandleFunc("GET /search/albums", searchHandler.SearchAlbums)
	mux.HandleFunc("GET /search/playlists", searchHandler.SearchPlaylists)
	mux.HandleFunc("GET /search/artists", searchHandler.SearchArtists)
	mux.HandleFunc("GET /search/podcasts", searchHandler.SearchPodcasts)

	// Get routes
	mux.HandleFunc("GET /get/trending", getHandler.GetTrending)
	mux.HandleFunc("GET /get/featured-playlists", getHandler.GetFeaturedPlaylists)
	mux.HandleFunc("GET /get/charts", getHandler.GetCharts)
	mux.HandleFunc("GET /get/top-shows", getHandler.GetTopShows)
	mux.HandleFunc("GET /get/top-artists", getHandler.GetTopArtists)
	mux.HandleFunc("GET /get/top-albums", getHandler.GetTopAlbums)
	mux.HandleFunc("GET /get/featured-stations", getHandler.GetFeaturedStations)
	mux.HandleFunc("GET /get/actor-top-songs", getHandler.GetActorTopSongs)
	mux.HandleFunc("GET /get/lyrics", getHandler.GetLyrics)
	mux.HandleFunc("GET /get/mix", getHandler.GetMix)
	mux.HandleFunc("GET /get/label", getHandler.GetLabel)
	mux.HandleFunc("GET /get/footer-details", getHandler.GetFooterDetails)
	mux.HandleFunc("GET /get/mega-menu", getHandler.GetMegaMenu)

	// Radio routes
	mux.HandleFunc("GET /radio/create/featured", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "featured")
	})
	mux.HandleFunc("GET /radio/create/artist", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "artist")
	})
	mux.HandleFunc("GET /radio/create/entity", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "entity")
	})
	mux.HandleFunc("GET /radio/featured", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "featured")
	})
	mux.HandleFunc("GET /radio/artist", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "artist")
	})
	mux.HandleFunc("GET /radio/entity", func(w http.ResponseWriter, r *http.Request) {
		radioHandler.CreateStation(w, r, "entity")
	})
	mux.HandleFunc("GET /radio/songs", radioHandler.GetSongs)

	// Show routes
	mux.HandleFunc("GET /show", showHandler.GetShow)
	mux.HandleFunc("GET /show/", showHandler.GetShow)
	mux.HandleFunc("GET /show/episodes", showHandler.GetEpisodes)
	mux.HandleFunc("GET /show/episode", showHandler.GetEpisode)

	// Modules routes
	mux.HandleFunc("GET /modules", modulesHandler.GetModules)
	mux.HandleFunc("GET /modules/", modulesHandler.GetModules)

	// 404 handler (catch all unmatched routes)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":  "Failed",
			"message": fmt.Sprintf("Requested route not found, please check the documentation at %s", config.URLs.DocsURL),
		})
	})

	// Apply middleware
	handler := middleware.CORS(middleware.Logger(middleware.CamelCase(mux)))

	// Start server
	port := 3000
	log.Printf("🚀 Server starting on http://localhost:%d", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), handler))
}
