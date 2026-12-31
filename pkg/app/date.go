package app

import (
	"errors"
	"time"
)

var karachi = time.FixedZone("PKT", 5*3600)

// Backdated validates a shift date and reports whether it is before today in Pakistan.
func Backdated(date string, now time.Time) (bool, error) {
	if date == "" {
		return false, nil
	}
	d, err := time.ParseInLocation(time.DateOnly, date, karachi)
	if err != nil {
		return false, errors.New("invalid shift date")
	}
	y, m, day := now.In(karachi).Date()
	today := time.Date(y, m, day, 0, 0, 0, 0, karachi)
	if d.After(today) || today.Sub(d) > 31*24*time.Hour {
		return false, errors.New("shift date must be within the last 31 days")
	}
	return d.Before(today), nil
}
