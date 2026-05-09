package config

import (
	"os"
	"encoding/json"
)

func Read() (ConfigJson, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return ConfigJson{}, err
	}
	var conJ ConfigJson
	rawFile, err := os.ReadFile(configPath)
	if err != nil {
		return ConfigJson{}, err
	}
	if err = json.Unmarshal(rawFile, &conJ); err != nil {
		return ConfigJson{}, err
	}
	return conJ, nil
}
