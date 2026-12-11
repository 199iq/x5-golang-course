package handler

import (
	"fmt"
	"io"
	"net/http"
)

type RootHandler struct{}

func (h RootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "server is up\n")
}

func Health(w http.ResponseWriter, r *http.Request) {
	_, _ = io.WriteString(w, "ok")
}
