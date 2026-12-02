package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"device-registry/internal/handler"
	"device-registry/internal/repository"
)

func main() {
	store := repository.NewMemoryStore()
	devices := handler.NewDevices(store)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	r.Route("/api/v1", func(api chi.Router) {
		api.Mount("/devices", devices.Routes())
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Device Registry API: http://localhost:8080/api/v1/devices")
	log.Fatal(srv.ListenAndServe())
}
