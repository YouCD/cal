package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func statePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".cache", "waybar-cal")
}

func readState() (int, int) {
	data, err := os.ReadFile(statePath())
	if err == nil {
		parts := strings.SplitN(strings.TrimSpace(string(data)), "-", 2)
		if len(parts) == 2 {
			y, e1 := strconv.Atoi(parts[0])
			m, e2 := strconv.Atoi(parts[1])
			if e1 == nil && e2 == nil && y >= 1900 && y <= 2100 && m >= 1 && m <= 12 {
				return y, m
			}
		}
	}
	t := time.Now()
	return t.Year(), int(t.Month())
}

func writeState(y, m int) error {
	return os.WriteFile(statePath(), []byte(fmt.Sprintf("%d-%02d", y, m)), 0o644)
}

func shiftMonth(delta int) {
	y, m := readState()
	nm := m + delta
	ny := y
	for nm > 12 {
		nm -= 12
		ny++
	}
	for nm < 1 {
		nm += 12
		ny--
	}
	writeState(ny, nm)
}

func resetState() {
	t := time.Now()
	writeState(t.Year(), int(t.Month()))
}
