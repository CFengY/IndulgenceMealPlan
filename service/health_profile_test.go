package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateDailyTarget_ModeratelyActiveManLosingWeight(t *testing.T) {
	profile := model.HealthProfile{
		Gender:        model.GenderMale,
		Age:           30,
		HeightCM:      175,
		WeightKG:      70,
		ActivityLevel: model.ActivityModerate,
		Goal:          model.GoalLose,
	}

	target, err := CalculateDailyTarget(profile)

	require.NoError(t, err)
	assert.Equal(t, 2060.0, target.Calories)
	assert.Equal(t, 112.0, target.ProteinG)
	assert.Equal(t, 56.0, target.FatG)
	assert.Equal(t, 277.0, target.CarbsG)
}

func TestHealthProfileService_UpsertAssignsCurrentUserAndReturnsTarget(t *testing.T) {
	repo := new(repository.MockHealthProfileRepository)
	repo.On("Upsert", &model.HealthProfile{
		UserID:        7,
		Gender:        model.GenderFemale,
		Age:           28,
		HeightCM:      165,
		WeightKG:      60,
		ActivityLevel: model.ActivityLight,
		Goal:          model.GoalMaintain,
	}).Return(nil)
	svc := NewHealthProfileService(repo)

	result, err := svc.Upsert(7, model.HealthProfile{
		Gender:        model.GenderFemale,
		Age:           28,
		HeightCM:      165,
		WeightKG:      60,
		ActivityLevel: model.ActivityLight,
		Goal:          model.GoalMaintain,
	})

	require.NoError(t, err)
	assert.Equal(t, uint(7), result.Profile.UserID)
	assert.Equal(t, 1830.0, result.DailyTarget.Calories)
	repo.AssertExpectations(t)
}

func TestCalculateDailyTarget_RejectsUnsupportedActivityLevel(t *testing.T) {
	_, err := CalculateDailyTarget(model.HealthProfile{
		Gender:        model.GenderMale,
		Age:           30,
		HeightCM:      175,
		WeightKG:      70,
		ActivityLevel: "unknown",
		Goal:          model.GoalLose,
	})

	require.Error(t, err)
	assert.Contains(t, err.Error(), "activity_level")
}
