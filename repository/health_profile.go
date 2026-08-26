package repository

import (
	"IndulgenceMealPlan/model"
	"errors"

	"gorm.io/gorm"
)

type IHealthProfileRepository interface {
	GetByUserID(userID uint) (*model.HealthProfile, error)
	Upsert(profile *model.HealthProfile) error
}

type HealthProfileRepository struct {
	db *gorm.DB
}

func NewHealthProfileRepository(db *gorm.DB) *HealthProfileRepository {
	return &HealthProfileRepository{db: db}
}

func (r *HealthProfileRepository) GetByUserID(userID uint) (*model.HealthProfile, error) {
	var profile model.HealthProfile
	if err := r.db.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *HealthProfileRepository) Upsert(profile *model.HealthProfile) error {
	var existing model.HealthProfile
	err := r.db.Where("user_id = ?", profile.UserID).First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.Create(profile).Error
	}
	if err != nil {
		return err
	}

	profile.ID = existing.ID
	return r.db.Save(profile).Error
}
