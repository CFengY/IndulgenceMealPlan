package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIndulgenceMealService_ImpactAddsPlanWithoutChangingRecordedMeals(t *testing.T) {
	profiles := new(repository.MockHealthProfileRepository)
	meals := new(repository.MockMealRepository)
	plans := new(repository.MockIndulgenceMealRepository)
	date := time.Date(2026, 8, 29, 0, 0, 0, 0, time.UTC)
	profiles.On("GetByUserID", uint(7)).Return(&model.HealthProfile{Gender: model.GenderMale, Age: 30, HeightCM: 175, WeightKG: 70, ActivityLevel: model.ActivityModerate, Goal: model.GoalLose}, nil)
	meals.On("NutritionByDateRange", uint(7), date, date).Return(&model.NutritionSummary{Calories: 600}, nil)
	meals.On("NutritionByDateRange", uint(7), time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC), time.Date(2026, 8, 30, 0, 0, 0, 0, time.UTC)).Return(&model.NutritionSummary{Calories: 3000}, nil)
	plans.On("GetByID", uint(7), uint(3)).Return(&model.PlannedIndulgenceMeal{UserID: 7, FoodName: "火锅", PlanDate: date, Calories: 1200}, nil)

	impact, err := NewIndulgenceMealService(plans, profiles, meals).Impact(7, 3)

	require.NoError(t, err)
	assert.Equal(t, 1800.0, impact.Today.Consumed.Calories)
	assert.Equal(t, 4200.0, impact.Week.Consumed.Calories)
}
