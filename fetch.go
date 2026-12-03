package main

import (
	"time"

	"github.com/6tail/lunar-go/HolidayUtil"
	"github.com/6tail/lunar-go/calendar"
)

type Day struct {
	Name     string
	Date     string
	IsOffDay bool
}

func fetchAll(year int) []Day {
	days := fetchYear(year)
	days = append(days, fetchEvents(year)...)
	return days
}

func fetchEvents(year int) []Day {
	var days []Day
	for _, b := range loadEvents() {
		var t time.Time
		if b.Lunar {
			solar := calendar.NewLunarFromYmd(year, b.Month, b.Day).GetSolar()
			t = time.Date(solar.GetYear(), time.Month(solar.GetMonth()), solar.GetDay(), 0, 0, 0, 0, time.Local)
		} else {
			t = time.Date(year, time.Month(b.Month), b.Day, 0, 0, 0, 0, time.Local)
		}
		if t.Year() != year {
			continue
		}
		name := b.Name
		if b.Remark != "" {
			name += b.Remark
		}
		days = append(days, Day{
			Name:     name,
			Date:     t.Format("2006-01-02"),
			IsOffDay: true,
		})
	}
	return days
}

func fetchYear(year int) []Day {
	holidays := HolidayUtil.GetHolidaysByYear(year)
	days := make([]Day, 0, holidays.Len()+10)
	for e := holidays.Front(); e != nil; e = e.Next() {
		h, ok := e.Value.(*HolidayUtil.Holiday)
		if !ok {
			continue
		}
		days = append(days, Day{
			Name:     h.GetName(),
			Date:     h.GetDay(),
			IsOffDay: !h.IsWork(),
		})
	}
	days = append(days, fetchLunarFestivals(year)...)
	return days
}

func fetchLunarFestivals(year int) []Day {
	var days []Day
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.Local)
	for d := start; d.Year() == year; d = d.AddDate(0, 0, 1) {
		solar := calendar.NewSolarFromYmd(d.Year(), int(d.Month()), d.Day())
		lunar := solar.GetLunar()
		for e := lunar.GetFestivals().Front(); e != nil; e = e.Next() {
			s, ok := e.Value.(string)
			if !ok {
				continue
			}
			days = append(days, Day{
				Name:     s,
				Date:     solar.ToYmd(),
				IsOffDay: true,
			})
		}
	}
	return days
}
