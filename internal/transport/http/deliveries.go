package http

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"

	"bakery_bot/internal/models"
	"bakery_bot/internal/pkg/apperr"
	"bakery_bot/internal/pkg/httpx"
)

const (
	defaultLimit = 50
	maxLimit     = 200
)

type DeliveryService interface {
	List(ctx context.Context, f models.DeliveryFilter) ([]models.Delivery, error)
	Get(ctx context.Context, number string) (models.DeliveryCard, error)
	History(ctx context.Context, number string) ([]models.HistoryRecord, error)
}

type deliveryHandler struct {
	log        *slog.Logger
	deliveries DeliveryService
}

type listResponse[T any] struct {
	Items []T `json:"items"`
}

func (h *deliveryHandler) list(w http.ResponseWriter, r *http.Request) {
	limit := defaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxLimit {
			httpx.Error(h.log, w, apperr.New(apperr.Invalid, "limit must be between 1 and "+strconv.Itoa(maxLimit)))
			return
		}
		limit = n
	}

	items, err := h.deliveries.List(r.Context(), models.DeliveryFilter{
		Status: models.DeliveryStatus(r.URL.Query().Get("status")),
		Limit:  limit,
	})
	if err != nil {
		httpx.Error(h.log, w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, listResponse[models.Delivery]{Items: items})
}

func (h *deliveryHandler) get(w http.ResponseWriter, r *http.Request) {
	card, err := h.deliveries.Get(r.Context(), r.PathValue("number"))
	if err != nil {
		httpx.Error(h.log, w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, card)
}

func (h *deliveryHandler) history(w http.ResponseWriter, r *http.Request) {
	items, err := h.deliveries.History(r.Context(), r.PathValue("number"))
	if err != nil {
		httpx.Error(h.log, w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, listResponse[models.HistoryRecord]{Items: items})
}
