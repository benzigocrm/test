// Package http is the HTTP API. Handlers only translate between HTTP and the services.
package http

import (
	"log/slog"
	"net/http"

	"bakery_bot/internal/pkg/httpx"
)

func NewRouter(log *slog.Logger, deliveries DeliveryService) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	d := &deliveryHandler{log: log, deliveries: deliveries}
	mux.HandleFunc("GET /api/v1/deliveries", d.list)
	mux.HandleFunc("GET /api/v1/deliveries/{number}", d.get)
	mux.HandleFunc("GET /api/v1/deliveries/{number}/history", d.history)

	return mux
}
