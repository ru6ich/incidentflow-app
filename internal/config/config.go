package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	httpPortEnv     = "HTTP_PORT"
	defaultHTTPPort = 8080
	minPort         = 1
	maxPort         = 65535
)

type Config struct {
	HTTPPort int
}

func Load() (Config, error) {
	rawPort, exists := os.LookupEnv(httpPortEnv)

	if !exists || strings.TrimSpace(rawPort) == "" {
		return Config{
			HTTPPort: defaultHTTPPort,
		}, nil
	}

	portString := strings.TrimSpace(rawPort)
	port, err := strconv.Atoi(portString)
	if err != nil {
		return Config{}, fmt.Errorf(
			"parse %s value %q: %w",
			httpPortEnv,
			rawPort,
			err,
		)
	}

	if port < minPort || port > maxPort {
		return Config{}, fmt.Errorf(
			"%s must be between %d and %d, got %d",
			httpPortEnv,
			minPort,
			maxPort,
			port,
		)
	}

	return Config{
		HTTPPort: port,
	}, nil
}
