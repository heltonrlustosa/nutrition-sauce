package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Transport identifies the MCP transport used by the server.
type Transport string

const (
	TransportStdio          Transport = "stdio"
	TransportStreamableHTTP Transport = "streamable-http"
)

// Config contains the server transport and catalog settings.
type Config struct {
	Transport   Transport `env:"NUTRITION_SAUCE_TRANSPORT" envDefault:"stdio"`
	HTTPAddress string    `env:"NUTRITION_SAUCE_HTTP_ADDRESS" envDefault:"127.0.0.1:8080"`
	DatasetPath string    `env:"NUTRITION_SAUCE_DATASET_PATH" envDefault:"data/food.json"`
}

// Load reads configuration from environment variables and applies defaults.
func Load() (Config, error) {
	var config Config
	if err := env.Parse(&config); err != nil {
		return Config{}, fmt.Errorf("parse environment configuration: %w", err)
	}

	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

// Validate checks that the configuration contains supported values.
func (config Config) Validate() error {
	switch config.Transport {
	case TransportStdio, TransportStreamableHTTP:
	default:
		return fmt.Errorf("unsupported MCP transport %q", config.Transport)
	}
	if strings.TrimSpace(config.DatasetPath) == "" {
		return fmt.Errorf("dataset path is required")
	}
	if strings.TrimSpace(config.HTTPAddress) == "" {
		return fmt.Errorf("HTTP listen address is required")
	}
	_, portText, err := net.SplitHostPort(config.HTTPAddress)
	if err != nil {
		return fmt.Errorf("invalid HTTP listen address %q: %w", config.HTTPAddress, err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid port in HTTP listen address %q", config.HTTPAddress)
	}
	return nil
}
