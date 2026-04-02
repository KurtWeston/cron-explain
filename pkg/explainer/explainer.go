package explainer

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yourusername/cron-explain/pkg/parser"
)

var weekdays = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
var months = []string{"", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}

func Explain(fields *parser.CronFields) string {
	parts := []string{}

	timePart := explainTime(fields)
	if timePart != "" {
		parts = append(parts, timePart)
	}

	dayPart := explainDay(fields)
	if dayPart != "" {
		parts = append(parts, dayPart)
	}

	weekdayPart := explainWeekday(fields)
	if weekdayPart != "" {
		parts = append(parts, weekdayPart)
	}

	monthPart := explainMonth(fields)
	if monthPart != "" {
		parts = append(parts, monthPart)
	}

	if len(parts) == 0 {
		return "Every minute"
	}

	return strings.Join(parts, ", ")
}

func explainTime(fields *parser.CronFields) string {
	hour := fields.Hour
	minute := fields.Minute

	if hour == "*" && minute == "*" {
		return "Every minute"
	}

	if hour == "*" {
		return explainMinute(minute)
	}

	if minute == "0" || minute == "00" {
		return fmt.Sprintf("At %s", formatHour(hour))
	}

	if strings.Contains(hour, "/") {
		return fmt.Sprintf("At %s past %s", formatMinute(minute), formatHour(hour))
	}

	return fmt.Sprintf("At %s:%s", formatHour(hour), formatMinute(minute))
}

func explainMinute(minute string) string {
	if minute == "*" {
		return ""
	}
	if strings.Contains(minute, "/") {
		parts := strings.Split(minute, "/")
		if len(parts) == 2 {
			return fmt.Sprintf("Every %s minutes", parts[1])
		}
	}
	if strings.Contains(minute, ",") {
		return fmt.Sprintf("At minutes %s", minute)
	}
	return fmt.Sprintf("At minute %s", minute)
}

func explainDay(fields *parser.CronFields) string {
	day := fields.Day
	if day == "*" || day == "?" {
		return ""
	}
	if strings.Contains(day, "/") {
		parts := strings.Split(day, "/")
		if len(parts) == 2 {
			return fmt.Sprintf("every %s days", parts[1])
		}
	}
	if strings.Contains(day, ",") {
		return fmt.Sprintf("on days %s", day)
	}
	return fmt.Sprintf("on day %s", day)
}

func explainWeekday(fields *parser.CronFields) string {
	weekday := fields.Weekday
	if weekday == "*" || weekday == "?" {
		return ""
	}
	if strings.Contains(weekday, ",") {
		days := strings.Split(weekday, ",")
		names := []string{}
		for _, d := range days {
			if idx, err := strconv.Atoi(d); err == nil && idx >= 0 && idx <= 7 {
				if idx == 7 {
					idx = 0
				}
				names = append(names, weekdays[idx])
			}
		}
		return fmt.Sprintf("only on %s", strings.Join(names, ", "))
	}
	if idx, err := strconv.Atoi(weekday); err == nil && idx >= 0 && idx <= 7 {
		if idx == 7 {
			idx = 0
		}
		return fmt.Sprintf("only on %s", weekdays[idx])
	}
	return ""
}

func explainMonth(fields *parser.CronFields) string {
	month := fields.Month
	if month == "*" {
		return ""
	}
	if strings.Contains(month, ",") {
		monthNums := strings.Split(month, ",")
		names := []string{}
		for _, m := range monthNums {
			if idx, err := strconv.Atoi(m); err == nil && idx >= 1 && idx <= 12 {
				names = append(names, months[idx])
			}
		}
		return fmt.Sprintf("in %s", strings.Join(names, ", "))
	}
	if idx, err := strconv.Atoi(month); err == nil && idx >= 1 && idx <= 12 {
		return fmt.Sprintf("in %s", months[idx])
	}
	return ""
}

func formatHour(hour string) string {
	if strings.Contains(hour, "/") {
		parts := strings.Split(hour, "/")
		if len(parts) == 2 {
			return fmt.Sprintf("every %s hours", parts[1])
		}
	}
	if h, err := strconv.Atoi(hour); err == nil {
		if h == 0 {
			return "midnight"
		} else if h == 12 {
			return "noon"
		} else if h < 12 {
			return fmt.Sprintf("%d AM", h)
		} else {
			return fmt.Sprintf("%d PM", h-12)
		}
	}
	return hour
}

func formatMinute(minute string) string {
	if m, err := strconv.Atoi(minute); err == nil {
		return fmt.Sprintf("%02d", m)
	}
	return minute
}
