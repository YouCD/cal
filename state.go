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
	p := statePath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return fmt.Errorf("create state dir %s: %w", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, []byte(fmt.Sprintf("%d-%02d", y, m)), 0o644); err != nil {
		return fmt.Errorf("write state %s: %w", p, err)
	}
	return nil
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
	if err := writeState(ny, nm); err != nil {
		fmt.Fprintf(os.Stderr, "cal: %v\n", err)
	}
}

func resetState() {
	t := time.Now()
	if err := writeState(t.Year(), int(t.Month())); err != nil {
		fmt.Fprintf(os.Stderr, "cal: %v\n", err)
	}
}
