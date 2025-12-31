package service

import (
	"time"

	"ticket-system/dto"
	"ticket-system/models"
)

type TicketService struct {
	EmailService *EmailService
}

/*
	===============================
	  COMPLAINT CREATED

================================
*/
func (s *TicketService) SendComplaintCreatedEmail(c *models.Complaint) error {

	req := dto.EmailRequest{
		To:           []string{c.Email},
		Subject:      "Complaint Created",
		TemplateName: "complaint_created",
		Data: map[string]interface{}{
			"Title":            "Complaint Created",
			"UserName":         c.Name,
			"ComplaintID":      c.ID,
			"Status":           "Open",
			"Date":             c.CreatedAt.Format("02 Jan 2006"),
			"MessageText":      "Your complaint has been successfully created.",
			"ComplaintMessage": c.Message,
			"Year":             time.Now().Year(),
		},
	}

	return s.EmailService.SendEmailWithTemplate(req)
}

/*
	===============================
	  COMPLAINT CLOSED (USER)

================================
*/
func (s *TicketService) SendComplaintClosedEmail(c *models.Complaint) error {
	req := dto.EmailRequest{
		To:           []string{c.Email},
		Subject:      "Complaint Closed",
		TemplateName: "complaint_closed",
		Data: map[string]interface{}{
			"Title":       "Complaint Closed",
			"UserName":    c.Name,
			"ComplaintID": c.ID,
			"Status":      "Closed",
			"Date":        time.Now().Format("02 Jan 2006"),
			"MessageText": "Your complaint has been reviewed and marked as closed.",
			"Resolution":  c.Resolution,
			"Year":        time.Now().Year(),
		},
	}

	return s.EmailService.SendEmailWithTemplate(req)
}

func (s *TicketService) SendComplaintReopenedEmail(
	c *models.Complaint,
	feedbackReason string,
) error {

	req := dto.EmailRequest{
		To:           []string{c.Email},
		Subject:      "Complaint Reopened",
		TemplateName: "complaint_reopened",
		Data: map[string]interface{}{
			"Title":          "Complaint Reopened",
			"UserName":       c.Name,
			"ComplaintID":    c.ID,
			"Status":         "In Progress",
			"Date":           time.Now().Format("02 Jan 2006"),
			"FeedbackReason": feedbackReason, // ✅ FIXED
			"Year":           time.Now().Year(),
		},
	}

	return s.EmailService.SendEmailWithTemplate(req)
}
