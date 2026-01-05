package payloads

import (
	"github.com/thakur/jiosavan-api/internal/models"
)

// RadioSongsPayload transforms radio songs data
func RadioSongsPayload(data map[string]interface{}, mini bool) models.RadioSongResponse {
	stationID := getString(data, "stationid")

	songs := make([]interface{}, 0)

	// Radio songs come in a specific format where each key is a song
	for key, value := range data {
		if key == "stationid" || key == "error" {
			continue
		}

		if songData, ok := value.(map[string]interface{}); ok {
			if song := getMap(songData, "song"); song != nil {
				songs = append(songs, SongPayload(song, mini))
			}
		}
	}

	return models.RadioSongResponse{
		StationID: stationID,
		Songs:     songs,
	}
}
