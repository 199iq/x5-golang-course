package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"

	"github.com/intamyuto/http-service/internal/contextex"
)

func TestPanicRequest(t *testing.T) {
	router := newRouter()
	router.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("test panic")
	})
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	withLogger := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		router.ServeHTTP(w, r.WithContext(contextex.WithLogger(r.Context(), logger)))
	})
	request(t, withLogger, http.MethodGet, "/panic", "", http.StatusInternalServerError)

	decoder := json.NewDecoder(&logs)
	var failure, access map[string]any
	if err := decoder.Decode(&failure); err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(&access); err != nil {
		t.Fatal(err)
	}
	requestID, _ := failure["request_id"].(string)
	if failure["level"] != "ERROR" || requestID == "" || access["request_id"] != requestID {
		t.Fatalf("expected a shared request ID: panic=%v access=%v", failure, access)
	}
	if access["method"] != "GET" || access["path"] != "/panic" || access["status"] != float64(500) {
		t.Fatalf("unexpected access log: %v", access)
	}
	if duration, ok := access["duration_ms"].(float64); !ok || duration < 0 {
		t.Fatalf("expected duration in milliseconds: %v", access)
	}
}
