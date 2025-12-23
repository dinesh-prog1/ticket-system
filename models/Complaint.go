package models

import "time"

type Complaint struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Subject  string `json:"subject"`
	Message  string `json:"message"`
	Priority string `json:"priority"`

	Status         string  `json:"status"`      // open | in_progress | closed
	AssignedTo     *uint   `json:"assigned_to"` // staff id
	Resolution     *string `json:"resolution,omitempty"`
	FeedbackReason *string `json:"feedback_reason,omitempty"`

	ClosedBy string `json:"closed_by"` // staff | admin

	ScreenshotPath string `json:"screenshot_path,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
