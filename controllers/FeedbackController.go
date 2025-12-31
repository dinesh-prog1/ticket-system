package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ticket-system/models"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

type FeedbackController struct {
	Service          *service.FeedbackService
	ComplaintService *service.ComplaintService
}

func (f *FeedbackController) Submit(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var fb models.Feedback
	if err := json.NewDecoder(r.Body).Decode(&fb); err != nil {
		http.Error(w, "Invalid request body", 400)
		return
	}

	if err := f.Service.Submit(uint(id), &fb); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Feedback processed successfully",
	})
}
