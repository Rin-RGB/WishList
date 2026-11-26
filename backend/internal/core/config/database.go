package core_config

import "time"

type DatabaseConfig struct {
	User     string        `envconfig:"POSTGRES_USER" default:"postgres"`
	Password string        `envconfig:"POSTGRES_PASSWORD" default:"password"`
	Name     string        `envconfig:"POSTGRES_DB" default:"postgres"`
	Host     string        `envconfig:"POSTGRES_HOST" default:"localhost"`
	Port     string        `envconfig:"POSTGRES_PORT" default:"5432"`
	Timeout  time.Duration `envconfig:"DATABASE_TIMEOUT" default:"5s"`
	SSLMode  string        `envconfig:"DATABASE_SSL_MODE" default:"disable"`
}
