package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/intamyuto/http-service/internal/domain"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func readUser(w http.ResponseWriter, r *http.Request) (domain.CreateUser, error) {
	var input domain.CreateUser
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&input); err != nil {
		return input, errors.New("invalid JSON body")
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return input, errors.New("expected a single JSON object")
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return input, errors.New("name is required")
	}
	if input.Age == nil || *input.Age < 0 {
		return input, errors.New("age must be a non-negative integer")
	}
	return input, nil
}
