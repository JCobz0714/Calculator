package main

import (
	"log"
	"net/http"

	"calculator/internal/handler"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/calculate", handler.Calculator)

	const address = ":8080"
	log.Printf("Calculator API listening on %s", address)
	log.Fatal(http.ListenAndServe(address, mux))
}
