package repository

import (
	"IndulgenceMealPlan/model"
	"gorm.io/gorm"
)

type IIndulgenceMealRepository interface {
	GetByID(uint, uint) (*model.PlannedIndulgenceMeal, error)
	Create(*model.PlannedIndulgenceMeal) error
	List(uint) ([]model.PlannedIndulgenceMeal, error)
	Delete(uint, uint) error
}
type IndulgenceMealRepository struct{ db *gorm.DB }

func NewIndulgenceMealRepository(db *gorm.DB) *IndulgenceMealRepository {
	return &IndulgenceMealRepository{db: db}
}
func (r *IndulgenceMealRepository) GetByID(userID, id uint) (*model.PlannedIndulgenceMeal, error) {
	var meal model.PlannedIndulgenceMeal
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&meal).Error; err != nil {
		return nil, err
	}
	return &meal, nil
}

func (r *IndulgenceMealRepository) Create(meal *model.PlannedIndulgenceMeal) error {
	return r.db.Create(meal).Error
}
func (r *IndulgenceMealRepository) List(userID uint) ([]model.PlannedIndulgenceMeal, error) {
	var meals []model.PlannedIndulgenceMeal
	err := r.db.Where("user_id = ?", userID).Order("plan_date ASC").Find(&meals).Error
	return meals, err
}
func (r *IndulgenceMealRepository) Delete(userID, id uint) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.PlannedIndulgenceMeal{}).Error
}
