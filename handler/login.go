package handler

import (
	"IndulgenceMealPlan/service"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

type LoginHandler struct {
	service service.ILoginService
}

func NewLoginHandler(service service.ILoginService) *LoginHandler {
	return &LoginHandler{service: service}
}

func (h *LoginHandler) Register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}

	response, err := h.service.Register(username, password)
	if errors.Is(err, service.ErrAuthUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": service.ErrAuthUnavailable.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": response})
}

func (h *LoginHandler) Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	if username == "" || password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入用户名和密码"})
		return
	}

	response, err := h.service.Login(username, password)
	if errors.Is(err, service.ErrAuthUnavailable) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": service.ErrAuthUnavailable.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": response})
}

func (h *LoginHandler) Logout(c *gin.Context) {
	token := c.GetHeader("Authorization")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "登出需要令牌"})
		return
	}

	if err := h.service.Logout(c); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "登出成功"})
}
