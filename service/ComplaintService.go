package service

import (
	"errors"
	"ticket-system/models"
	"ticket-system/repositories"
)

type ComplaintService struct {
	Repo         *repositories.ComplaintRepository
	TicketMailer *TicketService
}

func (s *ComplaintService) ReopenComplaint(u uint) {
	panic("unimplemented")
}

// A️⃣ COMPLAINT CREATED → USER MAIL
func (s *ComplaintService) Create(c *models.Complaint) error {

	c.Status = "open"

	// 1. Save complaint
	if err := s.Repo.Create(c); err != nil {
		return err
	}

	// 2. Send "Complaint Created" mail
	go s.TicketMailer.SendComplaintCreatedEmail(c)

	return nil
}

// B️⃣ COMPLAINT CLOSED BY STAFF → USER MAIL
func (s *ComplaintService) Close(
	id uint,
	staff uint,
	resolution string,
) error {

	comp, err := s.Repo.Get(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	if comp.AssignedTo == nil || *comp.AssignedTo != staff {
		return errors.New("you can close only your assigned complaints")
	}

	if comp.Status == "closed" {
		return errors.New("complaint already closed")
	}

	// 🔥 save resolution + close
	if err := s.Repo.Close(id, staff, resolution); err != nil {
		return err
	}

	// fetch updated complaint
	updated, _ := s.Repo.Get(id)

	// 🔥 send email with resolution
	go s.TicketMailer.SendComplaintClosedEmail(updated)

	return nil
}

// OTHER METHODS (NO EMAILS HERE)
func (s *ComplaintService) List() ([]models.Complaint, error) {
	return s.Repo.List()
}

func (s *ComplaintService) Get(id uint) (*models.Complaint, error) {
	return s.Repo.Get(id)
}

func (s *ComplaintService) Assign(id, staff uint) error {

	complaint, err := s.Repo.Get(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	if complaint.Status != "open" {
		return errors.New("complaint already in progress or closed")
	}

	return s.Repo.Assign(id, staff)
}

func (s *ComplaintService) AdminClose(id uint, resolution string) error {

	if resolution == "" {
		return errors.New("resolution is required")
	}

	// close complaint with resolution
	if err := s.Repo.AdminClose(id, resolution); err != nil {
		return err
	}

	// fetch updated complaint
	comp, err := s.Repo.Get(id)
	if err != nil {
		return err
	}

	// send email
	go s.TicketMailer.SendComplaintClosedEmail(comp)

	return nil
}

func (s *ComplaintService) GetByStaff(id uint) ([]models.Complaint, error) {
	return s.Repo.ByStaff(id)
}
