package main

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
)

var db *pgx.Conn
var jwtSecret = []byte("my-secret-key") // keep simple for now
var (
	smtpHost = "smtp.gmail.com"
	smtpPort = "587"

	senderEmail    = "bevaradineshsaimanikanta@gmail.com"
	senderPassword = "ghzs lqqz fknz miui"
)
var adminEmail = "admin@company.com"

// -------------------- VALIDATION -----------------------

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

var allowedSubjects = map[string]bool{
	"Punch Issue":          true,
	"Login Issue":          true,
	"Loaction Trace Issue": true,
	"Other":                true,
}

var allowedPriorities = map[string]bool{
	"low":    true,
	"medium": true,
	"high":   true,
}

// -------------------- MODELS -----------------------

type Complaint struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Subject        string    `json:"subject"`
	Message        string    `json:"message"`
	AssignedTo     *int      `json:"assigned_to"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	Priority       string    `json:"priority"`
	ScreenshotPath string    `json:"screenshot_path,omitempty"`
}

type FeedbackPayload struct {
	Satisfied bool   `json:"satisfied"`
	Reason    string `json:"reason,omitempty"`
}

type AssignPayload struct {
	AssignedTo int `json:"assigned_to"`
}

// -------------------- MAIN -----------------------

func main() {
	dsn := "postgres://postgres:Dinesh@localhost:5432/compliant?sslmode=disable"

	var err error
	db, err = pgx.Connect(context.Background(), dsn)
	if err != nil {
		log.Fatalf("DB connection error: %v", err)
	}
	log.Println("DB connected ✔")

	r := mux.NewRouter()

	r.HandleFunc("/complaint", createComplaint).Methods("POST")
	r.HandleFunc("/complaints", listComplaints).Methods("GET")
	r.HandleFunc("/complaint/{id}", getComplaint).Methods("GET")
	r.HandleFunc(
		"/complaint/{id}/assign",
		authMiddleware("admin", assignComplaint),
	).Methods("PUT")
	r.HandleFunc(
		"/complaint/{id}/close",
		authMiddleware("staff", closeComplaint),
	).Methods("PUT")

	r.HandleFunc(
		"/staff/{id}/complaints",
		authMiddleware("staff", getComplaintsByStaff),
	).Methods("GET")

	r.HandleFunc("/login", login).Methods("POST")
	r.HandleFunc(
		"/dashboard/admin",
		authMiddleware("admin", adminDashboard),
	).Methods("GET")
	r.HandleFunc(
		"/dashboard/staff",
		authMiddleware("staff", staffDashboard),
	).Methods("GET")
	r.HandleFunc(
		"/complaint/{id}/resolve",
		authMiddleware("staff", resolveComplaint),
	).Methods("PUT")
	r.HandleFunc(
		"/complaint/{id}/feedback",
		submitFeedback,
	).Methods("POST")

	log.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}

}

// -------------------- HANDLERS -----------------------

// CREATE COMPLAINT
func createComplaint(w http.ResponseWriter, r *http.Request) {
	var err error
	c := Complaint{}
	contentType := r.Header.Get("Content-Type")

	// ---------- JSON REQUEST ----------
	if strings.Contains(contentType, "application/json") {

		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			httpError(w, 400, "Invalid JSON body")
			return
		}
		c.ScreenshotPath = ""
		// ---------- MULTIPART REQUEST ----------
	} else if strings.Contains(contentType, "multipart/form-data") {

		if err := r.ParseMultipartForm(5 << 20); err != nil {
			httpError(w, 400, "Invalid multipart form data")
			return
		}

		c.Name = r.FormValue("name")
		c.Email = r.FormValue("email")
		c.Subject = r.FormValue("subject")
		c.Message = r.FormValue("message")
		c.Priority = r.FormValue("priority")

	} else {
		httpError(w, 400, "Unsupported Content-Type")
		return
	}

	// ---------- VALIDATION ----------
	if len(c.Name) < 2 {
		httpError(w, 400, "Name must be at least 2 characters")
		return
	}
	if !emailRegex.MatchString(c.Email) {
		httpError(w, 400, "Invalid email address")
		return
	}
	if !allowedSubjects[c.Subject] {
		httpError(w, 400, "Invalid subject")
		return
	}
	if len(c.Message) < 10 {
		httpError(w, 400, "Message must be at least 10 characters")
		return
	}
	if !allowedPriorities[c.Priority] {
		httpError(w, 400, "Invalid priority")
		return
	}

	// ---------- FILE UPLOAD ----------
	// ---------- FILE UPLOAD ----------
	if strings.Contains(contentType, "multipart/form-data") {

		file, header, err := r.FormFile("screenshot")
		if err == nil { // screenshot is optional
			defer file.Close()

			allowedExt := map[string]bool{
				".jpg":  true,
				".jpeg": true,
				".png":  true,
				".pdf":  true,
			}

			ext := strings.ToLower(filepath.Ext(header.Filename))
			if !allowedExt[ext] {
				httpError(w, 400, "Invalid file type")
				return
			}

			_ = os.MkdirAll("uploads/screenshots", os.ModePerm)

			filename := strconv.FormatInt(time.Now().UnixNano(), 10) + ext
			path := "uploads/screenshots/" + filename

			dst, err := os.Create(path)
			if err != nil {
				httpError(w, 500, "Unable to save file")
				return
			}
			defer dst.Close()

			if _, err := io.Copy(dst, file); err != nil {
				httpError(w, 500, "File save failed")
				return
			}

			c.ScreenshotPath = path
		}
	}

	// ---------- INSERT ----------
	sql := `
	INSERT INTO complaints
	(name, email, subject, message, priority, status, created_at, screenshot_path)
	VALUES ($1,$2,$3,$4,$5,'open',NOW(),$6)
	RETURNING id, created_at, status
	`
	err = db.QueryRow(context.Background(), sql,
		c.Name, c.Email, c.Subject, c.Message, c.Priority, c.ScreenshotPath,
	).Scan(&c.ID, &c.CreatedAt, &c.Status)

	if err != nil {
		httpError(w, 500, "Database insert error")
		return
	}

	// email user
	go sendEmail(
		c.Email,
		"Complaint Received",
		"Your complaint has been received successfully.",
	)

	json.NewEncoder(w).Encode(c)
}

// LIST COMPLAINTS
func listComplaints(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(context.Background(),
		`SELECT id, name, email, subject, message, assigned_to, status, priority, created_at
		 FROM complaints
		 ORDER BY id DESC`)
	if err != nil {
		httpError(w, 500, "DB error")
		return
	}
	defer rows.Close()

	var list []Complaint

	for rows.Next() {
		var c Complaint
		if err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Email,
			&c.Subject,
			&c.Message,
			&c.AssignedTo,
			&c.Status,
			&c.Priority,
			&c.CreatedAt,
		); err != nil {
			httpError(w, 500, "Row scan error")
			return
		}
		list = append(list, c)
	}

	json.NewEncoder(w).Encode(list)
}

// GET SINGLE COMPLAINT
func getComplaint(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var c Complaint
	err := db.QueryRow(context.Background(),
		`SELECT id, name, email, subject, message, assigned_to, status, priority, created_at
		 FROM complaints WHERE id=$1`, id).
		Scan(
			&c.ID,
			&c.Name,
			&c.Email,
			&c.Subject,
			&c.Message,
			&c.AssignedTo,
			&c.Status,
			&c.Priority,
			&c.CreatedAt,
		)

	if err != nil {
		httpError(w, 404, "Complaint not found")
		return
	}

	json.NewEncoder(w).Encode(c)
}

// assign complaint
func assignComplaint(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var p AssignPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		httpError(w, 400, "Invalid JSON body")
		return
	}

	// Check complaint exists & not closed
	var status string
	err := db.QueryRow(context.Background(),
		`SELECT status FROM complaints WHERE id=$1`, id).
		Scan(&status)

	if err != nil {
		httpError(w, 404, "Complaint not found")
		return
	}

	if status == "closed" {
		httpError(w, 400, "Closed complaint cannot be assigned")
		return
	}

	// Check staff exists
	var staffExists bool
	err = db.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM support_staff WHERE id=$1)`,
		p.AssignedTo).Scan(&staffExists)

	if err != nil || !staffExists {
		httpError(w, 400, "Support staff not found")
		return
	}

	// Assign + move to in_progress
	_, err = db.Exec(context.Background(),
		`UPDATE complaints
		 SET assigned_to=$1, status='in_progress'
		 WHERE id=$2`,
		p.AssignedTo, id)

	if err != nil {
		httpError(w, 500, "Database update error")
		return
	}

	json.NewEncoder(w).Encode(map[string]any{
		"message": "Assigned successfully",
		"status":  "in_progress",
	})

	// get staff email
	var staffEmail string
	_ = db.QueryRow(context.Background(),
		`SELECT email FROM support_staff WHERE id=$1`,
		p.AssignedTo).Scan(&staffEmail)

	go sendEmail(
		staffEmail,
		"New Complaint Assigned",
		"You have been assigned a new complaint.\n\nComplaint ID: "+strconv.Itoa(id),
	)

}

