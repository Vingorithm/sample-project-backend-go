package routes

import (
	"go-sample/controllers"
	"net/http"
)

func RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/users", controllers.GetUsers)

	return mux
}
