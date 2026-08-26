package handler

import (
	"IndulgenceMealPlan/model"
	"IndulgenceMealPlan/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"time"
)

type IndulgenceMealHandler struct {
	svc *service.IndulgenceMealService
}

func NewIndulgenceMealHandler(svc *service.IndulgenceMealService) *IndulgenceMealHandler {
	return &IndulgenceMealHandler{svc}
}

type indulgenceMealRequest struct {
	FoodName string  `json:"food_name"`
	PlanDate string  `json:"plan_date"`
	Calories float64 `json:"calories"`
	ProteinG float64 `json:"protein_g"`
	FatG     float64 `json:"fat_g"`
	CarbsG   float64 `json:"carbs_g"`
	Note     string  `json:"note"`
}

func (h *IndulgenceMealHandler) Create(c *gin.Context) {
	user, ok := currentUserID(c)
	if !ok {
		return
	}
	var r indulgenceMealRequest
	if c.ShouldBindJSON(&r) != nil {
		c.JSON(400, gin.H{"error": "计划餐格式错误"})
		return
	}
	d, e := time.Parse("2006-01-02", r.PlanDate)
	if e != nil {
		c.JSON(400, gin.H{"error": "plan_date 格式错误，应为 2006-01-02"})
		return
	}
	e = h.svc.Create(user, model.PlannedIndulgenceMeal{FoodName: r.FoodName, PlanDate: d, Calories: r.Calories, ProteinG: r.ProteinG, FatG: r.FatG, CarbsG: r.CarbsG, Note: r.Note})
	if e != nil {
		c.JSON(400, gin.H{"error": "计划餐数据无效"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "计划餐已保存"})
}
func (h *IndulgenceMealHandler) List(c *gin.Context) {
	user, ok := currentUserID(c)
	if !ok {
		return
	}
	plans, e := h.svc.List(user)
	if e != nil {
		c.JSON(500, gin.H{"error": "获取计划餐失败"})
		return
	}
	c.JSON(200, gin.H{"data": plans})
}
func (h *IndulgenceMealHandler) Delete(c *gin.Context) {
	user, ok := currentUserID(c)
	if !ok {
		return
	}
	id, e := strconv.ParseUint(c.Param("id"), 10, 32)
	if e != nil {
		c.JSON(400, gin.H{"error": "无效 ID"})
		return
	}
	if e = h.svc.Delete(user, uint(id)); e != nil {
		c.JSON(500, gin.H{"error": "删除计划餐失败"})
		return
	}
	c.JSON(200, gin.H{"message": "计划餐已删除"})
}
func (h *IndulgenceMealHandler) Impact(c *gin.Context) {
	user, ok := currentUserID(c)
	if !ok {
		return
	}
	id, e := strconv.ParseUint(c.Param("id"), 10, 32)
	if e != nil {
		c.JSON(400, gin.H{"error": "无效 ID"})
		return
	}
	impact, e := h.svc.Impact(user, uint(id))
	if e != nil {
		c.JSON(404, gin.H{"error": "计划餐或营养目标不存在"})
		return
	}
	remainingMeals := 3
	if value := c.Query("remaining_meals"); value != "" {
		remainingMeals, e = strconv.Atoi(value)
		if e != nil || remainingMeals < 1 || remainingMeals > 6 { c.JSON(400, gin.H{"error": "remaining_meals 必须为 1-6"}); return }
	}
	c.JSON(200, gin.H{"data": gin.H{"impact": impact, "compensation": service.BuildCompensationAdvice(impact.Today.Remaining, remainingMeals)}})
}
