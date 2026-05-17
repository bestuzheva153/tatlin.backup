package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Server struct {
	Addr              string
	ResolvPath        string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxBodyBytes      int64
	ManagerShards     int
}

func LoadServer() (Server, error) {
	cfg := Server{
		Addr:              getEnv("DNS_SERVER_ADDR", ":8080"),
		ResolvPath:        getEnv("DNS_SERVER_RESOLV_PATH", "/etc/resolv.conf"),
		ReadTimeout:       10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxBodyBytes:      1 << 20,
		ManagerShards:     32,
	}

	if err := setDurationEnv(&cfg.ReadTimeout, "DNS_SERVER_READ_TIMEOUT"); err != nil {
		return Server{}, err
	}
	if err := setDurationEnv(&cfg.ReadHeaderTimeout, "DNS_SERVER_READ_HEADER_TIMEOUT"); err != nil {
		return Server{}, err
	}
	if err := setDurationEnv(&cfg.WriteTimeout, "DNS_SERVER_WRITE_TIMEOUT"); err != nil {
		return Server{}, err
	}
	if err := setDurationEnv(&cfg.IdleTimeout, "DNS_SERVER_IDLE_TIMEOUT"); err != nil {
		return Server{}, err
	}
	if err := setInt64Env(&cfg.MaxBodyBytes, "DNS_SERVER_MAX_BODY_BYTES"); err != nil {
		return Server{}, err
	}
	if err := setIntEnv(&cfg.ManagerShards, "DNS_SERVER_MANAGER_SHARDS"); err != nil {
		return Server{}, err
	}

	return cfg, cfg.Validate()
}

func (c Server) Validate() error {
	switch {
	case c.Addr == "":
		return fmt.Errorf("DNS_SERVER_ADDR must not be empty")
	case c.ResolvPath == "":
		return fmt.Errorf("DNS_SERVER_RESOLV_PATH must not be empty")
	case c.ReadTimeout <= 0:
		return fmt.Errorf("DNS_SERVER_READ_TIMEOUT must be positive")
	case c.ReadHeaderTimeout <= 0:
		return fmt.Errorf("DNS_SERVER_READ_HEADER_TIMEOUT must be positive")
	case c.WriteTimeout <= 0:
		return fmt.Errorf("DNS_SERVER_WRITE_TIMEOUT must be positive")
	case c.IdleTimeout <= 0:
		return fmt.Errorf("DNS_SERVER_IDLE_TIMEOUT must be positive")
	case c.MaxBodyBytes <= 0:
		return fmt.Errorf("DNS_SERVER_MAX_BODY_BYTES must be positive")
	case c.ManagerShards <= 0:
		return fmt.Errorf("DNS_SERVER_MANAGER_SHARDS must be positive")
	default:
		return nil
	}
}

func getEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func setDurationEnv(target *time.Duration, name string) error {
	value := os.Getenv(name)
	if value == "" {
		return nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	*target = parsed
	return nil
}

func setInt64Env(target *int64, name string) error {
	value := os.Getenv(name)
	if value == "" {
		return nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	*target = parsed
	return nil
}

func setIntEnv(target *int, name string) error {
	value := os.Getenv(name)
	if value == "" {
		return nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fmt.Errorf("parse %s: %w", name, err)
	}
	*target = parsed
	return nil
}
