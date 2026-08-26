package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"time"
)

type INutritionDashboardService interface {
	Get(userID uint, date time.Time) (*model.NutritionDashboard, error)
}

type NutritionDashboardService struct {
	profileRepo repository.IHealthProfileRepository
	mealRepo    repository.IMealRepository
}

func NewNutritionDashboardService(profileRepo repository.IHealthProfileRepository, mealRepo repository.IMealRepository) INutritionDashboardService {
	return &NutritionDashboardService{profileRepo: profileRepo, mealRepo: mealRepo}
}

func (s *NutritionDashboardService) Get(userID uint, date time.Time) (*model.NutritionDashboard, error) {
	profile, err := s.profileRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	target, err := CalculateDailyTarget(*profile)
	if err != nil {
		return nil, err
	}

	todayConsumed, err := s.mealRepo.NutritionByDateRange(userID, date, date)
	if err != nil {
		return nil, err
	}

	weekStart := startOfWeek(date)
	weekEnd := weekStart.AddDate(0, 0, 6)
	weekConsumed, err := s.mealRepo.NutritionByDateRange(userID, weekStart, weekEnd)
	if err != nil {
		return nil, err
	}

	dailyTarget := nutritionSummaryFromTarget(target)
	weeklyTarget := multiplyNutritionSummary(dailyTarget, 7)
	return &model.NutritionDashboard{
		Date:  date.Format("2006-01-02"),
		Today: progress(*todayConsumed, dailyTarget),
		Week:  progress(*weekConsumed, weeklyTarget),
	}, nil
}

func startOfWeek(date time.Time) time.Time {
	dayOffset := (int(date.Weekday()) + 6) % 7
	return date.AddDate(0, 0, -dayOffset)
}

func nutritionSummaryFromTarget(target model.DailyNutritionTarget) model.NutritionSummary {
	return model.NutritionSummary{
		Calories: target.Calories,
		ProteinG: target.ProteinG,
		FatG:     target.FatG,
		CarbsG:   target.CarbsG,
	}
}

func multiplyNutritionSummary(summary model.NutritionSummary, multiplier float64) model.NutritionSummary {
	return model.NutritionSummary{
		Calories: summary.Calories * multiplier,
		ProteinG: summary.ProteinG * multiplier,
		FatG:     summary.FatG * multiplier,
		CarbsG:   summary.CarbsG * multiplier,
	}
}

func progress(consumed, target model.NutritionSummary) model.NutritionProgress {
	return model.NutritionProgress{
		Consumed: consumed,
		Target:   target,
		Remaining: model.NutritionSummary{
			Calories: target.Calories - consumed.Calories,
			ProteinG: target.ProteinG - consumed.ProteinG,
			FatG:     target.FatG - consumed.FatG,
			CarbsG:   target.CarbsG - consumed.CarbsG,
		},
	}
}
