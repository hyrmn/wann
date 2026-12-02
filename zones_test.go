package main

import (
	"testing"
	"time"
)

func TestResolveLocation(t *testing.T) {
	cases := map[string]string{
		"Berlin":     "Europe/Berlin",
		"berlin":     "Europe/Berlin",
		"BERLIN":     "Europe/Berlin",
		"New York":   "America/New_York",
		"new york":   "America/New_York",
		"new_york":   "America/New_York",
		"Asia/Tokyo": "Asia/Tokyo",
		"UTC":        "UTC",
	}
	for input, want := range cases {
		loc, err := resolveLocation(input)
		if err != nil {
			t.Errorf("resolveLocation(%q) error: %v", input, err)
			continue
		}
		if loc.String() != want {
			t.Errorf("resolveLocation(%q) = %q, want %q", input, loc, want)
		}
	}
}

func TestResolveLocationUnknown(t *testing.T) {
	if _, err := resolveLocation("Atlantis"); err == nil {
		t.Error("resolveLocation(\"Atlantis\") expected error, got nil")
	}
}

func TestConvert(t *testing.T) {
	berlin, _ := resolveLocation("Berlin")
	tokyo, _ := resolveLocation("Tokyo")

	// 2026-01-15 14:00 in Berlin (CET, UTC+1) is 22:00 in Tokyo (JST, UTC+9).
	src := time.Date(2026, 1, 15, 14, 0, 0, 0, berlin)
	got := convert(src, tokyo)
	if got.Hour() != 22 || got.Day() != 15 {
		t.Errorf("14:00 Berlin winter = %v in Tokyo, want 22:00 same day", got)
	}

	// Crossing midnight: 23:30 Berlin is 07:30 next day in Tokyo.
	src = time.Date(2026, 1, 15, 23, 30, 0, 0, berlin)
	got = convert(src, tokyo)
	if got.Hour() != 7 || got.Minute() != 30 || got.Day() != 16 {
		t.Errorf("23:30 Berlin = %v in Tokyo, want 07:30 next day", got)
	}

	// DST: Berlin is CEST (UTC+2) in July, so 14:00 Berlin = 21:00 Tokyo.
	src = time.Date(2026, 7, 15, 14, 0, 0, 0, berlin)
	got = convert(src, tokyo)
	if got.Hour() != 21 {
		t.Errorf("14:00 Berlin summer = %v in Tokyo, want 21:00", got)
	}
}

func TestDayShift(t *testing.T) {
	berlin, _ := resolveLocation("Berlin")
	tokyo, _ := resolveLocation("Tokyo")
	ny, _ := resolveLocation("New York")

	same := time.Date(2026, 1, 15, 14, 0, 0, 0, berlin)
	if s := dayShift(same, convert(same, tokyo)); s != "" {
		t.Errorf("same day: got %q, want \"\"", s)
	}

	next := time.Date(2026, 1, 15, 23, 30, 0, 0, berlin)
	if s := dayShift(next, convert(next, tokyo)); s != " (+1 day)" {
		t.Errorf("next day: got %q, want \" (+1 day)\"", s)
	}

	prev := time.Date(2026, 1, 15, 2, 0, 0, 0, berlin)
	if s := dayShift(prev, convert(prev, ny)); s != " (-1 day)" {
		t.Errorf("previous day: got %q, want \" (-1 day)\"", s)
	}
}
