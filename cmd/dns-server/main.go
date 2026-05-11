package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"

	"tatlin.backup/internal/api"
	"tatlin.backup/internal/dns"
)

func main() {
	var (
		addr       = flag.String("addr", ":8080", "HTTP listen address")
		resolvPath = flag.String("resolv", "/etc/resolv.conf", "path to resolv.conf")
	)
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	manager := dns.NewManager(*resolvPath)
	server := api.NewServer(manager, logger)

	logger.Info("starting dns server", "addr", *addr, "resolv", *resolvPath)
	if err := http.ListenAndServe(*addr, server.Routes()); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
