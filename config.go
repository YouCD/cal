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
	exe, err := os.Executable()
	if err == nil {
		p := filepath.Join(filepath.Dir(exe), "holiday.yaml")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if wd, err := os.Getwd(); err == nil {
		return filepath.Join(wd, "holiday.yaml")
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