func closeComplaint(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	val := r.Context().Value("staff_id")
	if val == nil {
		httpError(w, 401, "Staff authentication required")
		return
	}

	staffID, ok := val.(int)
	if !ok {
		httpError(w, 401, "Invalid staff identity")
		return
	}

	cmd, err := db.Exec(context.Background(),
		`UPDATE complaints
		 SET status='closed'
		 WHERE id=$1
		   AND assigned_to=$2
		   AND status!='closed'`,
		id, staffID)

	if err != nil || cmd.RowsAffected() == 0 {
		httpError(w, 403, "You can close only your assigned complaints")
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Complaint closed successfully",
	})

	// get user email
	var userEmail string
	_ = db.QueryRow(context.Background(),
		`SELECT email FROM complaints WHERE id=$1`,
		id).Scan(&userEmail)

	go sendEmail(
		userEmail,
		"Complaint Resolved",
		"Your complaint has been resolved.\n\nThank you for contacting support.",
	)

}

func getComplaintsByStaff(w http.ResponseWriter, r *http.Request) {
	staffID, _ := strconv.Atoi(mux.Vars(r)["id"])

	rows, err := db.Query(context.Background(),
		`SELECT id, name, email, subject, message, assigned_to, status, created_at
		 FROM complaints
		 WHERE assigned_to=$1
		 ORDER BY created_at DESC`, staffID)

	if err != nil {
		httpError(w, 500, "Database error")
		return
	}
	defer rows.Close()

	var list []Complaint

	for rows.Next() {
		var c Complaint
		err := rows.Scan(
			&c.ID, &c.Name, &c.Email, &c.Subject,
			&c.Message, &c.AssignedTo, &c.Status, &c.CreatedAt,
		)
		if err != nil {
			httpError(w, 500, "Scan error")
			return
		}
		list = append(list, c)
	}

	json.NewEncoder(w).Encode(list)
}

