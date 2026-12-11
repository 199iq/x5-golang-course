package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	_ "example.com/order-service/docs" // registers the generated Swagger specification
	"example.com/order-service/internal/order"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type OrderService interface {
	Create(ctx context.Context, input order.CreateOrderInput) (order.Order, error)
	GetByID(ctx context.Context, id int64) (order.Order, error)
	List(ctx context.Context) ([]order.Order, error)
	UpdateStatus(ctx context.Context, id int64, status order.Status) (order.Order, error)
	History(ctx context.Context, id int64) ([]order.StatusChange, error)
}

type Handler struct {
	service OrderService
	logger  *slog.Logger
}

func NewRouter(service OrderService, logger *slog.Logger) http.Handler {
	h := &Handler{service: service, logger: logger}
	router := chi.NewRouter()
	router.Use(chimiddleware.RequestID, requestLoggingMiddleware(logger), recoveryMiddleware(logger))

	router.Get("/health", h.health)
	router.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("doc.json")))
	const ordersPath = "/api/v1/orders"
	router.Post(ordersPath, h.create)
	router.Post(ordersPath+"/", h.create)
	router.Get(ordersPath, h.list)
	router.Get(ordersPath+"/", h.list)
	router.Get(ordersPath+"/{id}", h.get)
	router.Patch(ordersPath+"/{id}/status", h.updateStatus)
	router.Get(ordersPath+"/{id}/history", h.history)

	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusNotFound, errorResponse{"route not found", "ROUTE_NOT_FOUND"})
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		for _, method := range []string{
			http.MethodConnect, http.MethodDelete, http.MethodGet, http.MethodHead,
			http.MethodOptions, http.MethodPatch, http.MethodPost, http.MethodPut, http.MethodTrace,
		} {
			if router.Match(chi.NewRouteContext(), method, r.URL.EscapedPath()) {
				w.Header().Add("Allow", method)
			}
		}
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{"method not allowed", "METHOD_NOT_ALLOWED"})
	})

	return router
}

// @Summary Check service health
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 500 {object} errorResponse
// @Router /health [get]
func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
