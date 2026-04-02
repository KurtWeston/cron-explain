package parser

import (
	"testing"
)

func TestParse_StandardFiveFields(t *testing.T) {
	fields, err := Parse("30 2 * * 1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fields.Minute != "30" || fields.Hour != "2" || fields.Weekday != "1" {
		t.Errorf("fields mismatch: got %+v", fields)
	}
	if fields.Second != "" {
		t.Error("expected no second field")
	}
}

func TestParse_SixFieldsWithSeconds(t *testing.T) {
	fields, err := Parse("15 30 2 * * 1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fields.Second != "15" || fields.Minute != "30" {
		t.Errorf("fields mismatch: got %+v", fields)
	}
}

func TestParse_SevenFieldsWithYear(t *testing.T) {
	fields, err := Parse("0 30 2 * * 1 2024")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fields.Year != "2024" {
		t.Errorf("expected year 2024, got %s", fields.Year)
	}
}

func TestParse_SpecialStrings(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"@yearly", "0 0 1 1 *"},
		{"@monthly", "0 0 1 * *"},
		{"@daily", "0 0 * * *"},
		{"@hourly", "0 * * * *"},
	}
	for _, tt := range tests {
		fields, err := Parse(tt.input)
		if err != nil {
			t.Errorf("%s: unexpected error %v", tt.input, err)
		}
		if fields == nil {
			t.Errorf("%s: got nil fields", tt.input)
		}
	}
}

func TestParse_InvalidFieldCount(t *testing.T) {
	tests := []string{
		"30 2",
		"30 2 *",
		"30 2 * *",
		"30 2 * * * * * *",
	}
	for _, expr := range tests {
		_, err := Parse(expr)
		if err == nil {
			t.Errorf("%s: expected error for invalid field count", expr)
		}
	}
}

func TestParse_InvalidFieldValues(t *testing.T) {
	tests := []struct {
		expr string
		name string
	}{
		{"60 2 * * *", "minute out of range"},
		{"30 24 * * *", "hour out of range"},
		{"30 2 32 * *", "day out of range"},
		{"30 2 * 13 *", "month out of range"},
		{"30 2 * * 8", "weekday out of range"},
	}
	for _, tt := range tests {
		_, err := Parse(tt.expr)
		if err == nil {
			t.Errorf("%s: expected error for %s", tt.expr, tt.name)
		}
	}
}

func TestParse_SpecialCharacters(t *testing.T) {
	fields, err := Parse("*/5 0-23 1,15 * ?")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fields.Minute != "*/5" || fields.Hour != "0-23" || fields.Day != "1,15" {
		t.Errorf("special characters not preserved: %+v", fields)
	}
}
