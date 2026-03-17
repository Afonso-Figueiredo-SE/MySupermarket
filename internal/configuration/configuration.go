package configuration

import (
	"encoding/json"
	"os"
)

type Configuration struct {
	DatabaseURL     string `json:"database_url"`
	Port            string `json:"server_port"`
	SecretKey       string `json:"secret_key"`
	BlockedDuration int64  `json:"blocked_Duration"`
	MaxAttempts     int8   `json:"max_attempts"`
}

func NewConfiguration() (*Configuration, error) {

	var config = &Configuration{}
	err := config.readConfiguration()

	return config, err
}

// readConfiguration loads the configurations needed
// from internal/configuration/config.json
func (c *Configuration) readConfiguration() error {

	file, err := os.OpenFile("internal/configuration/config.json", os.O_RDONLY, 0700)
	if err != nil {
		return err
	}

	err = json.NewDecoder(file).Decode(c)
	if err != nil {
		return err
	}

	err = file.Close()
	if err != nil {
		return err
	}

	return nil
}
