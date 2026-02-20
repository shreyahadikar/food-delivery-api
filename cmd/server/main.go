package main

import (
	"fmt"
	"log"
	"net/http"

	"food-delivery-api/internal/database"
	"food-delivery-api/internal/handlers"
	"food-delivery-api/internal/repository"
	"food-delivery-api/internal/service"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	db := database.NewPostgresConnection()
	repo := repository.NewOrderRepository(db)
	service := service.NewOrderService(repo)
	handler := handlers.NewOrderHandler(service)

	r.HandleFunc("/health", healthCheck).Methods("GET")
	r.HandleFunc("/orders", handler.CreateOrder).Methods("POST")
	r.HandleFunc("/orders/{id}/status", handler.UpdateOrderStatus).Methods("PUT")
	r.HandleFunc("/orders/{id}/history", handler.GetOrderHistory).Methods("GET")

	fmt.Println("Server running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func healthCheck(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Food Delivery API is running"))
}
