package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/intamyuto/http-service/internal/domain"
)

type UserService interface {
	Get() []domain.User
	GetById(string) (domain.User, bool)
	Create(string, int) domain.User
	Update(domain.User) bool
	Delete(string) bool
}

type UserHandler struct {
	Service UserService
}

func (h UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.Service.Get())
}

func (h UserHandler) GetById(w http.ResponseWriter, r *http.Request) {
	user, ok := h.Service.GetById(chi.URLParam(r, "user_id"))
	if !ok {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	input, err := readUser(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	user := h.Service.Create(input.Name, *input.Age)
	writeJSON(w, http.StatusOK, map[string]string{"id": user.ID})
}

func (h UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	input, err := readUser(w, r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	user := domain.User{
		ID:   chi.URLParam(r, "user_id"),
		Name: input.Name,
		Age:  *input.Age,
	}
	if !h.Service.Update(user) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.Service.Delete(chi.URLParam(r, "user_id")) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
