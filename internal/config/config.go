package config

import (
	"os"
	"encoding/json"
)

const configFileName = ".gatorconfig.json"

type Config struct {
	DbUrl string `json: "db_url"`
	CurrentUserName string `json: "current_user_name"`
}

func Read() (Config, error) {
	var config Config
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return config, err
	}

	configJson, err := os.ReadFile(configFilePath)
	if err != nil {
		return config, err
	}

	err = json.Unmarshal(configJson, &config)
	if err != nil {
		return config, err
	}

	return config, nil

}

func SetUser(config Config, user string) error {
	config.CurrentUserName = user
	return write(config)
}

func getConfigFilePath() (string, error) {
	homeFilePath, error := os.UserHomeDir()
	if (error != nil) {
		return "", error
	} else {
		return homeFilePath + "/" + configFileName, nil
	}
}

func write(config Config) error {
	configFilePath, err := getConfigFilePath()
	if err != nil {
		return err
	}

	jsonConfig, err := json.Marshal(config)
	if (err != nil) {
		return err
	}

	f, err := os.Create(configFilePath)
	defer f.Close()

	if err != nil {
		return err
	}

	f.WriteString(string(jsonConfig))

	return nil
}