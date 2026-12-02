package main

import (
	"fmt"
	"strings"
	"time"
)

// cities maps common city names (lowercase) to IANA time zone names.
var cities = map[string]string{
	// Europe
	"berlin":    "Europe/Berlin",
	"london":    "Europe/London",
	"paris":     "Europe/Paris",
	"madrid":    "Europe/Madrid",
	"rome":      "Europe/Rome",
	"amsterdam": "Europe/Amsterdam",
	"stockholm": "Europe/Stockholm",
	"vienna":    "Europe/Vienna",
	"zurich":    "Europe/Zurich",
	"moscow":    "Europe/Moscow",
	"istanbul":  "Europe/Istanbul",
	"athens":    "Europe/Athens",
	"helsinki":  "Europe/Helsinki",
	"dublin":    "Europe/Dublin",
	"lisbon":    "Europe/Lisbon",
	"kyiv":      "Europe/Kyiv",

	// Americas
	"new york":      "America/New_York",
	"los angeles":   "America/Los_Angeles",
	"san francisco": "America/Los_Angeles",
	"chicago":       "America/Chicago",
	"denver":        "America/Denver",
	"toronto":       "America/Toronto",
	"vancouver":     "America/Vancouver",
	"mexico city":   "America/Mexico_City",
	"sao paulo":     "America/Sao_Paulo",
	"buenos aires":  "America/Argentina/Buenos_Aires",
	"santiago":      "America/Santiago",

	// Asia & Oceania
	"tokyo":     "Asia/Tokyo",
	"singapore": "Asia/Singapore",
	"hong kong": "Asia/Hong_Kong",
	"shanghai":  "Asia/Shanghai",
	"beijing":   "Asia/Shanghai",
	"seoul":     "Asia/Seoul",
	"mumbai":    "Asia/Kolkata",
	"delhi":     "Asia/Kolkata",
	"bangkok":   "Asia/Bangkok",
	"jakarta":   "Asia/Jakarta",
	"dubai":     "Asia/Dubai",
	"sydney":    "Australia/Sydney",
	"melbourne": "Australia/Melbourne",
	"auckland":  "Pacific/Auckland",

	// Africa
	"cairo":        "Africa/Cairo",
	"lagos":        "Africa/Lagos",
	"nairobi":      "Africa/Nairobi",
	"johannesburg": "Africa/Johannesburg",
	"casablanca":   "Africa/Casablanca",

	// Named zones
	"utc": "UTC",
	"gmt": "Etc/GMT",
}

// resolveLocation turns a user argument into a *time.Location. It accepts
// city names from the cities map (case-insensitive, "_" works as a space)
// and full IANA names such as "America/New_York".
func resolveLocation(name string) (*time.Location, error) {
	key := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), "_", " "))
	if iana, ok := cities[key]; ok {
		return time.LoadLocation(iana)
	}
	if loc, err := time.LoadLocation(name); err == nil {
		return loc, nil
	}
	return nil, fmt.Errorf("unknown place %q (try a city like \"Tokyo\" or an IANA zone like \"Europe/Berlin\")", name)
}

// convert expresses t (which is in the from location) in the to location.
func convert(t time.Time, to *time.Location) time.Time {
	return t.In(to)
}

// dayShift describes the calendar-day difference between a and b as a short
// suffix: "" for the same day, "(+1 day)", "(-1 day)", etc.
func dayShift(a, b time.Time) string {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	diff := int(time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC).Sub(
		time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)).Hours() / 24)
	switch {
	case diff == 0:
		return ""
	case diff == 1:
		return " (+1 day)"
	case diff == -1:
		return " (-1 day)"
	default:
		return fmt.Sprintf(" (%+d days)", diff)
	}
}
