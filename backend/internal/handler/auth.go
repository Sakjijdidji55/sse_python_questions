package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/config"
	"sysu-question-platform/internal/middleware"
	"sysu-question-platform/internal/model"
	"sysu-question-platform/pkg/database"
	"sysu-question-platform/pkg/utils"
)

// AuthHandler 认证处理器
type AuthHandler struct{}

// NewAuthHandler 创建认证处理器
func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

// RegisterRequest 注册请求结构
type RegisterRequest struct {
	Username         string `json:"username" binding:"required,min=3,max=50"`
	Email            string `json:"email" binding:"required,email"`
	Password         string `json:"password" binding:"required,min=6"`
	VerificationCode string `json:"verification_code" binding:"required"`
	StudentID        string `json:"student_id"`
	RealName         string `json:"real_name"`
	Major            string `json:"major"`
	Grade            int    `json:"grade"`
}

// LoginRequest 登录请求结构
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// SendCodeRequest 发送验证码请求结构
type SendCodeRequest struct {
	Email string `json:"email" binding:"required,email"`
	Type  string `json:"type"` // register, reset_password, change_email
}

// ResetPasswordRequest 重置密码请求结构
type ResetPasswordRequest struct {
	Email            string `json:"email" binding:"required,email"`
	VerificationCode string `json:"verification_code" binding:"required"`
	NewPassword      string `json:"new_password" binding:"required,min=6"`
}

// ChangePasswordRequest 修改密码请求结构
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// Register 用户注册
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	db := database.GetDB()

	// 验证验证码
	var verification model.EmailVerification
	if err := db.Where("email = ? AND code = ? AND type = ? AND used = ? AND expires_at > ?",
		req.Email, req.VerificationCode, model.VerificationRegister, false, time.Now()).
		First(&verification).Error; err != nil {
		utils.BadRequest(c, "验证码无效或已过期")
		return
	}

	// 检查用户名是否已存在
	var existingUser model.User
	if err := db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser).Error; err == nil {
		if existingUser.Username == req.Username {
			utils.Conflict(c, "用户名已存在")
			return
		}
		if existingUser.Email == req.Email {
			utils.Conflict(c, "邮箱已注册")
			return
		}
	}

	// 密码哈希
	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.InternalServerError(c, "密码加密失败")
		return
	}

	// 创建用户
	user := model.User{
		Username:      req.Username,
		Email:         req.Email,
		PasswordHash:  passwordHash,
		Role:          model.RoleStudent,
		EmailVerified: true,
	}

	if req.StudentID != "" {
		user.StudentID = &req.StudentID
	}
	if req.RealName != "" {
		user.RealName = &req.RealName
	}
	if req.Major != "" {
		user.Major = &req.Major
	}
	if req.Grade > 0 {
		user.Grade = &req.Grade
	}

	// 使用事务
	err = database.Transaction(func(tx *database.DB) error {
		// 创建用户
		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		// 创建用户统计记录
		userStats := model.UserStats{
			UserID: user.ID,
		}
		if err := tx.Create(&userStats).Error; err != nil {
			return err
		}

		// 标记验证码为已使用
		verification.Used = true
		if err := tx.Save(&verification).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.InternalServerError(c, "注册失败")
		return
	}

	// 发送欢迎邮件
	go func() {
		emailSender := utils.NewEmailSender()
		emailSender.SendWelcomeEmail(user.Email, user.Username)
	}()

	// 生成token
	token, err := utils.GenerateToken(user.ID, user.Username, string(user.Role))
	if err != nil {
		utils.InternalServerError(c, "生成token失败")
		return
	}

	utils.SuccessWithMessage(c, "注册成功", gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}

// Login 用户登录
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	db := database.GetDB()

	// 查找用户
	var user model.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.BadRequest(c, "邮箱或密码错误")
		return
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		utils.BadRequest(c, "邮箱或密码错误")
		return
	}

	// 检查用户状态
	if !user.IsActive() {
		utils.Forbidden(c, "账户已被禁用")
		return
	}

	// 更新最后登录时间
	now := time.Now()
	user.LastLoginAt = &now
	db.Save(&user)

	// 生成token
	token, err := utils.GenerateToken(user.ID, user.Username, string(user.Role))
	if err != nil {
		utils.InternalServerError(c, "生成token失败")
		return
	}

	// 保存会话（可选）
	session := model.UserSession{
		UserID:     user.ID,
		Token:      token,
		IPAddress:  &c.ClientIP(),
		ExpiresAt:  time.Now().Add(config.AppConfig.JWT.ExpiresIn),
	}
	db.Create(&session)

	utils.SuccessWithMessage(c, "登录成功", gin.H{
		"token": token,
		"user": gin.H{
			"id":            user.ID,
			"username":      user.Username,
			"email":         user.Email,
			"role":          user.Role,
			"avatar_url":    user.AvatarURL,
			"email_verified": user.EmailVerified,
		},
	})
}

