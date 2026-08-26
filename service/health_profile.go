package service

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"errors"
	"fmt"
	"math"
)

var ErrInvalidHealthProfile = errors.New("invalid health profile")

type IHealthProfileService interface {
	Get(userID uint) (*model.HealthProfileResponse, error)
	Upsert(userID uint, profile model.HealthProfile) (*model.HealthProfileResponse, error)
}

type HealthProfileService struct {
	repo repository.IHealthProfileRepository
}

func NewHealthProfileService(repo repository.IHealthProfileRepository) IHealthProfileService {
	return &HealthProfileService{repo: repo}
}

func (s *HealthProfileService) Get(userID uint) (*model.HealthProfileResponse, error) {
	profile, err := s.repo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	target, err := CalculateDailyTarget(*profile)
	if err != nil {
		return nil, err
	}
	return &model.HealthProfileResponse{Profile: *profile, DailyTarget: target}, nil
}

func (s *HealthProfileService) Upsert(userID uint, profile model.HealthProfile) (*model.HealthProfileResponse, error) {
	profile.UserID = userID
	target, err := CalculateDailyTarget(profile)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Upsert(&profile); err != nil {
		return nil, err
	}
	return &model.HealthProfileResponse{Profile: profile, DailyTarget: target}, nil
}

func CalculateDailyTarget(profile model.HealthProfile) (model.DailyNutritionTarget, error) {
	if err := validateHealthProfile(profile); err != nil {
		return model.DailyNutritionTarget{}, err
	}

	bmr := 10*profile.WeightKG + 6.25*profile.HeightCM - 5*float64(profile.Age)
	if profile.Gender == model.GenderMale {
		bmr += 5
	} else {
		bmr -= 161
	}

	tdee := bmr * activityFactor(profile.ActivityLevel)
	calories := tdee + goalCalorieAdjustment(profile.Goal)
	calories = math.Round(calories/10) * 10

	protein := roundToOneDecimal(1.6 * profile.WeightKG)
	fat := roundToOneDecimal(0.8 * profile.WeightKG)
	carbs := roundToOneDecimal(math.Max(0, (calories-protein*4-fat*9)/4))

	return model.DailyNutritionTarget{
		Calories: calories,
		ProteinG: protein,
		FatG:     fat,
		CarbsG:   carbs,
	}, nil
}

func validateHealthProfile(profile model.HealthProfile) error {
	if profile.Gender != model.GenderMale && profile.Gender != model.GenderFemale {
		return fmt.Errorf("%w: gender 必须为 male 或 female", ErrInvalidHealthProfile)
	}
	if profile.Age < 18 || profile.Age > 100 {
		return fmt.Errorf("%w: age 必须在 18 到 100 之间", ErrInvalidHealthProfile)
	}
	if profile.HeightCM < 100 || profile.HeightCM > 250 {
		return fmt.Errorf("%w: height_cm 必须在 100 到 250 之间", ErrInvalidHealthProfile)
	}
	if profile.WeightKG < 30 || profile.WeightKG > 300 {
		return fmt.Errorf("%w: weight_kg 必须在 30 到 300 之间", ErrInvalidHealthProfile)
	}
	if activityFactor(profile.ActivityLevel) == 0 {
		return fmt.Errorf("%w: activity_level 无效", ErrInvalidHealthProfile)
	}
	if profile.Goal != model.GoalLose && profile.Goal != model.GoalMaintain && profile.Goal != model.GoalGain {
		return fmt.Errorf("%w: goal 必须为 lose、maintain 或 gain", ErrInvalidHealthProfile)
	}
	return nil
}

func activityFactor(level model.ActivityLevel) float64 {
	switch level {
	case model.ActivitySedentary:
		return 1.2
	case model.ActivityLight:
		return 1.375
	case model.ActivityModerate:
		return 1.55
	case model.ActivityActive:
		return 1.725
	case model.ActivityVeryActive:
		return 1.9
	default:
		return 0
	}
}

func goalCalorieAdjustment(goal model.NutritionGoal) float64 {
	switch goal {
	case model.GoalLose:
		return -500
	case model.GoalGain:
		return 300
	default:
		return 0
	}
}

func roundToOneDecimal(value float64) float64 {
	return math.Round(value*10) / 10
}
