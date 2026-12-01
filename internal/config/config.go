package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Transport identifies the MCP transport used by the server.
type Transport string

const (
	TransportStdio          Transport = "stdio"
	TransportStreamableHTTP Transport = "streamable-http"
)

const (
	envTransport   = "NUTRITION_SAUCE_TRANSPORT"
	envHTTPAddress = "NUTRITION_SAUCE_HTTP_ADDRESS"
	envDatasetPath = "NUTRITION_SAUCE_DATASET_PATH"

	defaultTransport   = TransportStdio
	defaultHTTPAddress = "127.0.0.1:8080"
	defaultDatasetPath = "data/food.json"
)

// Config contains the server transport and catalog settings.
type Config struct {
	Transport   Transport
	HTTPAddress string
	DatasetPath string
}

// Load reads configuration from environment variables and applies defaults.
// The supported variables are NUTRITION_SAUCE_TRANSPORT,
// NUTRITION_SAUCE_HTTP_ADDRESS, and NUTRITION_SAUCE_DATASET_PATH.
func Load() (Config, error) {
	config := Config{
		Transport:   defaultTransport,
		HTTPAddress: defaultHTTPAddress,
		DatasetPath: defaultDatasetPath,
	}

	if value := strings.TrimSpace(os.Getenv(envTransport)); value != "" {
		config.Transport = Transport(value)
	}
	if value := strings.TrimSpace(os.Getenv(envHTTPAddress)); value != "" {
		config.HTTPAddress = value
	}
	if value := strings.TrimSpace(os.Getenv(envDatasetPath)); value != "" {
		config.DatasetPath = value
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
