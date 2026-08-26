package repository

import (
	"IndulgenceMealPlan/model"

	"github.com/stretchr/testify/mock"
)

type MockHealthProfileRepository struct {
	mock.Mock
}

func (m *MockHealthProfileRepository) GetByUserID(userID uint) (*model.HealthProfile, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.HealthProfile), args.Error(1)
}

func (m *MockHealthProfileRepository) Upsert(profile *model.HealthProfile) error {
	args := m.Called(profile)
	return args.Error(0)
}
