package handler

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/service"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockNutritionDashboardService struct {
	mock.Mock
}

func (m *MockNutritionDashboardService) Get(userID uint, date time.Time) (*model.NutritionDashboard, error) {
	args := m.Called(userID, date)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.NutritionDashboard), args.Error(1)
}

var _ service.INutritionDashboardService = (*MockNutritionDashboardService)(nil)

func TestNutritionDashboardHandler_GetUsesRequestedDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockNutritionDashboardService)
	date := time.Date(2026, 8, 26, 0, 0, 0, 0, time.UTC)
	mockSvc.On("Get", uint(7), date).Return(&model.NutritionDashboard{Date: "2026-08-26"}, nil)
	h := NewNutritionDashboardHandler(mockSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/nutrition/dashboard?date=2026-08-26", nil)
	c.Set("currentId", uint(7))

	h.Get(c)

	assert.Equal(t, http.StatusOK, w.Code)
	mockSvc.AssertExpectations(t)
}

func TestNutritionDashboardHandler_GetRejectsInvalidDate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	mockSvc := new(MockNutritionDashboardService)
	h := NewNutritionDashboardHandler(mockSvc)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/nutrition/dashboard?date=not-a-date", nil)
	c.Set("currentId", uint(7))

	h.Get(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
