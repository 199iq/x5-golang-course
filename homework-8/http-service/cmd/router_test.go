package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/intamyuto/http-service/internal/domain"
)

func request(t *testing.T, router http.Handler, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(method, path, strings.NewReader(body)))
	if response.Code != status {
		t.Fatalf("%s %s: got status %d, want %d; body: %s", method, path, response.Code, status, response.Body)
	}
	return response
}

func TestHealth(t *testing.T) {
	response := request(t, newRouter(), http.MethodGet, "/healthz", "", http.StatusOK)
	if response.Body.String() != "ok" {
		t.Fatalf("unexpected health response: %q", response.Body.String())
	}
}

func TestInvalidUser(t *testing.T) {
	tests := map[string]string{
		"empty name":    `{"name":" ","age":30}`,
		"missing age":   `{"name":"Alice"}`,
		"negative age":  `{"name":"Alice","age":-1}`,
		"invalid JSON":  `{"name":`,
		"trailing JSON": `{"name":"Alice","age":30}{}`,
	}
	router := newRouter()
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			response := request(t, router, http.MethodPost, "/users", body, http.StatusBadRequest)
			var problem struct{ Error string }
			if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil || problem.Error == "" {
				t.Fatalf("expected JSON error description, got %s", response.Body)
			}
		})
	}
}

func TestMissingUser(t *testing.T) {
	router := newRouter()
	const path = "/users/missing"
	request(t, router, http.MethodPut, path, `{"name":"Alice","age":30}`, http.StatusNotFound)
	request(t, router, http.MethodDelete, path, "", http.StatusNotFound)
}

func TestUserLifecycle(t *testing.T) {
	router := newRouter()
	if response := request(t, router, http.MethodGet, "/users", "", http.StatusOK); strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("expected empty list, got %s", response.Body)
	}
	response := request(t, router, http.MethodPost, "/users", `{"name":"Alice","age":30}`, http.StatusOK)
	var created struct{ ID string }
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	id, err := uuid.Parse(created.ID)
	// RFC 9562 stores the version in the high four bits of the seventh byte.
	if err != nil || id[6]>>4 != 7 {
		t.Fatalf("expected UUIDv7, got %q", created.ID)
	}

	response = request(t, router, http.MethodGet, "/users", "", http.StatusOK)
	var users []domain.User
	want := domain.User{ID: created.ID, Name: "Alice", Age: 30}
	if err := json.Unmarshal(response.Body.Bytes(), &users); err != nil || len(users) != 1 || users[0] != want {
		t.Fatalf("unexpected user list: %s (%v)", response.Body, err)
	}

	path := "/users/" + created.ID
	request(t, router, http.MethodPut, path, `{"name":"Bob","age":0}`, http.StatusNoContent)
	response = request(t, router, http.MethodGet, path, "", http.StatusOK)
	var updated domain.User
	want.Name, want.Age = "Bob", 0
	if err := json.Unmarshal(response.Body.Bytes(), &updated); err != nil || updated != want {
		t.Fatalf("unexpected updated user: %s (%v)", response.Body, err)
	}
	request(t, router, http.MethodDelete, path, "", http.StatusNoContent)
	request(t, router, http.MethodGet, path, "", http.StatusNotFound)
}
