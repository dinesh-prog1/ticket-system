package repositories

import (
	"ticket-system/models"

	"gorm.io/gorm"
)

type ComplaintRepository struct {
	DB *gorm.DB
}

// Create complaint
func (r *ComplaintRepository) Create(c *models.Complaint) error {
	return r.DB.Create(c).Error
}

// Get complaint by ID
func (r *ComplaintRepository) Get(id uint) (*models.Complaint, error) {
	var c models.Complaint
	if err := r.DB.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// List all complaints
func (r *ComplaintRepository) List() ([]models.Complaint, error) {
	var complaints []models.Complaint
	err := r.DB.Find(&complaints).Error
	return complaints, err
}

// Assign complaint to staff
func (r *ComplaintRepository) Assign(id, staff uint) error {
	return r.DB.Model(&models.Complaint{}).
		Where("id = ?", id).
		Update("assigned_to", staff).Error
}

// Close complaint by staff
func (r *ComplaintRepository) Close(
	id uint,
	staffID uint,
	resolution string,
) error {

	return r.DB.Exec(`
		UPDATE complaints
		SET status = 'closed',
		    resolution = ?,
		    closed_by = 'staff',
		    updated_at = NOW()
		WHERE id = ?
		  AND assigned_to = ?
		  AND status != 'closed'
	`, resolution, id, staffID).Error
}

// Close complaint by admin with resolution
func (r *ComplaintRepository) AdminClose(
	id uint,
	resolution string,
) error {

	return r.DB.Exec(`
		UPDATE complaints
		SET status = 'closed',
		    resolution = ?,
		    closed_by = 'admin',
		    updated_at = NOW()
		WHERE id = ?
		  AND status != 'closed'
	`, resolution, id).Error
}

// Reopen complaint
func (r *ComplaintRepository) Reopen(id uint) error {
	return r.DB.Model(&models.Complaint{}).
		Where("id = ?", id).
		Update("status", "reopened").Error
}

// Complaints by staff
func (r *ComplaintRepository) ByStaff(staff uint) ([]models.Complaint, error) {
	var complaints []models.Complaint
	err := r.DB.Where("assigned_to = ?", staff).Find(&complaints).Error
	return complaints, err
}
