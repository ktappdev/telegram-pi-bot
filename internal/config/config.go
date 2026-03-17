package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Telegram TelegramConfig `yaml:"telegram"`
	Server   ServerConfig   `yaml:"server"`
	PII      PIIConfig      `yaml:"pii"`
}

type TelegramConfig struct {
	BotToken string `yaml:"bot_token"`
}

type ServerConfig struct {
	Port int `yaml:"port"`
}

type PIIConfig struct {
	Path         string   `yaml:"path"`
	Args         []string `yaml:"args"`
	SlashCommand string   `yaml:"slash_command"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Normalize and validate
	cfg.Telegram.BotToken = strings.TrimSpace(cfg.Telegram.BotToken)
	cfg.PII.Path = strings.TrimSpace(cfg.PII.Path)
	cfg.PII.SlashCommand = strings.TrimSpace(cfg.PII.SlashCommand)

	if cfg.Telegram.BotToken == "" {
		return nil, fmt.Errorf("telegram.bot_token is required")
	}
	if cfg.PII.Path == "" {
		return nil, fmt.Errorf("pii.path is required")
	}
	if cfg.PII.SlashCommand == "" {
		return nil, fmt.Errorf("pii.slash_command is required")
	}

	// Validate pii path exists and is executable
	if err := validateExecutable(cfg.PII.Path); err != nil {
		return nil, fmt.Errorf("pii.path validation failed: %w", err)
	}

	return &cfg, nil
}

func validateExecutable(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file does not exist: %s", path)
		}
		return fmt.Errorf("cannot stat file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("path is a directory: %s", path)
	}

	// Check executable bit
	if info.Mode()&0111 == 0 {
		return fmt.Errorf("file is not executable: %w", path)
	}

	return nil
}

func (c *Config) ServerTimeout() time.Duration {
	return 30 * time.Second
}
