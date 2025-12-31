package main

import (
	"log"
	"net/http"

	"ticket-system/helper"
	"ticket-system/repositories"
	"ticket-system/routers"
	"ticket-system/service"
)

func main() {

	dsn := "postgres://postgres:Dinesh@localhost:5432/compliant?sslmode=disable"
	helper.Connect(dsn)

	emailTemplateRepo := &repositories.EmailTemplateRepository{
		DB: helper.DB,
	}

	emailTemplateService := &service.EmailTemplateService{
		Repo: emailTemplateRepo,
	}

	emailService := &service.EmailService{
		TemplateService: emailTemplateService,
	}

	_ = emailService // remove later when used

	// 4. START ROUTER
	r := routers.SetupRouter(emailService)
	r.PathPrefix("/uploads/").Handler(
		http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
