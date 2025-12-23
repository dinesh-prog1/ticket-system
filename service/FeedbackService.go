package service

import (
	"errors"

	"ticket-system/helper"
	"ticket-system/models"
	"ticket-system/repositories"
)

type FeedbackService struct {
	Repo *repositories.FeedbackRepository
}

func (s *FeedbackService) Submit(id uint, fb *models.Feedback) error {

	complaint, err := s.Repo.GetByID(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	if complaint.Status != "closed" {
		return errors.New("feedback allowed only for closed complaints")
	}

	if fb.Satisfied && fb.Reason != "" {
		return errors.New("reason must be empty when satisfied is true")
	}

	// 🔒 admin-closed complaints cannot reopen
	if complaint.ClosedBy == "admin" {
		return errors.New("admin closed complaints cannot be reopened")
	}

	if fb.Satisfied {
		return s.Repo.MarkSatisfied(id)
	}

	if len(fb.Reason) < 10 {
		return errors.New("reason must be at least 10 characters")
	}

	if err := s.Repo.ReopenInProgress(id, fb.Reason); err != nil {
		return err
	}

	go helper.SendEmail(
		complaint.Email,
		"Your Complaint Has Been Reopened",
		"Hello,\n\nYour complaint has been reopened and is in progress again.\n\nRegards,\nSupport Team",
	)

	return nil
}
