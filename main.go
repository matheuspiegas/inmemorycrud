package main

import (
	"log"
	"log/slog"
	"net/http"

	"github.com/matheuspiegas/inmemorycrud/api"
	"github.com/matheuspiegas/inmemorycrud/store"
)

func main() {
	if err := run(); err != nil {
		slog.Error("failed to run", "error", err)
		return
	}
	slog.Info("all systems offline")
}

func run() error {
	db := store.NewApplication()
	server := http.Server{
		Addr:    ":9191",
		Handler: api.NewHandler(db),
	}

	slog.Info("starting server")
	log.Fatal(server.ListenAndServe())
	return nil
}
