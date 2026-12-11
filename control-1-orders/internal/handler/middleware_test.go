package handler

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/order-service/internal/order"
	"github.com/stretchr/testify/require"
)

type panickingOrderService struct{ OrderService }

func (panickingOrderService) List(context.Context) ([]order.Order, error) {
	panic("private failure")
}

func TestRouterRecoversFromPanic(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	router := NewRouter(panickingOrderService{}, logger)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/orders", nil))

	require.Equal(t, http.StatusInternalServerError, response.Code)
	require.JSONEq(t, `{"error":"internal server error","code":"INTERNAL_ERROR"}`, response.Body.String())
	require.Contains(t, logs.String(), "private failure")
	require.Contains(t, logs.String(), `"status":500`)
	require.Contains(t, logs.String(), `"request_id":`)
}

func TestRouterErrors(t *testing.T) {
	router := NewRouter(nil, slog.New(slog.NewJSONHandler(&bytes.Buffer{}, nil)))
	t.Run("unknown route", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/missing", nil))
		require.Equal(t, http.StatusNotFound, response.Code)
		require.JSONEq(t, `{"error":"route not found","code":"ROUTE_NOT_FOUND"}`, response.Body.String())
	})
	t.Run("unsupported method", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodPut, "/api/v1/orders", nil))
		require.Equal(t, http.StatusMethodNotAllowed, response.Code)
		require.ElementsMatch(t, []string{http.MethodGet, http.MethodPost}, response.Header().Values("Allow"))
		require.JSONEq(t, `{"error":"method not allowed","code":"METHOD_NOT_ALLOWED"}`, response.Body.String())
	})
}
