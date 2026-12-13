package service

import (
	"IndulgenceMealPlan/config"
	"IndulgenceMealPlan/global"
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/repository"
	"errors"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupLoginTest() {
	if global.Config == nil {
		global.Config = &config.Config{
			Jwt: config.JwtConfig{
				Secret:     "test-secret",
				Expiration: 3600,
				Name:       "Authorization",
			},
		}
	}
	if global.Redis == nil {
		mr, err := miniredis.Run()
		if err != nil {
			panic(err)
		}
		global.Redis = redis.NewClient(&redis.Options{Addr: mr.Addr()})
	}
	gin.SetMode(gin.TestMode)
}

func TestLoginService_Register_Success(t *testing.T) {
	setupLoginTest()

	mockRepo := new(repository.MockLoginRepository)
	mockRepo.On("GetUserByUsername", "newuser").Return(nil, gorm.ErrRecordNotFound)
	var stored model.User
	mockRepo.On("CreateUser", mock.AnythingOfType("*model.User")).Run(func(args mock.Arguments) {
		user := args.Get(0).(*model.User)
		user.ID = 11
		stored = *user
	}).Return(nil).Once()

	svc := NewLoginService(mockRepo)

	result, err := svc.Register("newuser", "password123")
	require.NoError(t, err)
	assert.Equal(t, "newuser", result["username"])
	require.Equal(t, uint(11), result["userid"])
	require.Equal(t, model.PasswordArgon2idV1, stored.PasswordVersion)
	require.True(t, strings.HasPrefix(stored.Password, "$argon2id$"))
	require.NoError(t, verifyPassword(stored.Password, "password123"))
	require.NotContains(t, result, "password")
	assert.NotEmpty(t, result["token"])
	mockRepo.AssertExpectations(t)
}

func TestLoginService_Register_DuplicateUser(t *testing.T) {
	setupLoginTest()

	mockRepo := new(repository.MockLoginRepository)
	existingUser := &model.User{Username: "existing"}
	existingUser.ID = 1
	mockRepo.On("GetUserByUsername", "existing").Return(existingUser, nil)

	svc := NewLoginService(mockRepo)

	_, err := svc.Register("existing", "password123")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "用户已存在")
}

func TestLoginService_Login_Success(t *testing.T) {
	setupLoginTest()

	mockRepo := new(repository.MockLoginRepository)
	encoded, err := HashPassword("password123")
	require.NoError(t, err)
	user := &model.User{Username: "testuser", Password: encoded, PasswordVersion: model.PasswordArgon2idV1}
	user.ID = 1
	mockRepo.On("GetUserByUsername", "testuser").Return(user, nil)

	svc := NewLoginService(mockRepo)

	result, err := svc.Login("testuser", "password123")
	require.NoError(t, err)
	assert.Equal(t, "testuser", result["username"])
	assert.NotEmpty(t, result["token"])
}

func TestLoginService_Login_WrongPassword(t *testing.T) {
	setupLoginTest()

	mockRepo := new(repository.MockLoginRepository)
	user := &model.User{Username: "testuser", Password: "correctpass"}
	user.ID = 1
	mockRepo.On("GetUserByUsername", "testuser").Return(user, nil)

	svc := NewLoginService(mockRepo)

	_, err := svc.Login("testuser", "wrongpass")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "无效的用户名或密码")
}

func TestLoginService_Login_UserNotFound(t *testing.T) {
	setupLoginTest()

	mockRepo := new(repository.MockLoginRepository)
	mockRepo.On("GetUserByUsername", "nonexistent").Return(nil, gorm.ErrRecordNotFound)

	svc := NewLoginService(mockRepo)

	_, err := svc.Login("nonexistent", "pass")
	assert.ErrorIs(t, err, errInvalidCredentials)
}

func TestRegisterRequiresSavedAccount(t *testing.T) {
	for _, insertErr := range []error{errors.New("private database failure"), nil} {
		repo := new(repository.MockLoginRepository)
		repo.On("GetUserByUsername", "new").Return(nil, gorm.ErrRecordNotFound)
		// An insert that fails to assign an ID must not be authenticated either.
		repo.On("CreateUser", mock.Anything).Return(insertErr).Once()
		result, err := NewLoginService(repo).Register("new", "abc")
		require.ErrorIs(t, err, ErrAuthUnavailable)
		require.Nil(t, result)
		repo.AssertExpectations(t)
	}
}

func TestLegacyUpgrade(t *testing.T) {
	const password = "$argon2id$old-password"
	for _, tc := range []struct {
		name     string
		written  bool
		writeErr error
		winner   string
		expected error
	}{
		{"success", true, nil, "", nil},
		{"write failed", false, errors.New("private SQL failure"), "", ErrAuthUnavailable},
		{"concurrent upgrade", false, nil, password, nil},
		{"concurrent password change", false, nil, "new-password", errInvalidCredentials},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(repository.MockLoginRepository)
			user := &model.User{Model: gorm.Model{ID: 44}, Username: "legacy", Password: password}
			repo.On("GetUserByUsername", user.Username).Return(user, nil).Once()
			var stored string
			repo.On("UpgradeLegacyPassword", user.ID, mock.AnythingOfType("string")).Run(func(args mock.Arguments) {
				stored = args.String(1)
			}).Return(tc.written, tc.writeErr).Once()
			if tc.winner != "" {
				current := *user
				encoded, err := HashPassword(tc.winner)
				require.NoError(t, err)
				current.PasswordVersion = model.PasswordArgon2idV1
				current.Password = encoded
				repo.On("GetUserByUsername", user.Username).Return(&current, nil).Once()
			}
			response, err := NewLoginService(repo).Login(user.Username, password)
			require.ErrorIs(t, err, tc.expected)
			require.NoError(t, verifyPassword(stored, password))
			if tc.expected != nil {
				require.Nil(t, response)
			} else {
				require.NotEmpty(t, response["token"])
				require.Equal(t, user.ID, response["userid"])
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestInvalidStoredPasswordsNeverFallBackToPlaintext(t *testing.T) {
	valid, err := HashPassword("different")
	require.NoError(t, err)
	for _, tc := range []struct {
		version uint8
		value   string
	}{
		{model.PasswordArgon2idV1, valid},
		{model.PasswordArgon2idV1, "not-a-hash"},
		{model.PasswordArgon2idV1, strings.Replace(valid, "m=19456", "m=9999999", 1)},
		{model.PasswordArgon2idV1, valid[:len(valid)-1] + "!"},
		{model.PasswordArgon2idV1, valid + "$trailing"},
		{99, "unknown"},
	} {
		repo := new(repository.MockLoginRepository)
		user := &model.User{Model: gorm.Model{ID: 4}, Username: "user", Password: tc.value, PasswordVersion: tc.version}
		repo.On("GetUserByUsername", user.Username).Return(user, nil).Once()
		result, err := NewLoginService(repo).Login(user.Username, tc.value)
		require.ErrorIs(t, err, errInvalidCredentials)
		require.Nil(t, result)
		repo.AssertExpectations(t)
	}
}
