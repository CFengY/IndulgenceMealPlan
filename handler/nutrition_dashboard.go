package handler

import (
	"IndulgenceMealPlan/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type NutritionDashboardHandler struct {
	svc service.INutritionDashboardService
}

func NewNutritionDashboardHandler(svc service.INutritionDashboardService) *NutritionDashboardHandler {
	return &NutritionDashboardHandler{svc: svc}
}

func (h *NutritionDashboardHandler) Get(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	date := time.Now()
	if dateParam := c.Query("date"); dateParam != "" {
		parsedDate, err := time.Parse("2006-01-02", dateParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "date 格式错误，应为 2006-01-02"})
			return
		}
		date = parsedDate
	}

	dashboard, err := h.svc.Get(userID, date)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "请先设置营养目标"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取营养预算失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": dashboard})
}
