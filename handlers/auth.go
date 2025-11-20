package handlers

import (
	"points-system/database"
	"points-system/models"
	"points-system/utils"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	db *database.DB
}

func NewAuthHandler(db *database.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	// 检查用户名是否已存在
	existingUser, _ := h.db.GetUserByUsername(req.Username)
	if existingUser != nil {
		utils.Error(c, "用户名已存在")
		return
	}

	// 加密密码
	hashedPassword, err := database.HashPassword(req.Password)
	if err != nil {
		utils.InternalError(c, "密码加密失败")
		return
	}

	user := &models.User{
		ID:        database.GenerateID(),
		Username:  req.Username,
		Password:  hashedPassword,
		Email:     req.Email,
		UserType:  req.UserType,
		Points:    0,
		CreatedAt: time.Now(),
	}

	if err := h.db.CreateUser(user); err != nil {
		utils.InternalError(c, "用户创建失败")
		return
	}

	utils.SuccessWithMessage(c, "注册成功", gin.H{
		"id":        user.ID,
		"username":  user.Username,
		"user_type": user.UserType,
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, "无效的请求参数")
		return
	}

	user, err := h.db.GetUserByUsername(req.Username)
	if err != nil {
		utils.Error(c, "用户名或密码错误")
		return
	}

	if !database.CheckPasswordHash(req.Password, user.Password) {
		utils.Error(c, "用户名或密码错误")
		return
	}

	utils.SuccessWithMessage(c, "登录成功", gin.H{
		"id":        user.ID,
		"username":  user.Username,
		"user_type": user.UserType,
		"points":    user.Points,
		"token":     user.Username,
	})
}
