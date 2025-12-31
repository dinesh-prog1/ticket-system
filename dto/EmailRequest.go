package dto

type EmailRequest struct {
	From         string
	To           []string
	Subject      string
	TemplateName string
	Data         interface{}
}
