package repositories

import (
	"ticket-system/models"

	"gorm.io/gorm"
)

type ComplaintRepository struct {
	DB *gorm.DB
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

func (r *ComplaintRepository) Close(id uint) error {
	return r.DB.Model(&models.Complaint{}).
		Where("id = ?", id).
		Update("status", "closed").Error
}

func (r *ComplaintRepository) ByStaff(id uint) ([]models.Complaint, error) {
	var c []models.Complaint
	return c, r.DB.Where("assigned_to=?", id).Find(&c).Error
}

// package repositories

// import (
// 	"ticket-system/models"

// 	"gorm.io/gorm"
// )

// type ComplaintRepository struct {
// 	DB *gorm.DB
// }

// /* CREATE */
// func (r *ComplaintRepository) Create(c *models.Complaint) error {
// 	return r.DB.Create(c).Error
// }

// /* LIST */
// func (r *ComplaintRepository) FindAll() ([]models.Complaint, error) {
// 	var complaints []models.Complaint
// 	err := r.DB.Order("id desc").Find(&complaints).Error
// 	return complaints, err
// }

// /* GET BY ID */
// func (r *ComplaintRepository) FindByID(id uint) (*models.Complaint, error) {
// 	var c models.Complaint
// 	err := r.DB.First(&c, id).Error
// 	return &c, err
// }

// /* ASSIGN */
// func (r *ComplaintRepository) Assign(id uint, staffID uint) error {
// 	return r.DB.Model(&models.Complaint{}).
// 		Where("id = ? AND status != ?", id, "closed").
// 		Updates(map[string]any{
// 			"assigned_to": staffID,
// 			"status":      "in_progress",
// 		}).Error
// }

// /* CLOSE */
// func (r *ComplaintRepository) Close(id uint, staffID uint) (int64, error) {
// 	tx := r.DB.Model(&models.Complaint{}).
// 		Where("id = ? AND assigned_to = ? AND status != ?", id, staffID, "closed").
// 		Update("status", "closed")

// 	return tx.RowsAffected, tx.Error
// }

// func (r *ComplaintRepository) FindByStaffID(staffID uint) ([]models.Complaint, error) {
// 	var complaints []models.Complaint

// 	err := r.DB.
// 		Where("assigned_to = ?", staffID).
// 		Order("created_at DESC").
// 		Find(&complaints).Error

// 	return complaints, err
// }
