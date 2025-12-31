package routers

import (
	"ticket-system/controllers"
	"ticket-system/helper"

	"github.com/gorilla/mux"
)

func RegisterDashboardRoutes(r *mux.Router) {
	ctrl := &controllers.DashboardController{}

	r.HandleFunc(
		"/dashboard/admin",
		helper.AuthMiddleware("admin", ctrl.Admin),
	).Methods("GET")

	r.HandleFunc(
		"/dashboard/staff",
		helper.AuthMiddleware("staff", ctrl.Staff),
	).Methods("GET")
}
