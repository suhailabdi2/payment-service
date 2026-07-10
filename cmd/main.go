package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/suhailabdi2/payment-service/internal/config"
	"github.com/suhailabdi2/payment-service/internal/handler"
)

func main() {
	config := config.Load()
	router := mux.NewRouter()
	router.HandleFunc("/health", handler.Health).Methods("GET")
	fmt.Println("Server starting on port 8080")
	if err := http.ListenAndServe(":"+config.Port, router); err != nil { // will replace hardcoded port with env variable
		log.Fatal("Error starting server")
	}
}
