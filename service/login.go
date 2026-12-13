package service

import (
	"IndulgenceMealPlan/global"
	"IndulgenceMealPlan/middleware"
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ILoginService interface {
	// Register 注册新用户
	Register(username, password string) (map[string]interface{}, error)

	// Login 验证用户凭据并返回登录响应
	Login(username, password string) (map[string]interface{}, error)

	// Logout 登出用户
	Logout(c *gin.Context) error
}

type LoginService struct {
	repo repository.ILoginRepository
}

func NewLoginService(repo repository.ILoginRepository) ILoginService {
	return &LoginService{repo: repo}
}

func (s *LoginService) Register(username, password string) (map[string]interface{}, error) {
	if username == "" || password == "" {
		return nil, errInvalidCredentials
	}
	_, err := s.repo.GetUserByUsername(username)
	if err == nil {
		return nil, errors.New("用户已存在")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrAuthUnavailable
	}

	encoded, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Username:        username,
		Password:        encoded,
		PasswordVersion: model.PasswordArgon2idV1,
	}
	if err := s.repo.CreateUser(user); err != nil || user.ID == 0 {
		return nil, ErrAuthUnavailable
	}
	return loginResponse(user)
}

func (s *LoginService) Login(username, password string) (map[string]interface{}, error) {
	if username == "" || password == "" {
		return nil, errInvalidCredentials
	}
	user, err := s.repo.GetUserByUsername(username)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Keep the expensive step comparable for missing users and invalid passwords.
		if _, err := HashPassword(password); err != nil {
			return nil, err
		}
		return nil, errInvalidCredentials
	}
	if err != nil || user == nil || user.ID == 0 {
		return nil, ErrAuthUnavailable
	}

	switch user.PasswordVersion {
	case model.PasswordArgon2idV1:
		err = verifyPassword(user.Password, password)
	case model.PasswordLegacy:
		err = s.upgradePassword(user, password)
	default:
		return nil, errInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	return loginResponse(user)
}

func (s *LoginService) upgradePassword(user *model.User, password string) error {
	// Do the same work for incorrect legacy passwords, but never persist them.
	encoded, err := HashPassword(password)
	if err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(user.Password), []byte(password)) != 1 {
		return errInvalidCredentials
	}
	updated, err := s.repo.UpgradeLegacyPassword(user.ID, encoded)
	if err != nil {
		return ErrAuthUnavailable
	}
	if updated {
		return nil
	}
	// Another request may have completed the migration first. Verify the winning hash.
	current, err := s.repo.GetUserByUsername(user.Username)
	if err != nil || current == nil || current.ID != user.ID || current.PasswordVersion != model.PasswordArgon2idV1 {
		return ErrAuthUnavailable
	}
	return verifyPassword(current.Password, password)
}

func loginResponse(user *model.User) (map[string]interface{}, error) {
	token, err := middleware.GenerateToken(user.ID, "签发服务", global.Config.Jwt.Secret)
	if err != nil {
		return nil, ErrAuthUnavailable
	}
	return map[string]interface{}{
		"userid":   user.ID,
		"username": user.Username,
		"token":    token,
	}, nil
}

func (s *LoginService) Logout(c *gin.Context) error {
	token := c.Request.Header.Get(global.Config.Jwt.Name)
	if token == "" {
		return fmt.Errorf("token is required for logout")
	}

	// 处理Bearer前缀
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	claims := c.MustGet("claims").(*middleware.JwtPayload)

	ctx := c.Request.Context()

	ttl := time.Until(time.Unix(claims.ExpiresAt.Unix(), 0))

	err := global.Redis.Set(ctx, "logout:"+token, "true", ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to set logout token")
	}

	return nil
}
