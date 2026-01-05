package models

// RadioStationResponse represents a created radio station
type RadioStationResponse struct {
	StationID string `json:"station_id"`
}

// RadioSongResponse represents radio songs response
type RadioSongResponse struct {
	StationID string        `json:"station_id"`
	Songs     []interface{} `json:"songs"`
}
