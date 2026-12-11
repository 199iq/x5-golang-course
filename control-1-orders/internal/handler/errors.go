package handler

import (
	"errors"
	"net/http"

	"example.com/order-service/internal/order"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func (h *Handler) writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, order.ErrInvalidOrder):
		writeJSON(w, http.StatusBadRequest, errorResponse{"provide items with a name, positive quantity and price, and a valid total", "INVALID_ORDER"})
	case errors.Is(err, order.ErrInvalidStatus):
		writeJSON(w, http.StatusBadRequest, errorResponse{"unknown order status", "INVALID_STATUS"})
	case errors.Is(err, order.ErrOrderNotFound):
		writeJSON(w, http.StatusNotFound, errorResponse{"order not found", "ORDER_NOT_FOUND"})
	case errors.Is(err, order.ErrInvalidStatusTransition):
		writeJSON(w, http.StatusConflict, errorResponse{"status transition is not allowed", "INVALID_STATUS_TRANSITION"})
	default:
		h.logger.ErrorContext(r.Context(), "order operation failed", "error", err, "request_id", chimiddleware.GetReqID(r.Context()))
		writeInternalError(w)
	}
}
