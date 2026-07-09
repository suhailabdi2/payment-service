package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/suhailabdi2/payment-service/internal/handler"
)

func main() {
	router := mux.NewRouter()
	router.HandleFunc("/health", handler.Health).Methods("GET")
	fmt.Println("Server starting on port 8080")
	if err := http.ListenAndServe(":8080", router); err != nil { // will replace hardcoded port with env variable
		log.Fatal("Error starting server")
	}
}
