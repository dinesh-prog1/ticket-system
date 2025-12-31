package routers

import (
	"ticket-system/helper"
	"ticket-system/repositories"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

func SetupRouter(emailService *service.EmailService) *mux.Router {

	r := mux.NewRouter()

	// repositories
	complaintRepo := &repositories.ComplaintRepository{
		DB: helper.DB,
	}
	feedbackRepo := &repositories.FeedbackRepository{
		DB: helper.DB,
	}

	// 🔥 shared ticket mailer
	ticketMailer := &service.TicketService{
		EmailService: emailService,
	}

	// services
	complaintService := &service.ComplaintService{
		Repo:         complaintRepo,
		TicketMailer: ticketMailer,
	}

	feedbackService := &service.FeedbackService{
		Repo:         feedbackRepo,
		TicketMailer: ticketMailer,
	}

	// routes
	RegisterAuthRoutes(r)
	RegisterComplaintRoutes(r, complaintService)
	RegisterFeedbackRoutes(r, feedbackService)
	RegisterDashboardRoutes(r)

	return r
}
