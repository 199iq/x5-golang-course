package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func readID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{"id must be a positive integer", "INVALID_ORDER_ID"})
		return 0, false
	}
	return id, true
}

func decodeBody[T any](w http.ResponseWriter, r *http.Request, input *T) bool {
	const maxBodyBytes = 1 << 20
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	var value *T
	if err := decoder.Decode(&value); err == nil && value != nil {
		if err := decoder.Decode(new(json.RawMessage)); err == io.EOF {
			*input = *value
			return true
		}
	}
	writeJSON(w, http.StatusBadRequest, errorResponse{"expected a single JSON object", "INVALID_JSON"})
	return false
}
