package config

import (
	"encoding/json"
	"os"
)

type LogSource struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Type string `json:"type"`
}

func LoadConfig(path string) ([]LogSource, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var configs []LogSource
	err = json.Unmarshal(file, &configs)
	if err != nil {
		return nil, err
	}

	return configs, nil
}
