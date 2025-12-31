package models

type EmailTemplate struct {
	Name     string `gorm:"column:name;primaryKey"`
	Template string `gorm:"column:template"`
}

// 👇 THIS FIXES THE ERROR
func (EmailTemplate) TableName() string {
	return "email_template"
}