// login
func login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Role  string `json:"role"`
		Email string `json:"email,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, 400, "Invalid JSON")
		return
	}

	claims := jwt.MapClaims{
		"role": body.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}

	// STAFF LOGIN → get staff_id from DB
	if body.Role == "staff" {
		if body.Email == "" {
			httpError(w, 400, "Email required for staff login")
			return
		}

		var staffID int
		err := db.QueryRow(context.Background(),
			`SELECT id FROM support_staff WHERE email=$1`,
			body.Email).Scan(&staffID)

		if err != nil {
			httpError(w, 401, "Invalid staff credentials")
			return
		}

		claims["staff_id"] = staffID
	}

	// ADMIN LOGIN (no staff_id)
	if body.Role != "admin" && body.Role != "staff" {
		httpError(w, 400, "Role must be admin or staff")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(jwtSecret)
	if err != nil {
		httpError(w, 500, "Token generation failed")
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"token": signedToken,
	})
}

func authMiddleware(requiredRole string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			httpError(w, 401, "Missing token")
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			return jwtSecret, nil
		})
		if err != nil || !token.Valid {
			httpError(w, 401, "Invalid token")
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			httpError(w, 401, "Invalid token claims")
			return
		}

		roleVal, ok := claims["role"]
		if !ok {
			httpError(w, 401, "Role missing in token")
			return
		}

		role, ok := roleVal.(string)
		if !ok {
			httpError(w, 401, "Invalid role type")
			return
		}

		if role != requiredRole {
			httpError(w, 403, "Access denied")
			return
		}

		// ONLY staff routes need staff_id
		if requiredRole == "staff" {
			rawID, exists := claims["staff_id"]
			if !exists {
				httpError(w, 401, "staff_id missing in token")
				return
			}

			staffIDFloat, ok := rawID.(float64)
			if !ok {
				httpError(w, 401, "Invalid staff_id type")
				return
			}

			ctx := context.WithValue(r.Context(), "staff_id", int(staffIDFloat))
			r = r.WithContext(ctx)
		}

		next(w, r)
	}
}

func adminDashboard(w http.ResponseWriter, r *http.Request) {
	var stats struct {
		Total        int `json:"total"`
		Open         int `json:"open"`
		InProgress   int `json:"in_progress"`
		Closed       int `json:"closed"`
		HighPriority int `json:"high_priority"`
	}

	query := `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status='open') AS open,
			COUNT(*) FILTER (WHERE status='in_progress') AS in_progress,
			COUNT(*) FILTER (WHERE status='closed') AS closed,
			COUNT(*) FILTER (WHERE priority='high') AS high_priority
		FROM complaints
	`

	if err := db.QueryRow(context.Background(), query).
		Scan(&stats.Total, &stats.Open, &stats.InProgress, &stats.Closed, &stats.HighPriority); err != nil {
		httpError(w, 500, "Dashboard fetch failed")
		return
	}

	json.NewEncoder(w).Encode(stats)
}

func staffDashboard(w http.ResponseWriter, r *http.Request) {
	val := r.Context().Value("staff_id")
	if val == nil {
		httpError(w, 401, "Staff authentication required")
		return
	}
	staffID := val.(int)

	var stats struct {
		Assigned int `json:"assigned"`
		Open     int `json:"open"`
		Closed   int `json:"closed"`
	}

	query := `
		SELECT
			COUNT(*) AS assigned,
			COUNT(*) FILTER (WHERE status='in_progress') AS open,
			COUNT(*) FILTER (WHERE status='closed') AS closed
		FROM complaints
		WHERE assigned_to=$1
	`

	if err := db.QueryRow(context.Background(), query, staffID).
		Scan(&stats.Assigned, &stats.Open, &stats.Closed); err != nil {
		httpError(w, 500, "Dashboard fetch failed")
		return
	}

	json.NewEncoder(w).Encode(stats)
}

func sendEmail(to, subject, body string) {
	msg := "From: " + senderEmail + "\n" +
		"To: " + to + "\n" +
		"Subject: " + subject + "\n\n" +
		body

	auth := smtp.PlainAuth("", senderEmail, senderPassword, smtpHost)

	err := smtp.SendMail(
		smtpHost+":"+smtpPort,
		auth,
		senderEmail,
		[]string{to},
		[]byte(msg),
	)

	if err != nil {
		log.Println("Email error:", err) // log only
	}
}

func resolveComplaint(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	// get staff_id from JWT
	val := r.Context().Value("staff_id")
	if val == nil {
		httpError(w, 401, "Staff authentication required")
		return
	}
	staffID := val.(int)

	var body struct {
		Resolution string `json:"resolution"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, 400, "Invalid JSON body")
		return
	}

	if len(body.Resolution) < 10 {
		httpError(w, 400, "Resolution must be at least 10 characters")
		return
	}

	cmd, err := db.Exec(context.Background(),
		`UPDATE complaints
		 SET status='closed',
		     resolution=$1
		 WHERE id=$2
		   AND assigned_to=$3
		   AND status!='closed'`,
		body.Resolution, id, staffID)

	if err != nil || cmd.RowsAffected() == 0 {
		httpError(w, 403, "You can resolve only your assigned complaints")
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Complaint resolved successfully",
	})
}

