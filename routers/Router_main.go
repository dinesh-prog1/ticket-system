package routers

import "github.com/gorilla/mux"

func SetupRouter() *mux.Router {
	r := mux.NewRouter()

	RegisterAuthRoutes(r)
	RegisterComplaintRoutes(r)
	RegisterFeedbackRoutes(r)
	RegisterDashboardRoutes(r)

	return r
}
