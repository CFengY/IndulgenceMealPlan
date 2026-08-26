package handler

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/service"
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockHealthProfileService struct {
	mock.Mock
}

func (m *MockHealthProfileService) Get(userID uint) (*model.HealthProfileResponse, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.HealthProfileResponse), args.Error(1)
}

func (m *MockHealthProfileService) Upsert(userID uint, profile model.HealthProfile) (*model.HealthProfileResponse, error) {
	args := m.Called(userID, profile)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.HealthProfileResponse), args.Error(1)
}

var _ service.IHealthProfileService = (*MockHealthProfileService)(nil)

func TestHealthProfileHandler_UpsertUsesAuthenticatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockHealthProfileService)
	mockSvc.On("Upsert", uint(7), mock.MatchedBy(func(profile model.HealthProfile) bool {
		return profile.Gender == model.GenderMale && profile.Age == 30 && profile.HeightCM == 175 && profile.WeightKG == 70 && profile.ActivityLevel == model.ActivityModerate && profile.Goal == model.GoalLose
	})).Return(&model.HealthProfileResponse{Profile: model.HealthProfile{UserID: 7}, DailyTarget: model.DailyNutritionTarget{Calories: 2060}}, nil)
	h := NewHealthProfileHandler(mockSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/health-profile", bytes.NewBufferString(`{"gender":"male","age":30,"height_cm":175,"weight_kg":70,"activity_level":"moderate","goal":"lose"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("currentId", uint(7))

	h.Upsert(c)

	assert.Equal(t, http.StatusOK, w.Code)
	mockSvc.AssertExpectations(t)
}

func TestHealthProfileHandler_GetReturnsNotFoundWhenProfileIsMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockHealthProfileService)
	mockSvc.On("Get", uint(7)).Return(nil, gorm.ErrRecordNotFound)
	h := NewHealthProfileHandler(mockSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/health-profile", nil)
	c.Set("currentId", uint(7))

	h.Get(c)

	assert.Equal(t, http.StatusNotFound, w.Code)
	mockSvc.AssertExpectations(t)
}

func TestHealthProfileHandler_UpsertReturnsServerErrorForPersistenceFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockHealthProfileService)
	mockSvc.On("Upsert", uint(7), mock.Anything).Return(nil, errors.New("database unavailable"))
	h := NewHealthProfileHandler(mockSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPut, "/api/v1/health-profile", bytes.NewBufferString(`{"gender":"male","age":30,"height_cm":175,"weight_kg":70,"activity_level":"moderate","goal":"lose"}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Set("currentId", uint(7))

	h.Upsert(c)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	mockSvc.AssertExpectations(t)
}
