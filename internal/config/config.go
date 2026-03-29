package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	DbURL    string `json:"db_url"`
	Username string `json:"username"`
}

func getConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("Could not get user home dir")
	}
	configPath := fmt.Sprintf("%s/.gatorconfig.json", home)
	_, err = os.Stat(configPath)
	if err != nil {
		return "", fmt.Errorf("Config file does not exist")
	}
	return configPath, nil
}

func ReadConfig() (Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return Config{}, fmt.Errorf("Could not get config path: %v", err)
	}
	file, err := os.Open(configPath)
	if err != nil {
		return Config{}, fmt.Errorf("Could not open config file: %v", err)
	}
	defer file.Close()

	var config Config
	err = json.NewDecoder(file).Decode(&config)
	if err != nil {
		return Config{}, fmt.Errorf("Could not decode config file: %v", err)

	}
	return config, err
}

func writeConfig(config *Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("Could not get config path: %v", err)
	}
	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("Could not create config file: %v", err)
	}
	defer file.Close()

	err = json.NewEncoder(file).Encode(config)
	if err != nil {
		return fmt.Errorf("Could not encode config file: %v", err)
	}
	return nil
}

func SetUsername(username string) error {
	config, err := ReadConfig()
	if err != nil {
		return fmt.Errorf("Could not read config: %v", err)
	}
	config.Username = username
	err = writeConfig(&config)
	if err != nil {
		return fmt.Errorf("Could not write config: %v", err)
	}
	return nil
}
