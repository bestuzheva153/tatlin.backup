package main

import (
	"log/slog"
	"net/http"
	"os"

	"tatlin.backup/internal/api"
	"tatlin.backup/internal/config"
	"tatlin.backup/internal/dns"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if len(os.Args) > 1 {
		logger.Error("unexpected command line arguments", "args", os.Args[1:])
		os.Exit(1)
	}

	cfg, err := config.LoadServer()
	if err != nil {
		logger.Error("load config failed", "error", err)
		os.Exit(1)
	}

	manager := dns.NewManagerWithShards(cfg.ResolvPath, cfg.ManagerShards)
	apiServer := api.NewServer(manager, logger)
	apiServer.SetMaxBodyBytes(cfg.MaxBodyBytes)

	httpServer := &http.Server{
		Addr:              cfg.Addr,
		Handler:           apiServer.Routes(),
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	logger.Info("starting dns server", "addr", cfg.Addr, "resolv", cfg.ResolvPath)
	if err := httpServer.ListenAndServe(); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
