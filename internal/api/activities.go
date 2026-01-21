package api

import (
	"fmt"
	"time"

	"strava-cli/internal/models"
)

// DetailedActivity represents a full activity with splits
type DetailedActivity struct {
	models.Activity
	Description  string  `json:"description"`
	SplitsMetric []Split `json:"splits_metric"`
}

// Split represents a km split
type Split struct {
	Distance            float64 `json:"distance"`
	ElapsedTime         int     `json:"elapsed_time"`
	MovingTime          int     `json:"moving_time"`
	ElevationDifference float64 `json:"elevation_difference"`
	AverageSpeed        float64 `json:"average_speed"`
	AverageHeartrate    float64 `json:"average_heartrate"`
	PaceZone            int     `json:"pace_zone"`
}

// PaceMinPerKm returns the average pace in minutes per kilometer for DetailedActivity
func (a *DetailedActivity) PaceMinPerKm() float64 {
	if a.Distance == 0 {
		return 0
	}
	return (float64(a.MovingTime) / a.Distance) * 1000 / 60
}

// GetActivities fetches activities within a date range
// Strava API returns max 200 activities per page
func (c *Client) GetActivities(after, before time.Time) ([]models.Activity, error) {
	var allActivities []models.Activity
	page := 1
	perPage := 200

	for {
		endpoint := fmt.Sprintf("/athlete/activities?after=%d&before=%d&page=%d&per_page=%d",
			after.Unix(), before.Unix(), page, perPage)

		var activities []models.Activity
		if err := c.Get(endpoint, &activities); err != nil {
			return nil, fmt.Errorf("failed to fetch activities: %w", err)
		}

		if len(activities) == 0 {
			break
		}

		allActivities = append(allActivities, activities...)

		// If we got fewer than perPage, we've reached the end
		if len(activities) < perPage {
			break
		}

		page++
	}

	return allActivities, nil
}

// GetRunActivities fetches only run activities within a date range
func (c *Client) GetRunActivities(after, before time.Time) ([]models.Activity, error) {
	activities, err := c.GetActivities(after, before)
	if err != nil {
		return nil, err
	}

	var runs []models.Activity
	for _, a := range activities {
		if a.IsRun() {
			runs = append(runs, a)
		}
	}

	return runs, nil
}

// GetRecentActivities fetches the most recent activities
func (c *Client) GetRecentActivities(limit int, runsOnly bool) ([]models.Activity, error) {
	endpoint := fmt.Sprintf("/athlete/activities?per_page=%d", limit)

	var activities []models.Activity
	if err := c.Get(endpoint, &activities); err != nil {
		return nil, fmt.Errorf("failed to fetch activities: %w", err)
	}

	if !runsOnly {
		return activities, nil
	}

	// Filter to runs only
	var runs []models.Activity
	for _, a := range activities {
		if a.IsRun() {
			runs = append(runs, a)
		}
	}

	return runs, nil
}

// GetActivity fetches a single activity by ID with full details
func (c *Client) GetActivity(id int64) (*DetailedActivity, error) {
	endpoint := fmt.Sprintf("/activities/%d", id)

	var activity DetailedActivity
	if err := c.Get(endpoint, &activity); err != nil {
		return nil, fmt.Errorf("failed to fetch activity: %w", err)
	}

	return &activity, nil
}
