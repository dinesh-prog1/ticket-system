package service

import (
	"bytes"
	"html/template"
	"log"
	"net/smtp"
	"ticket-system/dto"
	"ticket-system/helper"
)

type EmailService struct {
	TemplateService *EmailTemplateService
}

func (s *EmailService) SendEmailWithTemplate(req dto.EmailRequest) error {

	// 1. Get template from DB
	tpl, err := s.TemplateService.GetTemplateByName(req.TemplateName)
	if err != nil {
		return err
	}

	// 2. Parse HTML
	t, err := template.New("email").Parse(tpl.Template)
	if err != nil {
		return err
	}

	// 3. Inject data
	var body bytes.Buffer
	err = t.Execute(&body, req.Data)
	if err != nil {
		return err
	}

	// 4. Send mail (example SMTP)
	msg := []byte(
		"From: " + helper.SenderEmail + "\r\n" +
			"To: " + req.To[0] + "\r\n" +
			"Subject: " + req.Subject + "\r\n" +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n" +
			body.String(),
	)

	log.Println(" Sending email to:", req.To)

	err = smtp.SendMail(
		helper.SmtpHost+":"+helper.SmtpPort,
		smtp.PlainAuth(
			"",
			helper.SenderEmail,
			helper.SenderPassword,
			helper.SmtpHost,
		),
		helper.SenderEmail,
		req.To,
		msg,
	)

	if err != nil {
		log.Println(" Email send failed:", err)
		return err
	}
	log.Println(" Email sent successfully")
	return nil
}
