package model

import (
	"gorm.io/gorm"
	"time"
)

type PlannedIndulgenceMeal struct {
	gorm.Model
	UserID   uint      `gorm:"index;not null" json:"user_id"`
	FoodName string    `gorm:"type:varchar(100);not null" json:"food_name"`
	PlanDate time.Time `gorm:"type:date;not null" json:"plan_date"`
	Calories float64   `json:"calories"`
	ProteinG float64   `json:"protein_g"`
	FatG     float64   `json:"fat_g"`
	CarbsG   float64   `json:"carbs_g"`
	Note     string    `gorm:"type:varchar(255)" json:"note"`
}

func (*PlannedIndulgenceMeal) TableName() string { return "planned_indulgence_meals" }
