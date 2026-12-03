package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	ansiReset     = "\x1b[0m"
	ansiRed       = "\x1b[31m"
	ansiBrightRed = "\x1b[91m"
	ansiGray      = "\x1b[90m"
	ansiGreenBg   = "\x1b[42m"
	ansiBlack     = "\x1b[30m"
)

func termColor(isToday, isWeekend, isOff, isWork bool) string {
	if isToday {
		return ansiGreenBg + ansiBlack
	}
	switch {
	case isOff:
		return ansiRed
	case isWork:
		return ansiGray
	case isWeekend:
		return ansiBrightRed
	}
	return ""
}

func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if inTag {
			if r == '>' {
				inTag = false
			}
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func renderTerm(y, m int, today time.Time) string {
	offset := monthOffset(firstOfMonth(y, m))
	rows := (daysInMonth(y, m) + offset + 6) / 7

	type tcell struct {
		text  string
		sub   string
		color string
	}
	grid := make([][]tcell, rows)
	for i := range grid {
		grid[i] = make([]tcell, 7)
	}
	for d := 1; d <= daysInMonth(y, m); d++ {
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
		info := dayInfo(y, m, d)
		wd := int(t.Weekday())
		isWeekend := wd == 0 || wd == 6
		isToday := t.Year() == today.Year() && t.Month() == today.Month() && t.Day() == today.Day()
		text, sub := fwDigits(strconv.Itoa(d)), info.Sub
		text, sub = padFull(text), padFull(sub)
		col := (d - 1 + offset) % 7
		grid[(d-1+offset)/7][col] = tcell{
			text:  text,
			sub:   sub,
			color: termColor(isToday, isWeekend, info.Off, info.Work),
		}
	}

	blank := strings.Repeat("\u3000", cellW)
	var b strings.Builder
	title := fwDigits(fmt.Sprintf("%d年%d月", y, m)) + "\u3000" + lunarTitle(y, m)
	b.WriteString(padCenter(title, titleW) + "\n")

	var wh strings.Builder
	for _, h := range weekHeaders {
		if h == "六" || h == "日" {
			wh.WriteString(ansiBrightRed + padFull(h) + ansiReset)
		} else {
			wh.WriteString(padFull(h))
		}
	}
	b.WriteString(wh.String() + "\n")

	for rIdx, row := range grid {
		var l1, l2 strings.Builder
		for _, c := range row {
			if c.text == "" {
				l1.WriteString(blank)
				l2.WriteString(blank)
				continue
			}
			if c.color != "" {
				l1.WriteString(c.color + c.text + ansiReset)
				l2.WriteString(c.color + c.sub + ansiReset)
			} else {
				l1.WriteString(c.text)
				l2.WriteString(c.sub)
			}
		}
		b.WriteString(l1.String() + "\n")
		b.WriteString(l2.String() + "\n")
		if rIdx != len(grid)-1 {
			b.WriteString(blank + "\n")
		}
	}

	b.WriteString(strings.Repeat("ー", 7*cellW) + "\n")
	b.WriteString(stripTags(todayLine(today)) + "\n")
	if cd := countdownText(today); cd != "" {
		b.WriteString(padVisualCenter(cd) + "\n")
	}
	return b.String()
}
