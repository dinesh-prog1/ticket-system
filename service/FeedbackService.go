package service

import (
	"errors"

	"ticket-system/models"
	"ticket-system/repositories"
)

type FeedbackService struct {
	Repo         *repositories.FeedbackRepository
	TicketMailer *TicketService
}

func (s *FeedbackService) Submit(id uint, fb *models.Feedback) error {

	complaint, err := s.Repo.GetByID(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	if complaint.Status != "closed" {
		return errors.New("feedback allowed only for closed complaints")
	}

	// admin closed complaints cannot reopen
	if complaint.ClosedBy == "admin" {
		return errors.New("admin closed complaints cannot be reopened")
	}

	// satisfied → final close (NO EMAIL)
	if fb.Satisfied {
		return s.Repo.MarkSatisfied(id)
	}

	// not satisfied → reopen
	if len(fb.Reason) < 10 {
		return errors.New("reason must be at least 10 characters")
	}

	// reopen complaint
	if err := s.Repo.ReopenInProgress(id, fb.Reason); err != nil {
		return err
	}

	// 🔥 SEND REOPEN EMAIL WITH FEEDBACK
	go s.TicketMailer.SendComplaintReopenedEmail(
		complaint,
		fb.Reason,
	)

	return nil
}
