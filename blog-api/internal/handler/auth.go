package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"blog-api/internal/service"
)

type AuthHandler struct{ Svc *service.AuthService }

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名和密码不能为空"})
		return
	}
	token, err := h.Svc.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	// 与其余管理端接口一致使用 data 包装
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"token":      token,
		"expires_in": h.Svc.Cfg.JWTTTL.Seconds(),
	}})
}
