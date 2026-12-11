package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/intamyuto/http-service/internal/handler"
	"github.com/intamyuto/http-service/internal/middleware"
	"github.com/intamyuto/http-service/internal/userstore"
)

func newRouter() *chi.Mux {
	mux := chi.NewRouter()
	mux.Use(middleware.RequestId, middleware.AccessLog, middleware.Recover)

	mux.Handle("/", handler.RootHandler{})
	mux.HandleFunc("/echo", handler.Echo)
	mux.Get("/healthz", handler.Health)

	users := handler.UserHandler{Service: userstore.New()}
	mux.Get("/users", users.Get)
	mux.Post("/users", users.Create)
	mux.Get("/users/{user_id}", users.GetById)
	mux.Put("/users/{user_id}", users.Update)
	mux.Delete("/users/{user_id}", users.Delete)

	return mux
}
