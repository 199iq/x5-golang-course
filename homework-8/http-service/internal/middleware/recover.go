package middleware

import (
	"net/http"

	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/intamyuto/http-service/internal/logger"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			if err := recover(); err != nil {
				logger.Error(r.Context(), "panic handling request", "panic", err)
				if response.Status() == 0 {
					http.Error(response, "internal server error", http.StatusInternalServerError)
				}
			}
		}()
		next.ServeHTTP(response, r)
	})
}
