package service

import (
	"errors"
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

	// get complaint
	complaint, err := s.Repo.Get(id)
	if err != nil {
		return errors.New("complaint not found")
	}

	// check assignment
	if complaint.AssignedTo == nil || *complaint.AssignedTo != staff {
		return errors.New("you can close only your assigned complaints")
	}

	// already closed?
	if complaint.Status == "closed" {
		return errors.New("complaint already closed")
	}

	//  close complaint
	return s.Repo.Close(id)
}

func (s *ComplaintService) GetByStaff(id uint) ([]models.Complaint, error) {
	return s.Repo.ByStaff(id)
}

// package service

// import (
// 	"errors"
// 	"strings"

// 	"ticket-system/models"
// 	"ticket-system/repositories"
// )

// type ComplaintService struct {
// 	Repo *repositories.ComplaintRepository
// }

// func (s *ComplaintService) Create(c *models.Complaint) error {

// 	if len(c.Name) < 2 {
// 		return errors.New("name too short")
// 	}
// 	if !strings.Contains(c.Email, "@") {
// 		return errors.New("invalid email")
// 	}
// 	if len(c.Message) < 10 {
// 		return errors.New("message too short")
// 	}

// 	c.Status = "open"
// 	return s.Repo.Create(c)
// }

// func (s *ComplaintService) List() ([]models.Complaint, error) {
// 	return s.Repo.FindAll()
// }

// func (s *ComplaintService) Get(id uint) (*models.Complaint, error) {
// 	return s.Repo.FindByID(id)
// }

// func (s *ComplaintService) Assign(id uint, staffID uint) error {
// 	return s.Repo.Assign(id, staffID)
// }

// func (s *ComplaintService) Close(id uint, staffID uint) error {
// 	rows, err := s.Repo.Close(id, staffID)
// 	if err != nil || rows == 0 {
// 		return errors.New("not allowed to close this complaint")
// 	}
// 	return nil
// }

// func (s *ComplaintService) GetComplaintsByStaff(staffID uint) ([]models.Complaint, error) {
// 	// business rules can go here later (permissions, filters, etc.)
// 	return s.Repo.FindByStaffID(staffID)
// }
