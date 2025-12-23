package routers

import (
	"ticket-system/controllers"
	"ticket-system/helper"
	"ticket-system/repositories"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

func RegisterComplaintRoutes(r *mux.Router) {

	complaintRepo := &repositories.ComplaintRepository{DB: helper.DB}
	complaintService := &service.ComplaintService{Repo: complaintRepo}
	complaintController := &controllers.ComplaintController{Service: complaintService}

	r.HandleFunc("/complaint", complaintController.Create).Methods("POST")
	r.HandleFunc("/complaints", complaintController.List).Methods("GET")
	r.HandleFunc("/complaint/{id}", complaintController.Get).Methods("GET")

	r.HandleFunc(
		"/complaint/{id}/assign",
		helper.AuthMiddleware("admin", complaintController.Assign),
	).Methods("PUT")

	r.HandleFunc(
		"/complaint/{id}/close",
		helper.AuthMiddleware("staff", complaintController.Close),
	).Methods("PUT")

	r.HandleFunc(
		"/staff/{id}/complaints",
		helper.AuthMiddleware("staff", complaintController.GetByStaff),
	).Methods("GET")

	r.HandleFunc(
		"/admin/complaint/{id}/close",
		helper.AuthMiddleware("admin", complaintController.AdminClose),
	).Methods("PUT")

}
