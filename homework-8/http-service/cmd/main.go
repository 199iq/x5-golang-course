package main

import (
	"log"
	"net/http"
	"os"
)

const defaultAddr = ":8080"

func main() {
	addr, ok := os.LookupEnv("HTTP_ADDR")
	if !ok {
		addr = defaultAddr
	}

	server := http.Server{
		Addr:    addr,
		Handler: newRouter(),
	}

	log.Printf("server is listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
