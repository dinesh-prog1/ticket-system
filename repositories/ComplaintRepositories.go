package repositories

import (
	"ticket-system/models"

	"gorm.io/gorm"
)

type ComplaintRepository struct {
	DB *gorm.DB
}

func (r *ComplaintRepository) GetByID(id uint) (any, any) {
	panic("unimplemented")
}

func (r *ComplaintRepository) Create(c *models.Complaint) error {
	return r.DB.Create(c).Error
}

func (r *ComplaintRepository) List() ([]models.Complaint, error) {
	var c []models.Complaint
	return c, r.DB.Find(&c).Error
}

func (r *ComplaintRepository) Get(id uint) (*models.Complaint, error) {
	var c models.Complaint
	return &c, r.DB.First(&c, id).Error
}

func (r *ComplaintRepository) Assign(id, staff uint) error {
	return r.DB.Model(&models.Complaint{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"assigned_to": staff,
			"status":      "in_progress",
		}).Error
}
func (r *ComplaintRepository) Close(id uint, staffID uint) error {
	return r.DB.Exec(`
		UPDATE complaints
		SET status='closed',
		    closed_by='staff',
		    updated_at=NOW()
		WHERE id=? AND assigned_to=? AND status!='closed'
	`, id, staffID).Error
}

func (r *ComplaintRepository) ByStaff(id uint) ([]models.Complaint, error) {
	var c []models.Complaint
	return c, r.DB.Where("assigned_to=?", id).Find(&c).Error
}

func (r *ComplaintRepository) AdminClose(id uint) error {
	return r.DB.Exec(`
		UPDATE complaints
		SET status='closed', closed_by='admin'
		WHERE id=?`, id).Error
}
