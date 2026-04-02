package parser

import (
	"fmt"
	"regexp"
	"strings"
)

type CronFields struct {
	Second  string `json:"second,omitempty"`
	Minute  string `json:"minute"`
	Hour    string `json:"hour"`
	Day     string `json:"day"`
	Month   string `json:"month"`
	Weekday string `json:"weekday"`
	Year    string `json:"year,omitempty"`
}

var specialStrings = map[string]string{
	"@yearly":  "0 0 1 1 *",
	"@annually": "0 0 1 1 *",
	"@monthly": "0 0 1 * *",
	"@weekly":  "0 0 * * 0",
	"@daily":   "0 0 * * *",
	"@midnight": "0 0 * * *",
	"@hourly":  "0 * * * *",
}

var fieldPattern = regexp.MustCompile(`^[0-9*,\-/\?]+$|^\*$|^\?$`)

func Parse(expr string) (*CronFields, error) {
	expr = strings.TrimSpace(expr)

	if replacement, ok := specialStrings[strings.ToLower(expr)]; ok {
		expr = replacement
	}

	parts := strings.Fields(expr)
	if len(parts) < 5 || len(parts) > 7 {
		return nil, fmt.Errorf("invalid cron expression: expected 5-7 fields, got %d", len(parts))
	}

	fields := &CronFields{}
	offset := 0

	if len(parts) == 6 {
		if isValidField(parts[0], 0, 59) {
			fields.Second = parts[0]
			offset = 1
		} else {
			return nil, fmt.Errorf("invalid second field: %s (must be 0-59)", parts[0])
		}
	} else if len(parts) == 7 {
		if !isValidField(parts[0], 0, 59) {
			return nil, fmt.Errorf("invalid second field: %s (must be 0-59)", parts[0])
		}
		fields.Second = parts[0]
		offset = 1
	}

	if !isValidField(parts[offset], 0, 59) {
		return nil, fmt.Errorf("invalid minute field: %s (must be 0-59)", parts[offset])
	}
	fields.Minute = parts[offset]

	if !isValidField(parts[offset+1], 0, 23) {
		return nil, fmt.Errorf("invalid hour field: %s (must be 0-23)", parts[offset+1])
	}
	fields.Hour = parts[offset+1]

	if !isValidField(parts[offset+2], 1, 31) {
		return nil, fmt.Errorf("invalid day field: %s (must be 1-31)", parts[offset+2])
	}
	fields.Day = parts[offset+2]

	if !isValidField(parts[offset+3], 1, 12) {
		return nil, fmt.Errorf("invalid month field: %s (must be 1-12)", parts[offset+3])
	}
	fields.Month = parts[offset+3]

	if !isValidField(parts[offset+4], 0, 7) {
		return nil, fmt.Errorf("invalid weekday field: %s (must be 0-7)", parts[offset+4])
	}
	fields.Weekday = parts[offset+4]

	if len(parts) == 7 {
		if !isValidField(parts[6], 1970, 2099) {
			return nil, fmt.Errorf("invalid year field: %s (must be 1970-2099)", parts[6])
		}
		fields.Year = parts[6]
	}

	return fields, nil
}

func isValidField(field string, min, max int) bool {
	if field == "*" || field == "?" {
		return true
	}
	return fieldPattern.MatchString(field)
}
