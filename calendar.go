package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	cellW  = 4
	rowW   = 7 * cellW * 2
	titleW = 7 * cellW
)

var (
	weekHeaders = []string{"一", "二", "三", "四", "五", "六", "日"}
	weekNames   = []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
)

const (
	cFg     = "#cfcfcf"
	cDim    = "#7a7a7a"
	cRed    = "#FF5555"
	cRedDim = "#c75c5c"
	cWork   = "#8a8a8a"
	cBgTdy  = "#8CE000"
	cFgTdy  = "#1d1d1d"
)

func fwDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r - '0' + '０')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func padFull(s string) string {
	body := s
	if utf8.RuneCountInString(s) < cellW-2 {
		body = s + strings.Repeat("\u3000", (cellW-2)-utf8.RuneCountInString(s))
	}
	side := (cellW - 2) / 2
	return strings.Repeat("\u3000", side) + body + strings.Repeat("\u3000", side)
}

func isWideRune(r rune) bool {
	return r >= 0x1100 && r <= 0x115F ||
		r >= 0x2E80 && r <= 0xA4CF ||
		r >= 0xAC00 && r <= 0xD7A3 ||
		r >= 0xF900 && r <= 0xFAFF ||
		r >= 0xFE30 && r <= 0xFE4F ||
		r >= 0xFF00 && r <= 0xFF60 ||
		r >= 0xFFE0 && r <= 0xFFE6
}

func visualWidth(s string) int {
	n := 0
	inTag := false
	for _, r := range s {
		if inTag {
			if r == '>' {
				inTag = false
			}
			continue
		}
		if r == '<' {
			inTag = true
			continue
		}
		if isWideRune(r) {
			n += 2
		} else {
			n++
		}
	}
	return n
}

func padVisual(s string, w int) string {
	gap := w - visualWidth(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat("\u3000", (gap+1)/2)
}

func padVisualCenter(s string, w int) string {
	gap := w - visualWidth(s)
	if gap <= 0 {
		return s
	}
	left := gap / 2
	right := gap - left
	return strings.Repeat("\u3000", left/2) + strings.Repeat(" ", left%2) + s + strings.Repeat(" ", right%2) + strings.Repeat("\u3000", right/2)
}

func padCenter(s string, w int) string {
	gap := w - utf8.RuneCountInString(s)
	if gap <= 0 {
		return s
	}
	left := gap / 2
	return strings.Repeat("\u3000", left) + s + strings.Repeat("\u3000", gap-left)
}

type cell struct {
	text string
	sub  string
}

func cellAttr(isToday, isWeekend, isOff, isWork bool) (string, string) {
	if isToday {
		return " foreground='" + cFgTdy + "' background='" + cBgTdy + "'", " weight='700'"
	}
	fg := cFg
	switch {
	case isOff:
		fg = cRed
	case isWork:
		fg = cWork
	case isWeekend:
		fg = cRedDim
	}
	return " foreground='" + fg + "'", ""
}

func firstOfMonth(y, m int) time.Time {
	return time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.Local)
}

func daysInMonth(y, m int) int {
	return firstOfMonth(y, m).AddDate(0, 1, 0).AddDate(0, 0, -1).Day()
}

func monthOffset(t time.Time) int {
	return (int(t.Weekday()) + 6) % 7
}

func blankCell() string {
	return strings.Repeat("\u3000", cellW)
}

func renderCalendar(y, m int, today time.Time) string {
	nb := daysInMonth(y, m)
	offset := monthOffset(firstOfMonth(y, m))

	cells := make([][]cell, (nb+offset+6)/7)
	for i := range cells {
		cells[i] = make([]cell, 7)
	}
	for d := 1; d <= nb; d++ {
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.Local)
		info := dayInfo(y, m, d)
		wd := int(t.Weekday())
		isWeekend := wd == 0 || wd == 6
		isToday := t.Year() == today.Year() && t.Month() == today.Month() && t.Day() == today.Day()
		attr, weight := cellAttr(isToday, isWeekend, info.Off, info.Work)
		col := (d - 1 + offset) % 7
		text, sub := fwDigits(fmt.Sprint(d)), info.Sub
		text, sub = padFull(text), padFull(sub)
		cells[(d-1+offset)/7][col] = cell{
			text: fmt.Sprintf("<span%s%s>%s</span>", attr, weight, text),
			sub:  fmt.Sprintf("<span%s%s>%s</span>", attr, weight, sub),
		}
	}

	var b strings.Builder
	title := fwDigits(fmt.Sprintf("%d年%d月", y, m)) + "\u3000" + lunarTitle(y, m)
	b.WriteString("<span font='" + fontName() + "' foreground='" + cFg + "'>" + padCenter(title, titleW) + "</span>\n")
	b.WriteString("<span font='" + fontName() + "'>")
	var wh strings.Builder
	for _, h := range weekHeaders {
		fg := cFg
		if h == "六" || h == "日" {
			fg = cRedDim
		}
		cell := padFull(h)
		wh.WriteString(fmt.Sprintf("<span foreground='%s'>%s</span>", fg, cell))
	}
	b.WriteString(padVisualCenter(wh.String(), rowW))
	b.WriteString("</span>\n")

	for idx, row := range cells {
		var line1, line2 strings.Builder
		for _, c := range row {
			if c.text == "" {
				line1.WriteString(blankCell())
				line2.WriteString(blankCell())
			} else {
				line1.WriteString(c.text)
				line2.WriteString(c.sub)
			}
		}
		b.WriteString("<span font='" + fontName() + "'>")
		b.WriteString(padVisualCenter(line1.String(), rowW))
		b.WriteString("</span>\n")
		b.WriteString("<span font='" + fontName() + "'>")
		b.WriteString(padVisualCenter(line2.String(), rowW))
		b.WriteString("</span>\n")
		if idx != len(cells)-1 {
			b.WriteString("<span font='" + fontName() + "' size='xx-small'>")
			b.WriteString(strings.Repeat("\u3000", 7*cellW))
			b.WriteString("</span>\n")
		}
	}

	b.WriteString("<span font='" + fontName() + "' foreground='" + cDim + "'>")
	b.WriteString(strings.Repeat("ー", 7*cellW))
	b.WriteString("</span>\n")
	b.WriteString("<span font='" + fontName() + "'>")
	b.WriteString(todayLine(today))
	b.WriteString("</span>")
	if cd := countdownText(today); cd != "" {
		b.WriteString("\n<span font='" + fontName() + "' size='xx-small'>" + strings.Repeat("\u3000", 7*cellW) + "</span>\n")
		b.WriteString("<span font='" + fontName() + "' foreground='" + cRed + "'>" + padVisualCenter(cd, rowW) + "</span>")
	}
	return b.String()
}

func todayLine(today time.Time) string {
	info := dayInfo(today.Year(), int(today.Month()), today.Day())
	lunar := simpleLunar(today)
	parts := []string{
		fmt.Sprintf("%d月%d日 %s", today.Month(), today.Day(), weekNames[int(today.Weekday())]),
		"农历" + lunar,
	}
	if info.Name != "" {
		switch {
		case info.Off:
			parts = append(parts, info.Name+"放假")
		case info.Work:
			parts = append(parts, info.Name+"补班")
		}
	} else if !info.Lunar {
		parts = append(parts, info.Sub)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("<span foreground='%s'>", cFg))
	b.WriteString(padVisualCenter(strings.Join(parts, "  "), rowW))
	b.WriteString("</span>")
	return b.String()
}
