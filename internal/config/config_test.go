package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name         string
		envValue     string
		envIsSet     bool
		expectedPort int
		wantError    bool
	}{
		{
			name:         "uses default port when environment variable is missing",
			envIsSet:     false,
			expectedPort: defaultHTTPPort,
		},
		{
			name:         "uses default port when environment variable is empty",
			envValue:     "",
			envIsSet:     true,
			expectedPort: defaultHTTPPort,
		},
		{
			name:         "loads valid port",
			envValue:     "9000",
			envIsSet:     true,
			expectedPort: 9000,
		},
		{
			name:         "trims surrounding whitespace",
			envValue:     " 9001 ",
			envIsSet:     true,
			expectedPort: 9001,
		},
		{
			name:      "returns error for non-numeric value",
			envValue:  "abc",
			envIsSet:  true,
			wantError: true,
		},
		{
			name:      "returns error when port is zero",
			envValue:  "0",
			envIsSet:  true,
			wantError: true,
		},
		{
			name:      "returns error when port is too large",
			envValue:  "70000",
			envIsSet:  true,
			wantError: true,
		},
		{
			name:      "returns error when port is negative",
			envValue:  "-1",
			envIsSet:  true,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setEnvironmentVariable(t, httpPortEnv, tt.envValue, tt.envIsSet)

			cfg, err := Load()

			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.HTTPPort != tt.expectedPort {
				t.Fatalf(
					"expected HTTP port %d, got %d",
					tt.expectedPort,
					cfg.HTTPPort,
				)
			}
		})
	}
}

func setEnvironmentVariable(
	t *testing.T,
	key string,
	value string,
	isSet bool,
) {
	t.Helper()

	previousValue, previouslySet := os.LookupEnv(key)

	t.Cleanup(func() {
		if previouslySet {
			if err := os.Setenv(key, previousValue); err != nil {
				t.Fatalf("restore environment variable %s: %v", key, err)
			}

			return
		}

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset environment variable %s: %v", key, err)
		}
	})

	if !isSet {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset environment variable %s: %v", key, err)
		}

		return
	}

	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("set environment variable %s: %v", key, err)
	}
}
