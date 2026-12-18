package config

import (
	"fmt"
	"os"
	"strconv"
)

const (
	EnvLocal string = "local"
	EnvDev   string = "dev"
	EnvStage string = "stage"
	EnvProd  string = "prod"
)

type Config struct {
	Env string
	HTTPPort int64
	DB DB
}

type DB struct {
	DSN string
}

func MustLoad() Config {
	cfg, err := Load()
	if err != nil {
		panic(err)
	}
	return cfg
}

func Load() (Config, error) {
	env := os.Getenv("ENV")
	switch env {
	case EnvLocal, EnvDev, EnvStage, EnvProd:
	default:
		env = EnvLocal
	}

	cfg := Config{Env: env}

	cfg.DB.DSN = os.Getenv("DB_DSN")

	httpPortStr := os.Getenv("HTTP_PORT")
	if httpPortStr != "" {
		httpPort, err := strconv.ParseInt(httpPortStr, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("HTTP_PORT must be int")
		}
		cfg.HTTPPort = httpPort
	}

	return cfg, nil
}
