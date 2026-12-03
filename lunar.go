package main

import (
	"container/list"
	"time"

	"github.com/6tail/lunar-go/HolidayUtil"
	"github.com/6tail/lunar-go/calendar"
)

type DayInfo struct {
	Sub   string
	Lunar bool
	Off   bool
	Work  bool
	Name  string
}

var blockedSolarFestivals = map[string]bool{
	"全国中小学生安全教育日": true,
	"母亲节":         true,
	"全国助残日":       true,
	"全民国防教育日":     true,
	"世界住房日":       true,
	"感恩节":         true,
}

func firstText(l *list.List) string {
	if l == nil || l.Front() == nil {
		return ""
	}
	if s, ok := l.Front().Value.(string); ok {
		return s
	}
	return ""
}

func firstTextExcept(l *list.List) string {
	if l == nil {
		return ""
	}
	for e := l.Front(); e != nil; e = e.Next() {
		if s, ok := e.Value.(string); ok && !blockedSolarFestivals[s] {
			return s
		}
	}
	return ""
}

func truncate2(s string) string {
	r := []rune(s)
	if len(r) <= 2 {
		return s
	}
	return string(r[:2])
}

func dayInfo(y, m, d int) DayInfo {
	solar := calendar.NewSolarFromYmd(y, m, d)
	lunar := solar.GetLunar()
	info := DayInfo{}
	if h := HolidayUtil.GetHolidayByYmd(y, m, d); h != nil {
		info.Name = h.GetName()
		info.Off = !h.IsWork()
		info.Work = h.IsWork()
	}
	if s := firstText(lunar.GetFestivals()); s != "" {
		info.Sub = truncate2(s)
	} else if s := firstTextExcept(solar.GetFestivals()); s != "" {
		info.Sub = truncate2(s)
	} else if s := lunar.GetJieQi(); s != "" {
		info.Sub = s
	} else {
		info.Sub = lunar.GetDayInChinese()
		info.Lunar = true
	}
	return info
}

func lunarTitle(y, m int) string {
	l := calendar.NewSolarFromYmd(y, m, 1).GetLunar()
	mo := l.GetMonthInChinese()
	if mo != "正" {
		mo += "月"
	}
	return l.GetYearInGanZhi() + l.GetYearShengXiao() + "年" + mo
}

func simpleLunar(t time.Time) string {
	l := calendar.NewSolarFromYmd(t.Year(), int(t.Month()), t.Day()).GetLunar()
	m := l.GetMonthInChinese()
	if m == "正" {
		m = "正月"
	} else if m != "" {
		m += "月"
	}
	return m + l.GetDayInChinese()
}
