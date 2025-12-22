package controllers

import (
	"encoding/json"
	"net/http"
	"time"

	"ticket-system/helper"

	"github.com/golang-jwt/jwt/v5"
)

type AuthController struct{}

func (a *AuthController) Login(w http.ResponseWriter, r *http.Request) {

	//  Decode request body FIRST
	var body struct {
		Role  string `json:"role"`
		Email string `json:"email,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		helper.HttpError(w, 400, "Invalid JSON")
		return
	}

	//  Validate role
	if body.Role != "admin" && body.Role != "staff" {
		helper.HttpError(w, 400, "Invalid role")
		return
	}

	//  Base JWT claims
	claims := jwt.MapClaims{
		"role": body.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}

	// STAFF LOGIN → validate & fetch staff_id
	if body.Role == "staff" {

		if body.Email == "" {
			helper.HttpError(w, 400, "Email required")
			return
		}

		var staffID int
		err := helper.DB.Raw(
			"SELECT id FROM support_staff WHERE email = ?",
			body.Email,
		).Scan(&staffID).Error

		//  CRITICAL VALIDATION
		if err != nil || staffID == 0 {
			helper.HttpError(w, 401, "Invalid staff credentials")
			return
		}

		claims["staff_id"] = staffID
	}

	// Generate token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(helper.JwtSecret)
	if err != nil {
		helper.HttpError(w, 500, "Token generation failed")
		return
	}

	//  Send response
	helper.JsonResponse(w, map[string]string{
		"token": signed,
	})
}
