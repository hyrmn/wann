package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const usage = `wann - convert a time between places

Usage:
  wann <time|now> <from> <to>

Arguments:
  time   Time in 24h "HH:MM" format (today's date), or "now"
  from   City ("Berlin") or IANA zone ("Europe/Berlin")
  to     City ("Tokyo") or IANA zone ("Asia/Tokyo")

Examples:
  wann 14:00 Berlin Tokyo
  wann now "New York" London
  wann 09:30 Europe/Berlin America/Los_Angeles
`

func main() {
	if len(os.Args) != 4 {
		fmt.Print(usage)
		os.Exit(2)
	}
	timeArg, fromArg, toArg := os.Args[1], os.Args[2], os.Args[3]

	from, err := resolveLocation(fromArg)
	if err != nil {
		fatal(err)
	}
	to, err := resolveLocation(toArg)
	if err != nil {
		fatal(err)
	}

	var t time.Time
	if strings.EqualFold(timeArg, "now") {
		t = time.Now().In(from)
	} else {
		parsed, err := time.ParseInLocation("15:04", timeArg, from)
		if err != nil {
			fatal(fmt.Errorf("invalid time %q (use 24h HH:MM, or \"now\")", timeArg))
		}
		// Anchor to today's date in the source zone so DST rules apply.
		now := time.Now().In(from)
		t = time.Date(now.Year(), now.Month(), now.Day(),
			parsed.Hour(), parsed.Minute(), 0, 0, from)
	}

	out := convert(t, to)
	fmt.Printf("%s in %s is %s in %s%s\n",
		t.Format("15:04"), placeName(fromArg, t),
		out.Format("15:04"), placeName(toArg, out),
		dayShift(t, out))
}

// placeName returns the user's argument with the zone abbreviation appended,
// e.g. "Berlin (CET)".
func placeName(arg string, t time.Time) string {
	abbr, _ := t.Zone()
	return fmt.Sprintf("%s (%s)", arg, abbr)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "wann:", err)
	os.Exit(1)
}
