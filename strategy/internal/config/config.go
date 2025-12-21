package config

import "os"

type Config struct {
	Port string

	Postgres PostgresConfig
}

type PostgresConfig struct {
	Enabled bool
	DSN     string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port: "8080",
		Postgres: PostgresConfig{
			Enabled: false,
			DSN:     "",
		},
	}

	// PORT
	if port := os.Getenv("PORT"); port != "" {
		cfg.Port = port
	}

	// POSTGRES
	if dsn := os.Getenv("POSTGRES_DSN"); dsn != "" {
		cfg.Postgres.Enabled = true
		cfg.Postgres.DSN = dsn
	}

	return cfg, nil
}
