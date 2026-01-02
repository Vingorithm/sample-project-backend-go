package main

import (
	"go-sample/routes"
	"log"
	"net/http"
)

// Entry poin dari aplikasi go
func main() {
	router := routes.RegisterRoutes()

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", router)
}
