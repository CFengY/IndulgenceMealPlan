package repository

import (
	"IndulgenceMealPlan/model"

	"gorm.io/gorm"
)

type ILoginRepository interface {
	CreateUser(user *model.User) error
	GetUserByUsername(username string) (*model.User, error)
	UpgradeLegacyPassword(id uint, encoded string) (bool, error)
	UpdateUser(user *model.User) error
	DeleteUser(id uint) error
}

type LoginRepository struct {
	db *gorm.DB
}

func NewLoginRepository(db *gorm.DB) *LoginRepository {
	return &LoginRepository{db: db}
}

func (r *LoginRepository) CreateUser(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *LoginRepository) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *LoginRepository) UpdateUser(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *LoginRepository) DeleteUser(id uint) error {
	return r.db.Delete(&model.User{}, id).Error
}

// UpgradeLegacyPassword writes the two fields together and leaves an already
// upgraded row untouched. Plaintext credentials never enter the SQL predicate.
func (r *LoginRepository) UpgradeLegacyPassword(id uint, encoded string) (bool, error) {
	result := r.db.Model(&model.User{}).
		Where("id = ? AND password_version = ?", id, model.PasswordLegacy).
		Updates(map[string]any{"password": encoded, "password_version": model.PasswordArgon2idV1})
	return result.RowsAffected == 1, result.Error
}
