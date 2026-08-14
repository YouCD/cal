package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

func timeText(t time.Time, showDate bool) string {
	base := fmt.Sprintf("%s %s", weekNames[int(t.Weekday())], t.Format("15:04:05"))
	if showDate {
		return base + " " + t.Format("01-02")
	}
	return base
}

func isTTY(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

func main() {
	args := os.Args[1:]

	showDate := false
	term := false
	jsonOut := false
	var sub []string
	for _, a := range args {
		switch a {
		case "-d", "--date":
			showDate = true
		case "-t", "--term":
			term = true
		case "-j", "--json":
			jsonOut = true
		default:
			sub = append(sub, a)
		}
	}
	if len(sub) > 0 {
		switch sub[0] {
		case "next":
			shiftMonth(1)
		case "prev":
			shiftMonth(-1)
		case "today":
			resetState()
		}
	}

	now := time.Now()
	y, m := readState()

	if len(sub) >= 2 {
		if mm, err1 := strconv.Atoi(sub[0]); err1 == nil && mm >= 1 && mm <= 12 {
			if yy, err2 := strconv.Atoi(sub[1]); err2 == nil && yy >= 1 && yy <= 9999 {
				y, m = yy, mm
			}
		}
	}

	if term || (isTTY(os.Stdout) && !jsonOut) {
		fmt.Print(renderTerm(y, m, now))
		return
	}

	tooltip := renderCalendar(y, m, now)

	out := map[string]string{
		"text":    timeText(now, showDate),
		"tooltip": tooltip,
	}
	data, err := json.Marshal(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(string(data))
}
