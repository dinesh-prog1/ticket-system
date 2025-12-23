package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"

	"ticket-system/helper"
	"ticket-system/models"
	"ticket-system/service"

	"github.com/gorilla/mux"
)

type ComplaintController struct {
	Service *service.ComplaintService
}

func (c *ComplaintController) Create(w http.ResponseWriter, r *http.Request) {

	// parse multipart form (for form-data)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		helper.HttpError(w, 400, "Invalid form data")
		return
	}

	// build complaint object
	comp := models.Complaint{
		Name:     strings.TrimSpace(r.FormValue("name")),
		Email:    strings.TrimSpace(r.FormValue("email")),
		Subject:  strings.TrimSpace(r.FormValue("subject")),
		Message:  strings.TrimSpace(r.FormValue("message")),
		Priority: strings.TrimSpace(r.FormValue("priority")),
	}

	// ---------------- VALIDATIONS ----------------
	// name
	if comp.Name == "" {
		helper.HttpError(w, 400, "Name is required")
		return
	}
	if len(comp.Name) < 3 {
		helper.HttpError(w, 400, "Name must be at least 3 characters")
		return
	}

	// email
	if comp.Email == "" {
		helper.HttpError(w, 400, "Email is required")
		return
	}
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(comp.Email) {
		helper.HttpError(w, 400, "Invalid email format")
		return
	}

	// message
	if comp.Message == "" {
		helper.HttpError(w, 400, "Message is required")
		return
	}
	if len(comp.Message) < 10 {
		helper.HttpError(w, 400, "Message must be at least 10 characters")
		return
	}

	// priority
	if comp.Priority == "" {
		helper.HttpError(w, 400, "Priority is required")
		return
	}

	// ---------------- FILE (optional) ----------------

	file, handler, err := r.FormFile("screenshot")
	if err == nil {
		defer file.Close()

		// size limit: 5MB
		if handler.Size > 5<<20 {
			helper.HttpError(w, 400, "Screenshot must be under 5MB")
			return
		}

		// allow only images
		contentType := handler.Header.Get("Content-Type")
		if contentType != "image/png" && contentType != "image/jpeg" {
			helper.HttpError(w, 400, "Only PNG or JPEG images allowed")
			return
		}

		path := "uploads/" + handler.Filename
		dst, _ := os.Create(path)
		defer dst.Close()
		io.Copy(dst, file)

		comp.ScreenshotPath = path
	}

	// ---------------- SAVE ----------------

	if err := c.Service.Create(&comp); err != nil {
		helper.HttpError(w, 400, err.Error())
		return
	}

	go helper.SendEmail(
		comp.Email,
		"Complaint Created Successfully",
		"Hello "+comp.Name+",\n\n"+
			"Your complaint has been registered successfully.\n\n"+
			"Subject  : "+comp.Subject+"\n"+
			"Priority : "+comp.Priority+"\n\n"+
			"Our support team will get back to you shortly.\n\n"+
			"Regards,\nEmployeeGalaxy Support Team",
	)

	helper.JsonResponse(w, comp)
}

func (c *ComplaintController) List(w http.ResponseWriter, r *http.Request) {
	list, err := c.Service.List()
	if err != nil {
		helper.HttpError(w, 500, "Failed to fetch complaints")
		return
	}
	helper.JsonResponse(w, list)
}

func (c *ComplaintController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		helper.HttpError(w, 400, "Invalid ID")
		return
	}

	comp, err := c.Service.Get(uint(id))
	if err != nil {
		helper.HttpError(w, 404, "Complaint not found")
		return
	}

	helper.JsonResponse(w, comp)
}

func (c *ComplaintController) Assign(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		helper.HttpError(w, 400, "Invalid ID")
		return
	}

	var a models.Assign
	if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
		helper.HttpError(w, 400, "Invalid request body")
		return
	}

	if a.AssignedTo == 0 {
		helper.HttpError(w, 400, "assigned_to is required")
		return
	}

	if err := c.Service.Assign(uint(id), uint(a.AssignedTo)); err != nil {
		helper.HttpError(w, 500, "Failed to assign complaint")
		return
	}

	helper.JsonResponse(w, map[string]string{
		"message": "Complaint assigned successfully",
	})
}
func (c *ComplaintController) Close(w http.ResponseWriter, r *http.Request) {

	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		helper.HttpError(w, 400, "Invalid complaint ID")
		return
	}

	// get staff_id from context
	val := r.Context().Value("staff_id")
	if val == nil {
		helper.HttpError(w, 401, "Unauthorized")
		return
	}
	staffID := val.(int)

	// close complaint (ONLY ONCE)
	if err := c.Service.Close(uint(id), uint(staffID)); err != nil {
		helper.HttpError(w, 403, err.Error())
		return
	}

	// fetch user email
	var userEmail string
	if err := helper.DB.Raw(
		"SELECT email FROM complaints WHERE id = ?",
		id,
	).Scan(&userEmail).Error; err == nil {

		// send mail async
		go helper.SendEmail(
			userEmail,
			"Your Complaint Has Been Resolved",
			"Hello,\n\n"+
				"Your complaint has been successfully resolved and the ticket is now closed.\n\n"+
				"Complaint ID : "+strconv.Itoa(id)+"\n"+
				"Status       : Closed\n\n"+
				"If you are not satisfied, you may reopen the complaint by providing feedback.\n\n"+
				"Regards,\nEmployeeGalaxy Support Team",
		)
	}

	// send response ONCE
	helper.JsonResponse(w, map[string]string{
		"message": "Complaint closed successfully",
	})
}

func (c *ComplaintController) GetByStaff(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		helper.HttpError(w, 400, "Invalid staff ID")
		return
	}

	list, err := c.Service.GetByStaff(uint(id))
	if err != nil {
		helper.HttpError(w, 500, "Failed to fetch complaints")
		return
	}

	helper.JsonResponse(w, list)
}
func (c *ComplaintController) AdminClose(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(mux.Vars(r)["id"])
	if err != nil {
		helper.HttpError(w, 400, "Invalid complaint ID")
		return
	}

	if err := c.Service.AdminClose(uint(id)); err != nil {
		helper.HttpError(w, 400, err.Error())
		return
	}

	helper.JsonResponse(w, map[string]string{
		"message": "Complaint closed by admin",
	})
}
