package config

import (
	"testing"
	"time"
)

func TestLoadServerFromEnv(t *testing.T) {
	t.Setenv("DNS_SERVER_ADDR", ":9090")
	t.Setenv("DNS_SERVER_RESOLV_PATH", "./resolv.conf")
	t.Setenv("DNS_SERVER_READ_TIMEOUT", "3s")
	t.Setenv("DNS_SERVER_MAX_BODY_BYTES", "2048")
	t.Setenv("DNS_SERVER_MANAGER_SHARDS", "64")

	cfg, err := LoadServer()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Addr != ":9090" {
		t.Fatalf("addr mismatch: got %q, want %q", cfg.Addr, ":9090")
	}
	if cfg.ResolvPath != "./resolv.conf" {
		t.Fatalf("resolv path mismatch: got %q", cfg.ResolvPath)
	}
	if cfg.ReadTimeout != 3*time.Second {
		t.Fatalf("read timeout mismatch: got %s", cfg.ReadTimeout)
	}
	if cfg.MaxBodyBytes != 2048 {
		t.Fatalf("max body bytes mismatch: got %d", cfg.MaxBodyBytes)
	}
	if cfg.ManagerShards != 64 {
		t.Fatalf("manager shards mismatch: got %d", cfg.ManagerShards)
	}
}

func TestLoadServerRejectsInvalidEnv(t *testing.T) {
	t.Setenv("DNS_SERVER_READ_TIMEOUT", "not-a-duration")

	if _, err := LoadServer(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestServerValidateRejectsInvalidTimeout(t *testing.T) {
	cfg, err := LoadServer()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	cfg.ReadTimeout = 0

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}
