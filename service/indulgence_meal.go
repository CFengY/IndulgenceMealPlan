package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
)

type IndulgenceMealService struct {
	plans    repository.IIndulgenceMealRepository
	profiles repository.IHealthProfileRepository
	meals    repository.IMealRepository
}

func NewIndulgenceMealService(plans repository.IIndulgenceMealRepository, profiles repository.IHealthProfileRepository, meals repository.IMealRepository) *IndulgenceMealService {
	return &IndulgenceMealService{plans, profiles, meals}
}
func (s *IndulgenceMealService) Create(userID uint, plan model.PlannedIndulgenceMeal) error {
	plan.UserID = userID
	if plan.FoodName == "" || plan.PlanDate.IsZero() || plan.Calories < 0 || plan.ProteinG < 0 || plan.FatG < 0 || plan.CarbsG < 0 {
		return ErrInvalidHealthProfile
	}
	return s.plans.Create(&plan)
}
func (s *IndulgenceMealService) List(userID uint) ([]model.PlannedIndulgenceMeal, error) {
	return s.plans.List(userID)
}
func (s *IndulgenceMealService) Delete(userID, id uint) error { return s.plans.Delete(userID, id) }
func (s *IndulgenceMealService) Impact(userID, id uint) (*model.NutritionDashboard, error) {
	plan, err := s.plans.GetByID(userID, id)
	if err != nil {
		return nil, err
	}
	profile, err := s.profiles.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	target, err := CalculateDailyTarget(*profile)
	if err != nil {
		return nil, err
	}
	today, err := s.meals.NutritionByDateRange(userID, plan.PlanDate, plan.PlanDate)
	if err != nil {
		return nil, err
	}
	ws := startOfWeek(plan.PlanDate)
	week, err := s.meals.NutritionByDateRange(userID, ws, ws.AddDate(0, 0, 6))
	if err != nil {
		return nil, err
	}
	extra := model.NutritionSummary{Calories: plan.Calories, ProteinG: plan.ProteinG, FatG: plan.FatG, CarbsG: plan.CarbsG}
	daily := nutritionSummaryFromTarget(target)
	return &model.NutritionDashboard{Date: plan.PlanDate.Format("2006-01-02"), Today: progress(addSummary(*today, extra), daily), Week: progress(addSummary(*week, extra), multiplyNutritionSummary(daily, 7))}, nil
}
func addSummary(a, b model.NutritionSummary) model.NutritionSummary {
	return model.NutritionSummary{Calories: a.Calories + b.Calories, ProteinG: a.ProteinG + b.ProteinG, FatG: a.FatG + b.FatG, CarbsG: a.CarbsG + b.CarbsG}
}
