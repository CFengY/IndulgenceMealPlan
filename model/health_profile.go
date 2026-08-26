package model

import "gorm.io/gorm"

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
)

type ActivityLevel string

const (
	ActivitySedentary  ActivityLevel = "sedentary"
	ActivityLight      ActivityLevel = "light"
	ActivityModerate   ActivityLevel = "moderate"
	ActivityActive     ActivityLevel = "active"
	ActivityVeryActive ActivityLevel = "very_active"
)

type NutritionGoal string

const (
	GoalLose     NutritionGoal = "lose"
	GoalMaintain NutritionGoal = "maintain"
	GoalGain     NutritionGoal = "gain"
)

type HealthProfile struct {
	gorm.Model
	UserID        uint          `gorm:"uniqueIndex;not null" json:"user_id"`
	Gender        Gender        `gorm:"type:varchar(10);not null" json:"gender"`
	Age           int           `gorm:"not null" json:"age"`
	HeightCM      float64       `gorm:"not null" json:"height_cm"`
	WeightKG      float64       `gorm:"not null" json:"weight_kg"`
	ActivityLevel ActivityLevel `gorm:"type:varchar(20);not null" json:"activity_level"`
	Goal          NutritionGoal `gorm:"type:varchar(20);not null" json:"goal"`
}

func (*HealthProfile) TableName() string {
	return "health_profiles"
}

type DailyNutritionTarget struct {
	Calories float64 `json:"calories"`
	ProteinG float64 `json:"protein_g"`
	FatG     float64 `json:"fat_g"`
	CarbsG   float64 `json:"carbs_g"`
}

type HealthProfileResponse struct {
	Profile     HealthProfile        `json:"profile"`
	DailyTarget DailyNutritionTarget `json:"daily_target"`
}

type NutritionProgress struct {
	Consumed  NutritionSummary `json:"consumed"`
	Target    NutritionSummary `json:"target"`
	Remaining NutritionSummary `json:"remaining"`
}

type NutritionDashboard struct {
	Date  string            `json:"date"`
	Today NutritionProgress `json:"today"`
	Week  NutritionProgress `json:"week"`
}
