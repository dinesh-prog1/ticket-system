package routers

import (
	"ticket-system/controllers"

	"github.com/gorilla/mux"
)

func RegisterAuthRoutes(r *mux.Router) {
	auth := &controllers.AuthController{}
	r.HandleFunc("/login", auth.Login).Methods("POST")
}
