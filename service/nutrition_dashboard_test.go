package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNutritionDashboardService_GetAggregatesDayAndCalendarWeek(t *testing.T) {
	profileRepo := new(repository.MockHealthProfileRepository)
	mealRepo := new(repository.MockMealRepository)
	profile := &model.HealthProfile{
		UserID:        7,
		Gender:        model.GenderMale,
		Age:           30,
		HeightCM:      175,
		WeightKG:      70,
		ActivityLevel: model.ActivityModerate,
		Goal:          model.GoalLose,
	}
	date := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	weekStart := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	weekEnd := time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)

	profileRepo.On("GetByUserID", uint(7)).Return(profile, nil)
	mealRepo.On("NutritionByDateRange", uint(7), date, date).Return(&model.NutritionSummary{Calories: 500, ProteinG: 20, FatG: 10, CarbsG: 60}, nil)
	mealRepo.On("NutritionByDateRange", uint(7), weekStart, weekEnd).Return(&model.NutritionSummary{Calories: 2600, ProteinG: 120, FatG: 60, CarbsG: 320}, nil)
	svc := NewNutritionDashboardService(profileRepo, mealRepo)

	dashboard, err := svc.Get(7, date)

	require.NoError(t, err)
	assert.Equal(t, "2026-08-26", dashboard.Date)
	assert.Equal(t, 2060.0, dashboard.Today.Target.Calories)
	assert.Equal(t, 500.0, dashboard.Today.Consumed.Calories)
	assert.Equal(t, 1560.0, dashboard.Today.Remaining.Calories)
	assert.Equal(t, 14420.0, dashboard.Week.Target.Calories)
	assert.Equal(t, 11820.0, dashboard.Week.Remaining.Calories)
	profileRepo.AssertExpectations(t)
	mealRepo.AssertExpectations(t)
}

func TestNutritionDashboardService_GetReturnsMissingProfileError(t *testing.T) {
	profileRepo := new(repository.MockHealthProfileRepository)
	mealRepo := new(repository.MockMealRepository)
	profileRepo.On("GetByUserID", uint(7)).Return(nil, gorm.ErrRecordNotFound)
	svc := NewNutritionDashboardService(profileRepo, mealRepo)

	_, err := svc.Get(7, time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC))

	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	profileRepo.AssertExpectations(t)
}
