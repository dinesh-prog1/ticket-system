package service

import (
	"errors"
	"strconv"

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

	// feedback allowed only after close
	if complaint.Status != "closed" {
		return errors.New("feedback allowed only for closed complaints")
	}

	// ❌ INVALID: satisfied = true AND reason provided
	if fb.Satisfied && fb.Reason != "" {
		return errors.New("reason must be empty when satisfied is true")
	}

	// ❌ INVALID: not satisfied but no reason
	if !fb.Satisfied && len(fb.Reason) < 10 {
		return errors.New("reason must be at least 10 characters")
	}

	// ✅ SATISFIED → final close
	if fb.Satisfied {
		return s.Repo.MarkSatisfied(id)
	}

	// ❌ NOT SATISFIED → reopen to same staff
	if err := s.Repo.ReopenInProgress(id, fb.Reason); err != nil {
		return err
	}

	// 📧 MAIL TO USER (NOW IT WILL EXECUTE)
	go helper.SendEmail(
		complaint.Email,
		"Your Complaint Has Been Reopened",
		"Hello,\n\n"+
			"We have received your feedback and reopened your complaint for further review.\n\n"+
			"Complaint ID : "+strconv.Itoa(int(id))+"\n"+
			"Status       : In Progress\n\n"+
			"Our support team will work on it again.\n\n"+
			"Regards,\nEmployeeGalaxy Support Team",
	)

	return nil
}
