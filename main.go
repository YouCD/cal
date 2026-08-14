package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

func timeText(t time.Time, showDate bool) string {
	base := fmt.Sprintf("%s %s", weekNames[int(t.Weekday())], t.Format("15:04:05"))
	if showDate {
		return base + " " + t.Format("01-02")
	}
	return base
}

func main() {
	args := os.Args[1:]

	showDate := false
	var sub []string
	for _, a := range args {
		switch a {
		case "-d", "--date":
			showDate = true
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
