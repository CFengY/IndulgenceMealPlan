package repository

import (
	"IndulgenceMealPlan/model"
	"github.com/stretchr/testify/mock"
)

type MockIndulgenceMealRepository struct{ mock.Mock }

func (m *MockIndulgenceMealRepository) GetByID(userID, id uint) (*model.PlannedIndulgenceMeal, error) {
	a := m.Called(userID, id)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).(*model.PlannedIndulgenceMeal), a.Error(1)
}
func (m *MockIndulgenceMealRepository) Create(meal *model.PlannedIndulgenceMeal) error {
	return m.Called(meal).Error(0)
}
func (m *MockIndulgenceMealRepository) List(userID uint) ([]model.PlannedIndulgenceMeal, error) {
	a := m.Called(userID)
	if a.Get(0) == nil {
		return nil, a.Error(1)
	}
	return a.Get(0).([]model.PlannedIndulgenceMeal), a.Error(1)
}
func (m *MockIndulgenceMealRepository) Delete(userID, id uint) error {
	return m.Called(userID, id).Error(0)
}
