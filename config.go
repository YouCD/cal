package main

import (
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

type Event struct {
	Name   string `yaml:"name"`
	Remark string `yaml:"remark"`
	Month  int    `yaml:"month"`
	Day    int    `yaml:"day"`
	Lunar  bool   `yaml:"lunar"`
}

type Config struct {
	Font   string  `yaml:"font"`
	Events []Event `yaml:"events"`
}

const defaultFont = "Noto Sans CJK SC"

var (
	fontOnce sync.Once
	calFont  = defaultFont
)

func fontName() string {
	fontOnce.Do(func() {
		data, err := os.ReadFile(configPath())
		if err != nil {
			return
		}
		var cfg Config
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return
		}
		if cfg.Font != "" {
			calFont = cfg.Font
		}
	})
	return calFont
}

func configPath() string {
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, ".config", "cal", "holiday.yaml")
	}
	return "holiday.yaml"
}

func loadEvents() []Event {
	data, err := os.ReadFile(configPath())
	if err != nil {
		return nil
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil
	}
	return cfg.Events
}
