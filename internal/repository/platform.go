package repository

import (
	"context"

	"tbk/internal/model"

	"gorm.io/gorm"
)

type PlatformRepository struct {
	db *gorm.DB
}

func NewPlatformRepository(db *gorm.DB) *PlatformRepository {
	return &PlatformRepository{db: db}
}

func (r *PlatformRepository) List(ctx context.Context) ([]model.PlatformAccount, error) {
	var accounts []model.PlatformAccount
	err := r.db.WithContext(ctx).Order("platform asc").Find(&accounts).Error
	return accounts, err
}

func (r *PlatformRepository) Upsert(ctx context.Context, account *model.PlatformAccount) error {
	var existing model.PlatformAccount
	err := r.db.WithContext(ctx).Where("platform = ?", account.Platform).First(&existing).Error
	if err == nil {
		account.ID = existing.ID
		return r.db.WithContext(ctx).Save(account).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}
	return r.db.WithContext(ctx).Create(account).Error
}
