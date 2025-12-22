package controllers

import (
	"net/http"

	"ticket-system/helper"
)

type DashboardController struct{}

func (d *DashboardController) Admin(w http.ResponseWriter, r *http.Request) {
	var result struct {
		Total        int
		Open         int
		InProgress   int
		Closed       int
		HighPriority int
	}

	err := helper.DB.Raw(`
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status='open') AS open,
			COUNT(*) FILTER (WHERE status='in_progress') AS in_progress,
			COUNT(*) FILTER (WHERE status='closed') AS closed,
			COUNT(*) FILTER (WHERE priority='high') AS high_priority
		FROM complaints
	`).Scan(&result).Error

	if err != nil {
		helper.HttpError(w, 500, "Dashboard fetch failed")
		return
	}

	helper.JsonResponse(w, result)
}

func (d *DashboardController) Staff(w http.ResponseWriter, r *http.Request) {
	staffID := r.Context().Value("staff_id")
	if staffID == nil {
		helper.HttpError(w, 401, "Unauthorized")
		return
	}

	var result struct {
		Assigned int
		Open     int
		Closed   int
	}

	err := helper.DB.Raw(`
		SELECT
			COUNT(*) AS assigned,
			COUNT(*) FILTER (WHERE status='in_progress') AS open,
			COUNT(*) FILTER (WHERE status='closed') AS closed
		FROM complaints
		WHERE assigned_to = ?
	`, staffID).Scan(&result).Error

	if err != nil {
		helper.HttpError(w, 500, "Dashboard fetch failed")
		return
	}

	helper.JsonResponse(w, result)
}
