package main

import (
	"log"
	"net/http"

	"points-api/handler"
	"points-api/store"
)

func main() {
	s := store.New()
	h := handler.New(s)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /users/{userId}/points/add", h.AddPoints)
	mux.HandleFunc("POST /users/{userId}/points/use", h.UsePoints)
	mux.HandleFunc("POST /users/{userId}/points/cancel", h.CancelPoints)
	mux.HandleFunc("GET /users/{userId}/points/balance", h.GetBalance)
	mux.HandleFunc("GET /users/{userId}/points/history", h.GetHistory)

	log.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
