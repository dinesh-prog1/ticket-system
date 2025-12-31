package repositories

import (
	"ticket-system/models"

	"gorm.io/gorm"
)

type EmailTemplateRepository struct {
	DB *gorm.DB
}

func (r *EmailTemplateRepository) GetByName(name string) (models.EmailTemplate, error) {
	var template models.EmailTemplate
	err := r.DB.Where("name = ?", name).First(&template).Error
	return template, err
}
