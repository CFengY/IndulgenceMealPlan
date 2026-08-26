package service

import "IndulgenceMealPlan/model"

type CompensationAdvice struct {
	NeedsCompensation bool                   `json:"needs_compensation"`
	PerMealReduction  model.NutritionSummary `json:"per_meal_reduction"`
}

func BuildCompensationAdvice(remaining model.NutritionSummary, remainingMeals int) CompensationAdvice {
	if remainingMeals <= 0 || (remaining.Calories >= 0 && remaining.ProteinG >= 0 && remaining.FatG >= 0 && remaining.CarbsG >= 0) {
		return CompensationAdvice{}
	}
	reduce := func(value float64) float64 {
		if value < 0 {
			return -value / float64(remainingMeals)
		}
		return 0
	}
	return CompensationAdvice{NeedsCompensation: true, PerMealReduction: model.NutritionSummary{Calories: reduce(remaining.Calories), ProteinG: reduce(remaining.ProteinG), FatG: reduce(remaining.FatG), CarbsG: reduce(remaining.CarbsG)}}
}
