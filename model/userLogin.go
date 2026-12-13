package model

import "gorm.io/gorm"

// PasswordVersion is explicit so legacy passwords that resemble hashes are unambiguous.
const (
	PasswordLegacy     uint8 = 0
	PasswordArgon2idV1 uint8 = 1
)

type User struct {
	// ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	gorm.Model
	Username        string         `gorm:"type:varchar(50);unique;not null" json:"username"`
	Password        string         `gorm:"type:varchar(255);not null" json:"-"`
	PasswordVersion uint8          `gorm:"not null;default:0" json:"-"`
	Meals           []Meal         `json:"meals,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Posts           []Post         `json:"posts,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	HealthProfile   *HealthProfile `json:"health_profile,omitempty" gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	// CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`
	// UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
	// DeletedAt *time.Time `gorm:"index" json:"deleted_at,omitempty"`
}

func (*User) TableName() string {
	return "users"
}
