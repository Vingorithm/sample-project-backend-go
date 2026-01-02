package controllers

import (
	"encoding/json"
	"net/http"

	"go-sample/services"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users := services.GetAllUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
