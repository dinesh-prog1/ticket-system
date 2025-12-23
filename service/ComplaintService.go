package service

import (
	"errors"
	"strconv"
	"ticket-system/helper"
	"ticket-system/models"
	"ticket-system/repositories"
)

type ComplaintService struct {
	Repo *repositories.ComplaintRepository
}

func (s *ComplaintService) Create(c *models.Complaint) error {
	c.Status = "open"
	return s.Repo.Create(c)
}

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

	//  admin cannot assign once work started
	if complaint.Status != "open" {
		return errors.New("complaint already in progress or closed")
	}

	// assign + move to in_progress
	return s.Repo.Assign(id, staff)
}
func (s *ComplaintService) Close(id, staff uint) error {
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

	return s.Repo.Close(id, staff)
}

func (s *ComplaintService) GetByStaff(id uint) ([]models.Complaint, error) {
	return s.Repo.ByStaff(id)
}

func (s *ComplaintService) AdminClose(id uint) error {

	comp, err := s.Repo.Get(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	if comp.Status == "closed" {
		return errors.New("complaint already closed")
	}

	// close + mark closed_by admin
	if err := s.Repo.AdminClose(id); err != nil {
		return err
	}

	//  SEND MAIL
	go helper.SendEmail(
		comp.Email,
		"Complaint Closed by Admin",
		"Hello,\n\n"+
			"Your complaint has been closed by the admin.\n\n"+
			"Complaint ID : "+strconv.Itoa(int(id))+"\n"+
			"Status       : Closed\n\n"+
			"If you have further concerns, please raise a new complaint.\n\n"+
			"Regards,\nEmployeeGalaxy Support Team",
	)

	return nil
}
