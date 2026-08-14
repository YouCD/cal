package main

import (
	"os"
	"path/filepath"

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
	Events []Event `yaml:"events"`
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
