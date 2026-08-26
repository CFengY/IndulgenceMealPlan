package service

import (
	"IndulgenceMealPlan/model"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestBuildCompensationAdvice_SplitsExcessAcrossRemainingMeals(t *testing.T) {
	advice := BuildCompensationAdvice(model.NutritionSummary{Calories: -540, ProteinG: -30, FatG: -12, CarbsG: -60}, 3)
	assert.True(t, advice.NeedsCompensation)
	assert.Equal(t, 180.0, advice.PerMealReduction.Calories)
	assert.Equal(t, 10.0, advice.PerMealReduction.ProteinG)
	assert.Equal(t, 4.0, advice.PerMealReduction.FatG)
	assert.Equal(t, 20.0, advice.PerMealReduction.CarbsG)
}