// Logout 用户登出
func (h *AuthHandler) Logout(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	// 这里可以将token加入黑名单或删除会话记录
	// 为了简单，我们只是返回成功响应
	utils.SuccessWithMessage(c, "退出成功", nil)
}

// SendVerificationCode 发送验证码
func (h *AuthHandler) SendVerificationCode(c *gin.Context) {
	var req SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	// 验证邮箱格式
	if !utils.IsValidEmail(req.Email) {
		utils.BadRequest(c, "邮箱格式不正确")
		return
	}

	// 默认类型为注册
	if req.Type == "" {
		req.Type = string(model.VerificationRegister)
	}

	// 验证类型
	var verificationType model.VerificationType
	switch req.Type {
	case string(model.VerificationRegister):
		verificationType = model.VerificationRegister
		// 检查邮箱是否已注册
		var existingUser model.User
		if database.GetDB().Where("email = ?", req.Email).First(&existingUser).Error == nil {
			utils.Conflict(c, "邮箱已注册")
			return
		}
	case string(model.VerificationResetPassword):
		verificationType = model.VerificationResetPassword
		// 检查邮箱是否存在
		var user model.User
		if err := database.GetDB().Where("email = ?", req.Email).First(&user).Error; err != nil {
			utils.NotFound(c, "邮箱未注册")
			return
		}
	default:
		utils.BadRequest(c, "无效的验证类型")
		return
	}

	// 生成验证码
	code := utils.GenerateVerificationCode()
	expiresAt := time.Now().Add(config.AppConfig.System.VerificationCodeExpires)

	// 保存验证码
	verification := model.EmailVerification{
		Email:     req.Email,
		Code:      code,
		Type:      verificationType,
		ExpiresAt: expiresAt,
	}

	if err := database.GetDB().Create(&verification).Error; err != nil {
		utils.InternalServerError(c, "保存验证码失败")
		return
	}

	// 发送邮件
	emailSender := utils.NewEmailSender()
	if err := emailSender.SendVerificationCode(req.Email, code); err != nil {
		utils.InternalServerError(c, "发送邮件失败")
		return
	}

	utils.SuccessWithMessage(c, "验证码发送成功", gin.H{
		"expires_in": int(config.AppConfig.System.VerificationCodeExpires.Seconds()),
	})
}

// CheckLogin 检查登录状态
func (h *AuthHandler) CheckLogin(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Success(c, gin.H{
			"is_logged_in": false,
		})
		return
	}

	utils.Success(c, gin.H{
		"is_logged_in": true,
		"user_id":      user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"avatar_url":   user.AvatarURL,
		"role":         user.Role,
	})
}

// ResetPassword 重置密码
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	db := database.GetDB()

	// 验证验证码
	var verification model.EmailVerification
	if err := db.Where("email = ? AND code = ? AND type = ? AND used = ? AND expires_at > ?",
		req.Email, req.VerificationCode, model.VerificationResetPassword, false, time.Now()).
		First(&verification).Error; err != nil {
		utils.BadRequest(c, "验证码无效或已过期")
		return
	}

	// 查找用户
	var user model.User
	if err := db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	// 密码哈希
	passwordHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		utils.InternalServerError(c, "密码加密失败")
		return
	}

	// 更新密码
	user.PasswordHash = passwordHash
	if err := db.Save(&user).Error; err != nil {
		utils.InternalServerError(c, "密码更新失败")
		return
	}

	// 标记验证码为已使用
	verification.Used = true
	db.Save(&verification)

	utils.SuccessWithMessage(c, "密码重置成功", nil)
}

// ChangePassword 修改密码
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	// 验证旧密码
	if !utils.CheckPassword(req.OldPassword, user.PasswordHash) {
		utils.BadRequest(c, "原密码错误")
		return
	}

	// 密码哈希
	passwordHash, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		utils.InternalServerError(c, "密码加密失败")
		return
	}

	// 更新密码
	user.PasswordHash = passwordHash
	if err := database.GetDB().Save(user).Error; err != nil {
		utils.InternalServerError(c, "密码更新失败")
		return
	}

	utils.SuccessWithMessage(c, "密码修改成功", nil)
}