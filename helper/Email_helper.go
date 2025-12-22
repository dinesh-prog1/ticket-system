package helper

import (
	"log"
	"net/smtp"
)

var (
	SmtpHost = "smtp.gmail.com"
	SmtpPort = "587"

	SenderEmail    = "bevaradineshsaimanikanta@gmail.com"
	SenderPassword = "ncgg gmeq burs dizo"

	AdminEmail = "admin@company.com"
)

func SendEmail(to string, subject string, body string) {
	msg := "From: " + SenderEmail + "\n" +
		"To: " + to + "\n" +
		"Subject: " + subject + "\n\n" +
		body

	auth := smtp.PlainAuth(
		"",
		SenderEmail,
		SenderPassword,
		SmtpHost,
	)

	err := smtp.SendMail(
		SmtpHost+":"+SmtpPort,
		auth,
		SenderEmail,
		[]string{to},
		[]byte(msg),
	)

	if err != nil {
		log.Println("email send failed:", err)
	} else {
		log.Println("EMAIL SENT SUCCESSFULLY")
	}
}
