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
