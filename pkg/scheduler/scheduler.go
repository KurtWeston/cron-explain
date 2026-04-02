package scheduler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/yourusername/cron-explain/pkg/parser"
)

func NextExecutions(fields *parser.CronFields, count int) ([]interface{}, error) {
	now := time.Now()
	results := []interface{}{}
	current := now.Add(time.Minute)
	current = time.Date(current.Year(), current.Month(), current.Day(), current.Hour(), current.Minute(), 0, 0, current.Location())

	maxIterations := count * 1000
	iterations := 0

	for len(results) < count && iterations < maxIterations {
		iterations++
		if matches(fields, current) {
			results = append(results, current.Format("2006-01-02 15:04:05 MST"))
		}
		current = current.Add(time.Minute)
	}

	if len(results) < count {
		return nil, fmt.Errorf("could not find %d matching times", count)
	}

	return results, nil
}

func matches(fields *parser.CronFields, t time.Time) bool {
	if !matchesField(fields.Minute, t.Minute(), 0, 59) {
		return false
	}
	if !matchesField(fields.Hour, t.Hour(), 0, 23) {
		return false
	}
	if !matchesField(fields.Month, int(t.Month()), 1, 12) {
		return false
	}

	dayMatch := matchesField(fields.Day, t.Day(), 1, 31)
	weekdayMatch := matchesWeekday(fields.Weekday, t.Weekday())

	if fields.Day == "?" || fields.Day == "*" {
		return weekdayMatch
	}
	if fields.Weekday == "?" || fields.Weekday == "*" {
		return dayMatch
	}

	return dayMatch || weekdayMatch
}

func matchesField(field string, value, min, max int) bool {
	if field == "*" || field == "?" {
		return true
	}

	if strings.Contains(field, "/") {
		parts := strings.Split(field, "/")
		if len(parts) == 2 {
			step, _ := strconv.Atoi(parts[1])
			if parts[0] == "*" {
				return value%step == 0
			}
		}
	}

	if strings.Contains(field, ",") {
		parts := strings.Split(field, ",")
		for _, p := range parts {
			if v, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && v == value {
				return true
			}
		}
		return false
	}

	if strings.Contains(field, "-") {
		parts := strings.Split(field, "-")
		if len(parts) == 2 {
			start, _ := strconv.Atoi(parts[0])
			end, _ := strconv.Atoi(parts[1])
			return value >= start && value <= end
		}
	}

	if v, err := strconv.Atoi(field); err == nil {
		return v == value
	}

	return false
}

func matchesWeekday(field string, weekday time.Weekday) bool {
	if field == "*" || field == "?" {
		return true
	}

	weekdayInt := int(weekday)

	if strings.Contains(field, ",") {
		parts := strings.Split(field, ",")
		for _, p := range parts {
			if v, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
				if v == 7 {
					v = 0
				}
				if v == weekdayInt {
					return true
				}
			}
		}
		return false
	}

	if v, err := strconv.Atoi(field); err == nil {
		if v == 7 {
			v = 0
		}
		return v == weekdayInt
	}

	return false
}
