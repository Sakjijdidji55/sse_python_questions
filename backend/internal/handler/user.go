package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/middleware"
	"sysu-question-platform/internal/model"
	"sysu-question-platform/pkg/database"
	"sysu-question-platform/pkg/utils"
)

// UserHandler 用户处理器
type UserHandler struct{}

// NewUserHandler 创建用户处理器
func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

// UpdateProfileRequest 更新个人资料请求结构
type UpdateProfileRequest struct {
	RealName  string `json:"real_name"`
	StudentID string `json:"student_id"`
	Major     string `json:"major"`
	Grade     int    `json:"grade"`
	School    string `json:"school"`
}

// GetProfile 获取用户资料
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	id, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		utils.BadRequest(c, "用户ID格式错误")
		return
	}

	db := database.GetDB()
	var user model.User
	if err := db.Preload("Stats").First(&user, uint(id)).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	// 检查是否为当前用户或管理员
	currentUser, exists := middleware.GetCurrentUser(c)
	isOwner := exists && currentUser.ID == user.ID
	isAdmin := exists && currentUser.IsAdmin()

	// 构造响应数据
	userData := gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"avatar_url": user.AvatarURL,
		"role":       user.Role,
		"school":     user.School,
		"created_at": user.CreatedAt,
	}

	// 只有用户本人或管理员才能查看详细信息
	if isOwner || isAdmin {
		userData["email"] = user.Email
		userData["email_verified"] = user.EmailVerified
		userData["last_login_at"] = user.LastLoginAt
		if user.RealName != nil {
			userData["real_name"] = *user.RealName
		}
		if user.StudentID != nil {
			userData["student_id"] = *user.StudentID
		}
		if user.Major != nil {
			userData["major"] = *user.Major
		}
		if user.Grade != nil {
			userData["grade"] = *user.Grade
		}
	}

	// 添加统计信息
	if user.Stats != nil {
		userData["stats"] = gin.H{
			"solved_questions":       user.Stats.SolvedQuestions,
			"easy_solved":           user.Stats.EasySolved,
			"medium_solved":         user.Stats.MediumSolved,
			"hard_solved":           user.Stats.HardSolved,
			"total_submissions":     user.Stats.TotalSubmissions,
			"accepted_submissions":  user.Stats.AcceptedSubmissions,
			"accuracy":              user.Stats.GetAccuracy(),
			"contest_participated":  user.Stats.ContestParticipated,
			"average_rank":          user.Stats.GetAverageRank(),
			"current_streak":        user.Stats.CurrentStreak,
			"max_streak":            user.Stats.MaxStreak,
			"rating":                user.Stats.Rating,
			"contribution":          user.Stats.Contribution,
		}
	}

	utils.Success(c, userData)
}

// UpdateProfile 更新用户资料
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	id, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		utils.BadRequest(c, "用户ID格式错误")
		return
	}

	// 检查权限：只能修改自己的资料或管理员
	currentUser, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	if currentUser.ID != uint(id) && !currentUser.IsAdmin() {
		utils.Forbidden(c, "无权修改他人资料")
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	db := database.GetDB()
	var user model.User
	if err := db.First(&user, uint(id)).Error; err != nil {
		utils.NotFound(c, "用户不存在")
		return
	}

	// 更新用户信息
	updates := make(map[string]interface{})
	if req.RealName != "" {
		updates["real_name"] = req.RealName
	}
	if req.StudentID != "" {
		updates["student_id"] = req.StudentID
	}
	if req.Major != "" {
		updates["major"] = req.Major
	}
	if req.Grade > 0 {
		updates["grade"] = req.Grade
	}
	if req.School != "" {
		updates["school"] = req.School
	}

	if len(updates) > 0 {
		if err := db.Model(&user).Updates(updates).Error; err != nil {
			utils.InternalServerError(c, "更新失败")
			return
		}
	}

	utils.SuccessWithMessage(c, "资料更新成功", nil)
}

// GetUserInfo 获取用户基本信息（用于首页展示）
func (h *UserHandler) GetUserInfo(c *gin.Context) {
	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	db := database.GetDB()
	var stats model.UserStats
	if err := db.Where("user_id = ?", user.ID).First(&stats).Error; err != nil {
		// 如果没有统计记录，创建一个默认的
		stats = model.UserStats{
			UserID: user.ID,
		}
		db.Create(&stats)
	}

	utils.Success(c, gin.H{
		"username":           user.Username,
		"email":              user.Email,
		"avatar_url":         user.AvatarURL,
		"completed_questions": stats.SolvedQuestions,
		"accuracy":           stats.GetAccuracy(),
		"contests_count":     stats.ContestParticipated,
		"ranking":            0, // TODO: 实现排名计算
	})
}

