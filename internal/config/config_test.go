package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadUsesDefaults(t *testing.T) {
	for _, name := range []string{
		"NUTRITION_SAUCE_TRANSPORT",
		"NUTRITION_SAUCE_HTTP_ADDRESS",
		"NUTRITION_SAUCE_DATASET_PATH",
	} {
		value, wasSet := os.LookupEnv(name)
		require.NoError(t, os.Unsetenv(name))
		t.Cleanup(func() {
			if wasSet {
				_ = os.Setenv(name, value)
			} else {
				_ = os.Unsetenv(name)
			}
		})
	}

	got, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Transport:   TransportStdio,
		HTTPAddress: "127.0.0.1:8080",
		DatasetPath: "data/food.json",
	}, got)
}

func TestLoadUsesEnvironment(t *testing.T) {
	t.Setenv("NUTRITION_SAUCE_TRANSPORT", "streamable-http")
	t.Setenv("NUTRITION_SAUCE_HTTP_ADDRESS", "0.0.0.0:9090")
	t.Setenv("NUTRITION_SAUCE_DATASET_PATH", "/srv/nutrition/food.json")

	got, err := Load()
	require.NoError(t, err)
	require.Equal(t, Config{
		Transport:   TransportStreamableHTTP,
		HTTPAddress: "0.0.0.0:9090",
		DatasetPath: "/srv/nutrition/food.json",
	}, got)
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr string
	}{
		{
			name:   "stdio",
			config: Config{Transport: TransportStdio, HTTPAddress: "127.0.0.1:8080", DatasetPath: "data/food.json"},
		},
		{
			name:   "streamable http",
			config: Config{Transport: TransportStreamableHTTP, HTTPAddress: "localhost:8080", DatasetPath: "data/food.json"},
		},
		{
			name:    "unsupported transport",
			config:  Config{Transport: "websocket", HTTPAddress: "localhost:8080", DatasetPath: "data/food.json"},
			wantErr: "unsupported MCP transport",
		},
		{
			name:    "missing dataset",
			config:  Config{Transport: TransportStdio, HTTPAddress: "localhost:8080"},
			wantErr: "dataset path is required",
		},
		{
			name:    "malformed address",
			config:  Config{Transport: TransportStdio, HTTPAddress: "localhost", DatasetPath: "data/food.json"},
			wantErr: "invalid HTTP listen address",
		},
		{
			name:    "invalid port",
			config:  Config{Transport: TransportStdio, HTTPAddress: "localhost:70000", DatasetPath: "data/food.json"},
			wantErr: "invalid port",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}
