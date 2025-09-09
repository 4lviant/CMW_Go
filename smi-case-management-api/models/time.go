package models

import (
	"encoding/json"
	"fmt"
	"time"
)

// Time is a wrapper around time.Time that provides custom JSON unmarshaling
type Time struct {
	time.Time
}

// UnmarshalJSON parses a date-time string in the format "2006-01-02 15:04:05"
func (t *Time) UnmarshalJSON(b []byte) error {
	str := string(b)
	str = str[1 : len(str)-1] // Remove the surrounding quotes
	parsedTime, err := time.Parse("2006-01-02 15:04:05", str)
	if err != nil {
		return fmt.Errorf("parsing time: %w", err)
	}
	*t = Time{parsedTime}
	return nil
}

// MarshalJSON converts the time to a string in the format "2006-01-02 15:04:05"
func (t Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(t.Format("2006-01-02 15:04:05"))
}
