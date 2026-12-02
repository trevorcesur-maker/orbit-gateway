package main

import (
	"log"
	"net/http"
	"os"

	"github.com/orbitgateway/orbit/internal/server"
)

func main() {
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("API gateway for the Orbit platform listening on %s", addr)
	if err := http.ListenAndServe(addr, server.New()); err != nil {
		log.Fatal(err)
	}
}
