package stats

import (
	"sort"
	"time"

	"strava-cli/internal/models"
)

// PeriodStats holds aggregated statistics for a time period
type PeriodStats struct {
	PeriodName     string
	StartDate      time.Time
	EndDate        time.Time
	TotalRuns      int
	TotalDistance  float64 // km
	TotalTime      int     // seconds
	TotalElevation float64 // meters
	AvgPace        float64 // min/km
	BestPace       float64 // min/km (lowest is best)
	LongestRun     float64 // km
	LongestRunDate time.Time
	FastestRunDate time.Time
	AvgHeartrate   float64
	TotalCalories  float64
	DailyBreakdown []DayStats
}

// DayStats holds statistics for a single day
type DayStats struct {
	Date         time.Time
	DayName      string
	Runs         int
	Distance     float64 // km
	Time         int     // seconds
	Pace         float64 // min/km
	Elevation    float64 // meters
	AvgHeartrate float64
	ActivityName string // Name of the activity if single run
}

// Calculate computes statistics from a list of activities
func Calculate(activities []models.Activity, periodName string, start, end time.Time) *PeriodStats {
	stats := &PeriodStats{
		PeriodName: periodName,
		StartDate:  start,
		EndDate:    end,
	}

	if len(activities) == 0 {
		return stats
	}

	// Sort activities by date
	sort.Slice(activities, func(i, j int) bool {
		return activities[i].StartDateLocal.Before(activities[j].StartDateLocal)
	})

	var totalPaceWeighted float64
	var heartrateSum float64
	var heartrateCount int

	for _, a := range activities {
		stats.TotalRuns++
		distKm := a.DistanceKm()
		stats.TotalDistance += distKm
		stats.TotalTime += a.MovingTime
		stats.TotalElevation += a.TotalElevationGain
		stats.TotalCalories += a.Calories

		pace := a.PaceMinPerKm()
		if pace > 0 {
			totalPaceWeighted += pace * distKm // Weight by distance
		}

		// Track best pace (lowest)
		if pace > 0 && (stats.BestPace == 0 || pace < stats.BestPace) {
			stats.BestPace = pace
			stats.FastestRunDate = a.StartDateLocal
		}

		// Track longest run
		if distKm > stats.LongestRun {
			stats.LongestRun = distKm
			stats.LongestRunDate = a.StartDateLocal
		}

		// Heart rate
		if a.HasHeartrate && a.AverageHeartrate > 0 {
			heartrateSum += a.AverageHeartrate
			heartrateCount++
		}
	}

	// Calculate weighted average pace
	if stats.TotalDistance > 0 {
		stats.AvgPace = totalPaceWeighted / stats.TotalDistance
	}

	// Calculate average heart rate
	if heartrateCount > 0 {
		stats.AvgHeartrate = heartrateSum / float64(heartrateCount)
	}

	// Build daily breakdown
	stats.DailyBreakdown = buildDailyBreakdown(activities, start, end)

	return stats
}

// buildDailyBreakdown creates a day-by-day breakdown
func buildDailyBreakdown(activities []models.Activity, start, end time.Time) []DayStats {
	// Create a map of date -> activities
	dayMap := make(map[string][]models.Activity)

	for _, a := range activities {
		dateKey := a.StartDateLocal.Format("2006-01-02")
		dayMap[dateKey] = append(dayMap[dateKey], a)
	}

	// Don't show future dates
	today := time.Now()
	if end.After(today) {
		end = today
	}

	// Generate all days in range
	var days []DayStats
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateKey := d.Format("2006-01-02")
		dayActivities := dayMap[dateKey]

		day := DayStats{
			Date:    d,
			DayName: d.Weekday().String()[:3],
		}

		if len(dayActivities) > 0 {
			var totalDist float64
			var totalTime int
			var totalElev float64
			var hrSum float64
			var hrCount int

			for _, a := range dayActivities {
				totalDist += a.DistanceKm()
				totalTime += a.MovingTime
				totalElev += a.TotalElevationGain
				if a.HasHeartrate && a.AverageHeartrate > 0 {
					hrSum += a.AverageHeartrate
					hrCount++
				}
			}

			day.Runs = len(dayActivities)
			day.Distance = totalDist
			day.Time = totalTime
			day.Elevation = totalElev

			if totalDist > 0 {
				day.Pace = (float64(totalTime) / 60) / totalDist
			}

			if hrCount > 0 {
				day.AvgHeartrate = hrSum / float64(hrCount)
			}

			// If single activity, include name
			if len(dayActivities) == 1 {
				day.ActivityName = dayActivities[0].Name
			}
		}

		days = append(days, day)
	}

	return days
}

// FormatPace formats pace as MM:SS /km
func FormatPace(pace float64) string {
	if pace == 0 {
		return "-"
	}
	minutes := int(pace)
	seconds := int((pace - float64(minutes)) * 60)
	return formatDuration(minutes, seconds) + " /km"
}

// FormatDuration formats seconds as human-readable duration
func FormatDuration(seconds int) string {
	if seconds == 0 {
		return "-"
	}
	hours := seconds / 3600
	mins := (seconds % 3600) / 60
	secs := seconds % 60

	if hours > 0 {
		return formatDurationHMS(hours, mins, secs)
	}
	return formatDuration(mins, secs)
}

func formatDuration(min, sec int) string {
	if min == 0 && sec == 0 {
		return "-"
	}
	return pad(min) + ":" + pad(sec)
}

func formatDurationHMS(h, m, s int) string {
	return pad(h) + ":" + pad(m) + ":" + pad(s)
}

func pad(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

// FormatDistance formats distance in km
func FormatDistance(km float64) string {
	if km == 0 {
		return "-"
	}
	if km < 10 {
		return formatFloat(km, 2) + " km"
	}
	return formatFloat(km, 1) + " km"
}

// FormatElevation formats elevation in meters
func FormatElevation(meters float64) string {
	if meters == 0 {
		return "-"
	}
	return "+" + formatFloat(meters, 0) + "m"
}

func formatFloat(f float64, decimals int) string {
	if decimals == 0 {
		return itoa(int(f + 0.5))
	}

	mult := 1.0
	for i := 0; i < decimals; i++ {
		mult *= 10
	}

	rounded := int(f*mult + 0.5)
	intPart := rounded / int(mult)
	fracPart := rounded % int(mult)

	result := itoa(intPart) + "."
	fracStr := itoa(fracPart)

	// Pad with zeros
	for len(fracStr) < decimals {
		fracStr = "0" + fracStr
	}

	return result + fracStr
}
