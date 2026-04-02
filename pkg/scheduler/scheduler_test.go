package scheduler

import (
	"testing"
	"time"

	"github.com/yourusername/cron-explain/pkg/parser"
)

func TestNextExecutions_BasicSchedule(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "0",
		Hour:    "12",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	runs, err := NextExecutions(fields, 3)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(runs) != 3 {
		t.Errorf("expected 3 runs, got %d", len(runs))
	}
}

func TestNextExecutions_EveryMinute(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "*",
		Hour:    "*",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	runs, err := NextExecutions(fields, 5)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(runs) != 5 {
		t.Errorf("expected 5 runs, got %d", len(runs))
	}
}

func TestMatches_ExactTime(t *testing.T) {
	fields := &parser.CronFields{
		Minute:  "30",
		Hour:    "14",
		Day:     "*",
		Month:   "*",
		Weekday: "*",
	}
	testTime := time.Date(2024, 1, 15, 14, 30, 0, 0, time.UTC)
	if !matches(fields, testTime) {
		t.Error("expected time to match")
	}
	nonMatch := time.Date(2024, 1, 15, 14, 31, 0, 0, time.UTC)
	if matches(fields, nonMatch) {
		t.Error("expected time not to match")
	}
}

func TestMatchesField_Wildcard(t *testing.T) {
	if !matchesField("*", 15, 0, 59) {
		t.Error("wildcard should match any value")
	}
}

func TestMatchesField_StepValue(t *testing.T) {
	if !matchesField("*/5", 15, 0, 59) {
		t.Error("15 should match */5")
	}
	if matchesField("*/5", 17, 0, 59) {
		t.Error("17 should not match */5")
	}
}

func TestMatchesField_List(t *testing.T) {
	if !matchesField("1,15,30", 15, 1, 31) {
		t.Error("15 should match list")
	}
	if matchesField("1,15,30", 10, 1, 31) {
		t.Error("10 should not match list")
	}
}

func TestMatchesField_Range(t *testing.T) {
	if !matchesField("10-20", 15, 1, 31) {
		t.Error("15 should be in range 10-20")
	}
	if matchesField("10-20", 25, 1, 31) {
		t.Error("25 should not be in range 10-20")
	}
}

func TestMatchesWeekday_Sunday(t *testing.T) {
	if !matchesWeekday("0", time.Sunday) {
		t.Error("0 should match Sunday")
	}
	if !matchesWeekday("7", time.Sunday) {
		t.Error("7 should match Sunday")
	}
}
