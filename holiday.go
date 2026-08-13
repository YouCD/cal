package main

import (
	"fmt"
	"time"
)

func getNextHoliday(based time.Time) (string, time.Time, time.Time) {
	today := time.Date(based.Year(), based.Month(), based.Day(), 0, 0, 0, 0, time.Local)

	for year := today.Year(); year <= today.Year()+1; year++ {
		days := fetchAll(year)
		if len(days) == 0 {
			continue
		}
		name, start, end := findNextHoliday(days, today)
		if name != "" {
			return name, start, end
		}
	}
	return "", time.Time{}, time.Time{}
}

func findNextHoliday(days []Day, after time.Time) (string, time.Time, time.Time) {
	starts := make(map[string]time.Time)
	ends := make(map[string]time.Time)
	for _, d := range days {
		if !d.IsOffDay {
			continue
		}
		t, err := time.Parse("2006-01-02", d.Date)
		if err != nil {
			continue
		}
		if existing, ok := starts[d.Name]; !ok || t.Before(existing) {
			starts[d.Name] = t
		}
		if existing, ok := ends[d.Name]; !ok || t.After(existing) {
			ends[d.Name] = t
		}
	}

	var bestName string
	var bestStart, bestEnd time.Time
	for name, start := range starts {
		if !start.Before(after) {
			if bestName == "" || start.Before(bestStart) {
				bestName = name
				bestStart = start
				bestEnd = ends[name]
			}
		}
	}
	return bestName, bestStart, bestEnd
}

func formatCountdown(name string, start, end time.Time, days int) string {
	if days == 0 {
		return fmt.Sprintf("今天是%s", name)
	}
	s := start.Format("01/02")
	e := end.Format("01/02")
	if s == e {
		return fmt.Sprintf("距离%s(%s)还有%d天", name, s, days)
	}
	return fmt.Sprintf("距离%s(%s-%s)还有%d天", name, s, e, days)
}

func countdownText(today time.Time) string {
	name, start, end := getNextHoliday(today)
	if name == "" {
		return ""
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	days := int(start.Sub(day).Hours() / 24)
	return formatCountdown(name, start, end, days)
}
