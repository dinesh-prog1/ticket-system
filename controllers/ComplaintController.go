package controllers

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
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

		// 1️⃣ original filename
		originalName := handler.Filename

		// 2️⃣ filesystem-safe name
		cleanName := strings.ReplaceAll(originalName, " ", "_")

		// 3️⃣ URL-safe name (🔥 required for Gmail)
		encodedName := url.PathEscape(cleanName)

		// 4️⃣ save file ONCE
		path := "uploads/" + cleanName
		dst, err := os.Create(path)
		if err != nil {
			helper.HttpError(w, 500, "Failed to save screenshot")
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			helper.HttpError(w, 500, "Failed to write screenshot")
			return
		}

		// 5️⃣ PUBLIC URL (ONLY THIS)
		baseURL := os.Getenv("PUBLIC_BASE_URL")
		comp.ScreenshotPath = baseURL + "/uploads/" + encodedName
	}

	// ---------------- SAVE ----------------

	if err := c.Service.Create(&comp); err != nil {
		helper.HttpError(w, 400, err.Error())
		return
	}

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

	val := r.Context().Value("staff_id")
	if val == nil {
		helper.HttpError(w, 401, "Unauthorized")
		return
	}
	staffID := val.(int)

	// 🔥 READ RESOLUTION
	var body struct {
		Resolution string `json:"resolution"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		helper.HttpError(w, 400, "Invalid request body")
		return
	}

	if strings.TrimSpace(body.Resolution) == "" {
		helper.HttpError(w, 400, "Resolution is required")
		return
	}

	// 🔥 PASS RESOLUTION
	if err := c.Service.Close(uint(id), uint(staffID), body.Resolution); err != nil {
		helper.HttpError(w, 403, err.Error())
		return
	}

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

type AdminCloseRequest struct {
	Resolution string `json:"resolution"`
}

func (c *ComplaintController) AdminClose(w http.ResponseWriter, r *http.Request) {
	id := helper.GetIDParam(r)

	var req AdminCloseRequest
	json.NewDecoder(r.Body).Decode(&req)

	if err := c.Service.AdminClose(id, req.Resolution); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
