package handler

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type HealthProfileHandler struct {
	svc service.IHealthProfileService
}

func NewHealthProfileHandler(svc service.IHealthProfileService) *HealthProfileHandler {
	return &HealthProfileHandler{svc: svc}
}

type healthProfileRequest struct {
	Gender        model.Gender        `json:"gender"`
	Age           int                 `json:"age"`
	HeightCM      float64             `json:"height_cm"`
	WeightKG      float64             `json:"weight_kg"`
	ActivityLevel model.ActivityLevel `json:"activity_level"`
	Goal          model.NutritionGoal `json:"goal"`
}

func (h *HealthProfileHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	result, err := h.svc.Get(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "请先设置营养目标"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取营养目标失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *HealthProfileHandler) Upsert(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var request healthProfileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "健康档案格式错误"})
		return
	}
	result, err := h.svc.Upsert(userID, model.HealthProfile{
		Gender:        request.Gender,
		Age:           request.Age,
		HeightCM:      request.HeightCM,
		WeightKG:      request.WeightKG,
		ActivityLevel: request.ActivityLevel,
		Goal:          request.Goal,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidHealthProfile) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存营养目标失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": result})
}

func currentUserID(c *gin.Context) (uint, bool) {
	currentID, exists := c.Get("currentId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未获取到用户信息"})
		return 0, false
	}
	userID, ok := currentID.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未获取到用户信息"})
		return 0, false
	}
	return userID, true
}
