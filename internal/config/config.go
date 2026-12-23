package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
    DbUrl string `json:"db_url"`
    Username string `json:"current_user_name"` //JSON file that doesn't have "current_user_name" yet, Go's JSON decoder won't complain—it will just leave that field as an empty string ("").
}

func (c *Config) SetUser(username string) error {
    c.Username = username
    data, err := json.Marshal(c)
    if err != nil {
        return fmt.Errorf("error at marshaling json: %v", err)
    }
    configPath, err := getConfigFilePath()
    if err != nil {
        return fmt.Errorf("reading config in SetUser: %v", err)
    }
    //0644 is just the standard file permissions
    if err := os.WriteFile(configPath, data, 0644); err != nil {
        return fmt.Errorf("error at setting user: %v", err)
    }
    return nil
}

const configFileName = ".gatorconfig.json"

// Store config in the user's home directory (~) so the CLI can find it from
// any working directory and to keep database credentials out of version control.
func getConfigFilePath() (string, error) {
    homeDir, err := os.UserHomeDir()
    if err != nil {
        return "", fmt.Errorf("error getting homedir: %w", err)
    }
    return filepath.Join(homeDir, configFileName), nil
}

func Read() (*Config, error) {
    configPath, err := getConfigFilePath()
    if err != nil {
        return nil, fmt.Errorf("reading config: %w", err)
    }
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("reading config: %w", err)
    }

    config := Config{}
    if err := json.Unmarshal(data, &config); err != nil {
        return nil, fmt.Errorf("parsing config: %w", err)
    }
    return &config, nil
}