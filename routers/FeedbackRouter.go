package routers

import (
	"ticket-system/controllers"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

func RegisterFeedbackRoutes(
	r *mux.Router,
	feedbackService *service.FeedbackService,
) {

	controller := &controllers.FeedbackController{
		Service: feedbackService,
	}

	r.HandleFunc(
		"/complaint/{id}/feedback",
		controller.Submit,
	).Methods("POST")
}
