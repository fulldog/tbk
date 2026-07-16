package repository

import (
	"context"

	"tbk/internal/model"

	"gorm.io/gorm"
)

type CommissionRepository struct {
	db *gorm.DB
}

func NewCommissionRepository(db *gorm.DB) *CommissionRepository {
	return &CommissionRepository{db: db}
}

func (r *CommissionRepository) ListByUser(ctx context.Context, userID uint64, limit, offset int) ([]model.CommissionDetail, error) {
	var details []model.CommissionDetail
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at desc").
		Limit(limit).
		Offset(offset).
		Find(&details).Error
	return details, err
}