func submitFeedback(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])

	var body FeedbackPayload
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httpError(w, 400, "Invalid JSON body")
		return
	}

	var (
		status     string
		assignedTo *int
		userEmail  string
		staffEmail string
	)

	err := db.QueryRow(context.Background(),
		`SELECT status, assigned_to, email
		 FROM complaints WHERE id=$1`, id).
		Scan(&status, &assignedTo, &userEmail)

	if err != nil {
		httpError(w, 404, "Complaint not found")
		return
	}

	//Feedback allowed only after close
	if status != "closed" {
		httpError(w, 400, "Feedback allowed only for closed complaints")
		return
	}

	//SATISFIED
	if body.Satisfied {
		_, err := db.Exec(context.Background(),
			`UPDATE complaints
			 SET satisfaction=true
			 WHERE id=$1`, id)

		if err != nil {
			httpError(w, 500, "Failed to save feedback")
			return
		}

		// notify admin
		go sendEmail(
			adminEmail,
			"Complaint Closed Successfully",
			"Complaint ID "+strconv.Itoa(id)+" was confirmed as resolved by the user.",
		)

		json.NewEncoder(w).Encode(map[string]string{
			"message": "Thank you for your feedback. Ticket closed.",
		})
		return
	}

	//NOT SATISFIED → REOPEN
	if len(body.Reason) < 10 {
		httpError(w, 400, "Reason must be at least 10 characters")
		return
	}

	_, err = db.Exec(context.Background(),
		`UPDATE complaints
		 SET satisfaction=false,
		     feedback_reason=$1,
		     status='open',
		     reopened_at=NOW()
		 WHERE id=$2`,
		body.Reason, id)

	if err != nil {
		httpError(w, 500, "Failed to reopen complaint")
		return
	}

	// get staff email
	if assignedTo != nil {
		_ = db.QueryRow(context.Background(),
			`SELECT email FROM support_staff WHERE id=$1`,
			*assignedTo).Scan(&staffEmail)

		go sendEmail(
			staffEmail,
			"Complaint Reopened by User",
			"Complaint ID "+strconv.Itoa(id)+" reopened.\n\nReason:\n"+body.Reason,
		)
	}

	// notify admin
	go sendEmail(
		adminEmail,
		"Complaint Reopened",
		"Complaint ID "+strconv.Itoa(id)+" reopened by user.\n\nReason:\n"+body.Reason,
	)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Complaint reopened successfully.",
	})
}

// -------------------- ERROR HELPER -----------------------

func httpError(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
