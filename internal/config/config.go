// Package config loads the service configuration from the file in CONFIG_PATH.
package config

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Postgres struct {
	Host     string `yaml:"host" env-required:"true"`
	Port     int    `yaml:"port" env-default:"5432"`
	User     string `yaml:"user" env-required:"true"`
	Password string `yaml:"password" env-required:"true"`
	Database string `yaml:"database" env-required:"true"`
	MaxConns int    `yaml:"max_conns" env-default:"4"`
}

func (p Postgres) DSN() string {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(p.User, p.Password),
		Host:     net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		Path:     p.Database,
		RawQuery: fmt.Sprintf("sslmode=disable&pool_max_conns=%d", p.MaxConns),
	}

	return dsn.String()
}

type Folders struct {
	Inbound    string `yaml:"inbound" env-required:"true"`
	Archive    string `yaml:"archive" env-required:"true"`
	Quarantine string `yaml:"quarantine" env-required:"true"`
	Outbound   string `yaml:"outbound" env-required:"true"`
}

type Config struct {
	Env          string        `yaml:"env" env-default:"local"`
	HTTPAddr     string        `yaml:"http_addr" env-default:":8080"`
	PollInterval time.Duration `yaml:"poll_interval" env-default:"10s"`
	Postgres     Postgres      `yaml:"postgres"`
	Folders      Folders       `yaml:"folders"`
}

func MustLoad() *Config {
	path := os.Getenv("CONFIG_PATH")
	if path == "" {
		log.Fatal("CONFIG_PATH is required")
	}

	var cfg Config
	if err := cleanenv.ReadConfig(path, &cfg); err != nil {
		log.Fatalf("failed to read config: %v", err)
	}

	return &cfg
}
