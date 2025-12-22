package repositories

import (
	"ticket-system/models"

	"gorm.io/gorm"
)

type FeedbackRepository struct {
	DB *gorm.DB
}

func (r *FeedbackRepository) GetByID(id uint) (*models.Complaint, error) {
	var complaint models.Complaint

	err := r.DB.
		Where("id = ?", id).
		First(&complaint).Error

	if err != nil {
		return nil, err
	}

	return &complaint, nil
}

func (r *FeedbackRepository) MarkSatisfied(id uint) error {
	return r.DB.Exec(`UPDATE complaints SET satisfaction=true WHERE id=?`, id).Error
}

func (r *FeedbackRepository) Reopen(id uint, reason string) error {

	return r.DB.Exec(`
		UPDATE complaints
		SET status = 'in_progress',
		    feedback_reason = ?,
		    reopened_at = NOW()
		WHERE id = ?
	`, reason, id).Error
}

func (r *FeedbackRepository) ReopenInProgress(id uint, reason string) error {
	return r.DB.Exec(`
		UPDATE complaints
		SET status = 'in_progress',
		    feedback_reason = ?,
		    reopened_at = NOW()
		WHERE id = ?
	`, reason, id).Error
}

// package repositories

// import (
// 	"gorm.io/gorm"
// )

// type FeedbackRepository struct {
// 	DB *gorm.DB
// }

// /*
// Check complaint status + assigned staff + user email
// */
// func (r *FeedbackRepository) GetComplaintForFeedback(
// 	complaintID uint,
// ) (status string, assignedTo *int, userEmail string, err error) {

// 	row := r.DB.Table("complaints").
// 		Select("status, assigned_to, email").
// 		Where("id = ?", complaintID).
// 		Row()

// 	err = row.Scan(&status, &assignedTo, &userEmail)
// 	return
// }

// /*
// Mark complaint as satisfied
// */
// func (r *FeedbackRepository) MarkSatisfied(complaintID uint) error {
// 	return r.DB.Table("complaints").
// 		Where("id = ?", complaintID).
// 		Update("satisfaction", true).
// 		Error
// }

// /*
// Reopen complaint with feedback reason
// */
// func (r *FeedbackRepository) ReopenComplaint(
// 	complaintID uint,
// 	reason string,
// ) error {

// 	return r.DB.Table("complaints").
// 		Where("id = ?", complaintID).
// 		Updates(map[string]any{
// 			"satisfaction":    false,
// 			"feedback_reason": reason,
// 			"status":          "open",
// 			"reopened_at":     gorm.Expr("NOW()"),
// 		}).Error
// }

// /*
// Get staff email for notification
// */
// func (r *FeedbackRepository) GetStaffEmail(staffID int) (string, error) {
// 	var email string
// 	err := r.DB.Table("support_staff").
// 		Select("email").
// 		Where("id = ?", staffID).
// 		Scan(&email).Error
// 	return email, err
// }
