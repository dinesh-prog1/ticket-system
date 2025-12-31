package service

import (
	"ticket-system/models"
	"ticket-system/repositories"
)

type EmailTemplateService struct {
	Repo *repositories.EmailTemplateRepository
}

func (s *EmailTemplateService) GetTemplateByName(name string) (models.EmailTemplate, error) {
	return s.Repo.GetByName(name)
}
