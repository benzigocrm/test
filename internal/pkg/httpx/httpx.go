// Package httpx holds the request and response helpers shared by all handlers.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"bakery_bot/internal/pkg/apperr"
	"bakery_bot/internal/pkg/sl"
)

const maxBodyBytes = 1 << 20

type errorResponse struct {
	Error string `json:"error"`
}

func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// Error answers with the status of a business error. A technical error is logged
// and answered with a 500 that does not expose it.
func Error(log *slog.Logger, w http.ResponseWriter, err error) {
	e := apperr.As(err)
	if e == nil {
		log.Error("request failed", sl.Error(err))
		JSON(w, http.StatusInternalServerError, errorResponse{Error: "internal error"})
		return
	}

	status := http.StatusInternalServerError
	switch e.Kind {
	case apperr.Invalid:
		status = http.StatusBadRequest
	case apperr.NotFound:
		status = http.StatusNotFound
	case apperr.Conflict:
		status = http.StatusConflict
	}
	JSON(w, status, errorResponse{Error: e.Message})
}

// Decode reads a JSON body. Unknown fields are accepted: partners add them without notice.
func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(dst); err != nil {
		return apperr.New(apperr.Invalid, "invalid JSON body: "+err.Error())
	}

	return nil
}
