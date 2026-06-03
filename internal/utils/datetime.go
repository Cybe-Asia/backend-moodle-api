package utils

import (
	"fmt"
	"time"
)

const dateLayout = "2006-01-02"

// DateToUnix converts a YYYY-MM-DD string to a UTC Unix timestamp.
// If endOfDay is true, returns 23:59:59 UTC on that day; otherwise 00:00:00.
func DateToUnix(dateStr string, endOfDay bool) (int64, error) {
	t, err := time.Parse(dateLayout, dateStr)
	if err != nil {
		return 0, fmt.Errorf("invalid date format %q (expected YYYY-MM-DD): %w", dateStr, err)
	}
	t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	if endOfDay {
		t = t.Add(24*time.Hour - time.Second) // 23:59:59
	}
	return t.Unix(), nil
}

// UnixToDate converts a Unix timestamp to a YYYY-MM-DD string (UTC).
func UnixToDate(unix int64) string {
	if unix == 0 {
		return ""
	}
	return time.Unix(unix, 0).UTC().Format(dateLayout)
}
