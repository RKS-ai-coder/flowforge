package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port        string
	Environment string
}

func Load() (Config, error) {
	port := os.Getenv("PORT")
	environment := os.Getenv("APP_ENV")

	if port == "" {
		port = "8080"
	}

	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, fmt.Errorf("invalid PORT: %q", port)
	}

	if environment == "" {
		environment = "development"
	}

	return Config{
		Port:        ":" + strconv.Itoa(portNumber),
		Environment: environment,
	}, nil
}
