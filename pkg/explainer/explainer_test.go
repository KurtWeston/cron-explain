package explainer

import (
	"strings"
	"testing"

	"github.com/yourusername/cron-explain/pkg/parser"
)

func TestExplain_SimpleTime(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "30",
		Hour:    "2",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	desc := Explain(fields)
	if !strings.Contains(desc, "2") || !strings.Contains(desc, "30") {
		t.Errorf("expected time in description, got: %s", desc)
	}
}

func TestExplain_WithWeekday(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "0",
		Hour:    "9",
		Day:     "*",
		Month:   "*",
		Weekday: "1",
	}
	desc := Explain(fields)
	if !strings.Contains(desc, "Monday") {
		t.Errorf("expected Monday in description, got: %s", desc)
	}
}

func TestExplain_EveryMinute(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "*",
		Hour:    "*",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	desc := Explain(fields)
	if !strings.Contains(desc, "Every minute") {
		t.Errorf("expected 'Every minute', got: %s", desc)
	}
}

func TestExplain_StepValues(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "*/15",
		Hour:    "*",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	desc := Explain(fields)
	if !strings.Contains(desc, "15") {
		t.Errorf("expected step value in description, got: %s", desc)
	}
}

func TestExplain_MultipleWeekdays(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "0",
		Hour:    "9",
		Day:     "*",
		Month:   "*",
		Weekday: "1,3,5",
	}
	desc := Explain(fields)
	if !strings.Contains(desc, "Monday") || !strings.Contains(desc, "Wednesday") {
		t.Errorf("expected multiple weekdays, got: %s", desc)
	}
}
