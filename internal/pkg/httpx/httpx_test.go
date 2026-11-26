package httpx

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bakery_bot/internal/pkg/apperr"
)

func TestError_StatusAndBody(t *testing.T) {
	tests := []struct {
		err    error
		status int
		body   string
	}{
		{apperr.New(apperr.Invalid, "bad"), http.StatusBadRequest, `{"error":"bad"}`},
		{apperr.New(apperr.NotFound, "none"), http.StatusNotFound, `{"error":"none"}`},
		{apperr.New(apperr.Conflict, "taken"), http.StatusConflict, `{"error":"taken"}`},
		{errors.New("secret"), http.StatusInternalServerError, `{"error":"internal error"}`},
	}

	for _, tt := range tests {
		w := httptest.NewRecorder()
		Error(slog.New(slog.NewTextHandler(io.Discard, nil)), w, tt.err)
		if w.Code != tt.status || strings.TrimSpace(w.Body.String()) != tt.body {
			t.Errorf("%v: got %d %s", tt.err, w.Code, w.Body.String())
		}
	}
}