// GetUserAvatar 获取用户头像
func (h *UserHandler) GetUserAvatar(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	id, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		utils.BadRequest(c, "用户ID格式错误")
		return
	}

	db := database.GetDB()
	var user model.User
	if err := db.First(&user, uint(id)).Error; err != nil {
		// 用户不存在时返回默认头像
		c.File("static/avatars/default.jpg")
		return
	}

	// 返回用户头像文件
	if user.AvatarURL != "" {
		c.File(user.AvatarURL)
	} else {
		c.File("static/avatars/default.jpg")
	}
}

// GetUserRanking 获取用户排行榜
func (h *UserHandler) GetUserRanking(c *gin.Context) {
	params := utils.GetPaginationParams(c)
	
	db := database.GetDB()
	var users []model.User
	var total int64

	// 统计总数
	db.Model(&model.User{}).Where("status = ?", model.StatusActive).Count(&total)

	// 获取排行榜数据，按解决题目数排序
	query := db.Preload("Stats").Where("status = ?", model.StatusActive).
		Joins("LEFT JOIN user_stats ON users.id = user_stats.user_id").
		Order("user_stats.solved_questions DESC, user_stats.rating DESC").
		Offset(params.Offset).Limit(params.PageSize)

	if err := query.Find(&users).Error; err != nil {
		utils.InternalServerError(c, "获取排行榜失败")
		return
	}

	var rankings []gin.H
	for i, user := range users {
		rank := params.Offset + i + 1
		userData := gin.H{
			"rank":       rank,
			"id":         user.ID,
			"username":   user.Username,
			"avatar_url": user.AvatarURL,
			"school":     user.School,
		}

		if user.Stats != nil {
			userData["solved_questions"] = user.Stats.SolvedQuestions
			userData["accuracy"] = user.Stats.GetAccuracy()
			userData["rating"] = user.Stats.Rating
			userData["contest_participated"] = user.Stats.ContestParticipated
		} else {
			userData["solved_questions"] = 0
			userData["accuracy"] = 0.0
			userData["rating"] = 1200
			userData["contest_participated"] = 0
		}

		rankings = append(rankings, userData)
	}

	result := utils.NewPaginationResult(params, total, rankings)
	utils.Success(c, result)
}

// GetUserSubmissions 获取用户提交记录
func (h *UserHandler) GetUserSubmissions(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		utils.BadRequest(c, "用户ID不能为空")
		return
	}

	id, err := strconv.ParseUint(userID, 10, 32)
	if err != nil {
		utils.BadRequest(c, "用户ID格式错误")
		return
	}

	// 检查权限：只能查看自己的提交记录或管理员
	currentUser, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	if currentUser.ID != uint(id) && !currentUser.IsAdmin() {
		utils.Forbidden(c, "无权查看他人提交记录")
		return
	}

	params := utils.GetPaginationParams(c)
	db := database.GetDB()

	var submissions []model.Submission
	var total int64

	// 统计总数
	db.Model(&model.Submission{}).Where("user_id = ?", id).Count(&total)

	// 获取提交记录
	if err := db.Preload("Question", "status = ?", model.QuestionStatusPublished).
		Where("user_id = ?", id).
		Order("created_at DESC").
		Offset(params.Offset).Limit(params.PageSize).
		Find(&submissions).Error; err != nil {
		utils.InternalServerError(c, "获取提交记录失败")
		return
	}

	var submissionData []gin.H
	for _, submission := range submissions {
		data := gin.H{
			"id":             submission.ID,
			"question_id":    submission.QuestionID,
			"question_title": "",
			"language":       submission.Language,
			"status":         submission.Status,
			"status_display": submission.GetStatusDisplayName(),
			"score":          submission.Score,
			"created_at":     submission.CreatedAt,
		}

		if submission.Question.ID != 0 {
			data["question_title"] = submission.Question.Title
		}

		if submission.ExecutionTime != nil {
			data["execution_time"] = *submission.ExecutionTime
		}

		if submission.MemoryUsed != nil {
			data["memory_used"] = *submission.MemoryUsed
		}

		submissionData = append(submissionData, data)
	}

	result := utils.NewPaginationResult(params, total, submissionData)
	utils.Success(c, result)
}