package routers

import (
	"ticket-system/controllers"
	"ticket-system/helper"
	"ticket-system/repositories"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

func RegisterFeedbackRoutes(r *mux.Router) {

	repo := &repositories.FeedbackRepository{DB: helper.DB}
	service := &service.FeedbackService{Repo: repo}
	controller := &controllers.FeedbackController{Service: service}

	r.HandleFunc("/complaint/{id}/feedback", controller.Submit).Methods("POST")
}

// package routers

// import (
// 	"ticket-system/controllers"
// 	"ticket-system/helper"
// 	"ticket-system/repositories"
// 	"ticket-system/service"

// 	"github.com/gorilla/mux"
// )

// func RegisterFeedbackRoutes(r *mux.Router) {

// 	feedbackRepo := &repositories.FeedbackRepository{DB: helper.DB}
// 	feedbackService := &service.FeedbackService{
// 		Repo:       feedbackRepo,
// 		AdminEmail: helper.AdminEmail,
// 	}
// 	feedbackController := &controllers.FeedbackController{Service: feedbackService}

// 	r.HandleFunc(
// 		"/complaint/{id}/feedback",
// 		feedbackController.Submit,
// 	).Methods("POST")
// }
