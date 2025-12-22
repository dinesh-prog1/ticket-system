package models

import "time"

type Complaint struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Subject        string    `json:"subject"`
	Message        string    `json:"message"`
	AssignedTo     *uint     `json:"assigned_to"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	Priority       string    `json:"priority"`
	ScreenshotPath string    `json:"screenshot_path,omitempty"`
}

//*int --> uint
