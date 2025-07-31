package streamline

import (
	"fmt"
	"time"
)

// TimeframeMinutes maps timeframe identifiers to their duration in minutes.
// Supported timeframes include intraday (e.g., "1m", "5m"), hourly (e.g., "1h", "4h"),
// daily ("1d"), multi-day ("3d"), and weekly ("1w").
var TimeframeMinutes = map[string]int{
	"1m":  1,
	"2m":  2,
	"3m":  3,
	"5m":  5,
	"10m": 10,
	"15m": 15,
	"30m": 30,
	"1h":  60,
	"2h":  60 * 2,
	"3h":  60 * 3,
	"4h":  60 * 4,
	"6h":  60 * 6,
	"12h": 60 * 12,
	"1d":  60 * 24,
	"3d":  60 * 24 * 3,
	"1w":  60 * 24 * 7,
}

// GetBucketKey returns the starting time of the bucket that the given timestamp falls into,
// based on the specified timeframe string. The timestamp is normalized to UTC before bucketing.
func GetBucketKey(timestamp time.Time, timeframe string) (time.Time, error) {
	minutes, exists := TimeframeMinutes[timeframe]
	if !exists {
		return time.Time{}, fmt.Errorf("unsupported timeframe: %s", timeframe)
	}

	// Convert to UTC to ensure consistent bucketing
	utc := timestamp.UTC()

	switch timeframe {
	case "1w":
		// Weekly buckets start on Monday 00:00 UTC
		return getWeeklyBucket(utc), nil
	case "1d", "3d":
		// Daily buckets start at 00:00 UTC
		return getDailyBucket(utc, minutes), nil
	default:
		// Intraday buckets (minutes and hours)
		return getIntradayBucket(utc, minutes), nil
	}
}

// GetNextBucketKey calculates the start time of the bucket immediately following the one
// that contains the given timestamp, for the specified timeframe. The timestamp is normalized
// to UTC before bucketing.
func GetNextBucketKey(timestamp time.Time, timeframe string) (time.Time, error) {
	currentBucket, err := GetBucketKey(timestamp, timeframe)
	if err != nil {
		return time.Time{}, err
	}

	minutes, exists := TimeframeMinutes[timeframe]
	if !exists {
		return time.Time{}, fmt.Errorf("unsupported timeframe: %s", timeframe)
	}

	switch timeframe {
	case "1w":
		// Next week (add 7 days)
		return currentBucket.AddDate(0, 0, 7), nil
	case "1d", "3d":
		// Next day
		return currentBucket.AddDate(0, 0, 1), nil
	default:
		// Add the timeframe duration in minutes
		return currentBucket.Add(time.Duration(minutes) * time.Minute), nil
	}
}

// getIntradayBucket computes the bucket boundary for timeframes less than one day.
// It rounds the time down to the nearest multiple of the given minute interval.
func getIntradayBucket(t time.Time, minutes int) time.Time {
	// Calculate total minutes since start of day
	totalMinutes := t.Hour()*60 + t.Minute()

	// Round down to the nearest bucket
	bucketMinutes := (totalMinutes / minutes) * minutes

	// Create bucket timestamp
	return time.Date(t.Year(), t.Month(), t.Day(), bucketMinutes/60, bucketMinutes%60, 0, 0, time.UTC)
}

// getDailyBucket computes bucket boundaries for daily and multi-day timeframes.
// For a single day (1d), it returns 00:00 UTC of the same day.
// For multi-day buckets (e.g., 3d), it calculates days since Unix epoch and
// rounds down to the nearest multi-day block.
func getDailyBucket(t time.Time, minutes int) time.Time {
	days := minutes / 1440 // Convert minutes to days

	if days == 1 {
		// Single-day bucket
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	}

	// Multi-day bucket calculation based on Unix epoch alignment
	epoch := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	daysSinceEpoch := int(t.Sub(epoch).Hours() / 24)

	// Round down to nearest group of 'days'
	bucketDays := (daysSinceEpoch / days) * days

	return epoch.AddDate(0, 0, bucketDays)
}

// getWeeklyBucket computes the Monday start (00:00 UTC) of the week for the given time.
// Weeks are defined as Monday through Sunday.
func getWeeklyBucket(t time.Time) time.Time {
	// Go's Weekday: Sunday=0, Monday=1,... Saturday=6; convert Sunday to 7 for calculation
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	// Calculate days back to Monday
	daysToMonday := weekday - 1
	monday := t.AddDate(0, 0, -daysToMonday)

	return time.Date(monday.Year(), monday.Month(), monday.Day(), 0, 0, 0, 0, time.UTC)
}

// GetBucketKeyFromUnix returns the bucket key for a Unix timestamp in seconds.
func GetBucketKeyFromUnix(unixTimestamp int64, timeframe string) (time.Time, error) {
	t := time.Unix(unixTimestamp, 0)
	return GetBucketKey(t, timeframe)
}

// GetBucketKeyFromMillis returns the bucket key for a Unix timestamp in milliseconds.
func GetBucketKeyFromMillis(unixMillis int64, timeframe string) (time.Time, error) {
	t := time.Unix(unixMillis/1000, (unixMillis%1000)*1000000)
	return GetBucketKey(t, timeframe)
}

// GetNextBucketKeyFromUnix returns the next bucket key for a Unix timestamp in seconds.
func GetNextBucketKeyFromUnix(unixTimestamp int64, timeframe string) (time.Time, error) {
	t := time.Unix(unixTimestamp, 0)
	return GetNextBucketKey(t, timeframe)
}

// GetNextBucketKeyFromMillis returns the next bucket key for a Unix timestamp in milliseconds.
func GetNextBucketKeyFromMillis(unixMillis int64, timeframe string) (time.Time, error) {
	t := time.Unix(unixMillis/1000, (unixMillis%1000)*1000000)
	return GetNextBucketKey(t, timeframe)
}
