package models

import "time"

// Activity represents a Strava activity
type Activity struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Type               string    `json:"type"`
	SportType          string    `json:"sport_type"`
	StartDate          time.Time `json:"start_date"`
	StartDateLocal     time.Time `json:"start_date_local"`
	Timezone           string    `json:"timezone"`
	Distance           float64   `json:"distance"`             // meters
	MovingTime         int       `json:"moving_time"`          // seconds
	ElapsedTime        int       `json:"elapsed_time"`         // seconds
	TotalElevationGain float64   `json:"total_elevation_gain"` // meters
	AverageSpeed       float64   `json:"average_speed"`        // meters per second
	MaxSpeed           float64   `json:"max_speed"`            // meters per second
	AverageHeartrate   float64   `json:"average_heartrate"`
	MaxHeartrate       float64   `json:"max_heartrate"`
	AverageCadence     float64   `json:"average_cadence"`
	Calories           float64   `json:"calories"`
	HasHeartrate       bool      `json:"has_heartrate"`
	Manual             bool      `json:"manual"`
}

// IsRun returns true if the activity is a run
func (a *Activity) IsRun() bool {
	return a.Type == "Run" || a.SportType == "Run" ||
		a.SportType == "TrailRun" || a.SportType == "VirtualRun"
}

// PaceMinPerKm returns the average pace in minutes per kilometer
func (a *Activity) PaceMinPerKm() float64 {
	if a.Distance == 0 {
		return 0
	}
	// moving_time in seconds, distance in meters
	// pace = time / distance * 1000 (to get per km) / 60 (to get minutes)
	return (float64(a.MovingTime) / a.Distance) * 1000 / 60
}

// DistanceKm returns distance in kilometers
func (a *Activity) DistanceKm() float64 {
	return a.Distance / 1000
}
