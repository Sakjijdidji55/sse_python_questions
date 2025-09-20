package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"sysu-question-platform/internal/middleware"
	"sysu-question-platform/internal/model"
	"sysu-question-platform/pkg/database"
	"sysu-question-platform/pkg/utils"
)

// QuestionHandler 题目处理器
type QuestionHandler struct{}

// NewQuestionHandler 创建题目处理器
func NewQuestionHandler() *QuestionHandler {
	return &QuestionHandler{}
}

// GetQuestionsRequest 获取题目列表请求结构
type GetQuestionsRequest struct {
	Page       int      `json:"page"`
	PageSize   int      `json:"page_size"`
	Tags       []string `json:"tags"`
	Difficulty []string `json:"difficulty"`
	Status     []string `json:"status"`
	Search     string   `json:"search"`
}

// CreateQuestionRequest 创建题目请求结构
type CreateQuestionRequest struct {
	Title        string   `json:"title" binding:"required,max=200"`
	Content      string   `json:"content" binding:"required"`
	InputFormat  string   `json:"input_format"`
	OutputFormat string   `json:"output_format"`
	Constraints  string   `json:"constraints"`
	SampleInput  string   `json:"sample_input"`
	SampleOutput string   `json:"sample_output"`
	Difficulty   string   `json:"difficulty" binding:"required,oneof=easy medium hard"`
	TimeLimit    int      `json:"time_limit"`
	MemoryLimit  int      `json:"memory_limit"`
	Source       string   `json:"source"`
	TagIDs       []uint   `json:"tag_ids"`
}

// UpdateQuestionRequest 更新题目请求结构
type UpdateQuestionRequest struct {
	Title        string   `json:"title" binding:"max=200"`
	Content      string   `json:"content"`
	InputFormat  string   `json:"input_format"`
	OutputFormat string   `json:"output_format"`
	Constraints  string   `json:"constraints"`
	SampleInput  string   `json:"sample_input"`
	SampleOutput string   `json:"sample_output"`
	Difficulty   string   `json:"difficulty" binding:"omitempty,oneof=easy medium hard"`
	TimeLimit    int      `json:"time_limit"`
	MemoryLimit  int      `json:"memory_limit"`
	Source       string   `json:"source"`
	TagIDs       []uint   `json:"tag_ids"`
	Status       string   `json:"status" binding:"omitempty,oneof=draft published archived"`
}

// GetQuestions 获取题目列表
func (h *QuestionHandler) GetQuestions(c *gin.Context) {
	var req GetQuestionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果JSON绑定失败，尝试从查询参数获取
		req = GetQuestionsRequest{
			Page:     1,
			PageSize: 20,
		}
		
		if page, err := strconv.Atoi(c.DefaultQuery("page", "1")); err == nil {
			req.Page = page
		}
		if pageSize, err := strconv.Atoi(c.DefaultQuery("page_size", "20")); err == nil {
			req.PageSize = pageSize
		}
		if tags := c.Query("tags"); tags != "" {
			req.Tags = strings.Split(tags, ",")
		}
		if difficulty := c.Query("difficulty"); difficulty != "" {
			req.Difficulty = strings.Split(difficulty, ",")
		}
		if status := c.Query("status"); status != "" {
			req.Status = strings.Split(status, ",")
		}
		req.Search = c.Query("search")
	}

	// 验证分页参数
	if req.Page < 1 {
		req.Page = 1
	}
	if req.PageSize < 1 || req.PageSize > 100 {
		req.PageSize = 20
	}

	db := database.GetDB()
	var questions []model.Question
	var total int64

	// 构建查询
	query := db.Model(&model.Question{}).Where("status = ?", model.QuestionStatusPublished)

	// 搜索条件
	if req.Search != "" {
		query = query.Where("title LIKE ? OR content LIKE ?", "%"+req.Search+"%", "%"+req.Search+"%")
	}

	// 难度筛选
	if len(req.Difficulty) > 0 {
		query = query.Where("difficulty IN ?", req.Difficulty)
	}

	// 标签筛选
	if len(req.Tags) > 0 {
		query = query.Joins("JOIN question_tags ON questions.id = question_tags.question_id").
			Joins("JOIN tags ON question_tags.tag_id = tags.id").
			Where("tags.name IN ?", req.Tags).
			Group("questions.id")
	}

	// 统计总数
	query.Count(&total)

	// 获取题目列表
	offset := (req.Page - 1) * req.PageSize
	if err := query.Preload("Tags").Preload("Author").
		Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).
		Find(&questions).Error; err != nil {
		utils.InternalServerError(c, "获取题目列表失败")
		return
	}

	// 获取当前用户的解题状态
	var userStatuses []model.UserQuestionStatus
	currentUser, isAuthenticated := middleware.GetCurrentUser(c)
	if isAuthenticated {
		questionIDs := make([]uint, len(questions))
		for i, q := range questions {
			questionIDs[i] = q.ID
		}
		
		db.Where("user_id = ? AND question_id IN ?", currentUser.ID, questionIDs).
			Find(&userStatuses)
	}

	// 构建状态映射
	statusMap := make(map[uint]model.SolutionStatus)
	for _, status := range userStatuses {
		statusMap[status.QuestionID] = status.Status
	}

	// 处理用户状态筛选
	var filteredQuestions []model.Question
	if len(req.Status) > 0 && isAuthenticated {
		for _, question := range questions {
			userStatus, exists := statusMap[question.ID]
			if !exists {
				userStatus = model.SolutionStatusNotStarted
			}
			
			// 检查状态是否匹配筛选条件
			statusMatch := false
			for _, filterStatus := range req.Status {
				var targetStatus model.SolutionStatus
				switch filterStatus {
				case "finished", "solved":
					targetStatus = model.SolutionStatusSolved
				case "start", "attempted":
					targetStatus = model.SolutionStatusAttempted
				case "notstart", "not_started":
					targetStatus = model.SolutionStatusNotStarted
				default:
					continue
				}
				
				if userStatus == targetStatus {
					statusMatch = true
					break
				}
			}
			
			if statusMatch {
				filteredQuestions = append(filteredQuestions, question)
			}
		}
		questions = filteredQuestions
		total = int64(len(questions))
	}

	// 构造响应数据
	var questionData []gin.H
	for _, question := range questions {
		// 获取标签信息
		var tags []gin.H
		for _, tag := range question.Tags {
			tags = append(tags, gin.H{
				"id":           tag.ID,
				"name":         tag.Name,
				"display_name": tag.DisplayName,
				"color":        tag.Color,
			})
		}

		// 获取用户解题状态
		userStatus := model.SolutionStatusNotStarted
		if isAuthenticated {
			if status, exists := statusMap[question.ID]; exists {
				userStatus = status
			}
		}

		// 状态映射到中文
		var statusDisplay string
		switch userStatus {
		case model.SolutionStatusSolved:
			statusDisplay = "已完成"
		case model.SolutionStatusAttempted:
			statusDisplay = "尝试过"
		case model.SolutionStatusNotStarted:
			statusDisplay = "未开始"
		}

		questionData = append(questionData, gin.H{
			"id":           question.ID,
			"title":        question.Title,
			"description":  question.Content,
			"difficulty":   question.Difficulty,
			"tags":         tags,
			"state":        statusDisplay,
			"solved_count": question.SolutionCount,
			"created_at":   question.CreatedAt,
		})
	}

	params := utils.PaginationParams{
		Page:     req.Page,
		PageSize: req.PageSize,
		Offset:   offset,
	}

	result := utils.NewPaginationResult(params, total, questionData)
	utils.Success(c, result)
}

// GetQuestion 获取题目详情
func (h *QuestionHandler) GetQuestion(c *gin.Context) {
	id := c.Param("id")
	questionID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		utils.BadRequest(c, "题目ID格式错误")
		return
	}

	db := database.GetDB()
	var question model.Question
	if err := db.Preload("Tags").Preload("Author").
		First(&question, uint(questionID)).Error; err != nil {
		utils.NotFound(c, "题目不存在")
		return
	}

	// 检查题目状态
	if question.Status != model.QuestionStatusPublished {
		currentUser, exists := middleware.GetCurrentUser(c)
		if !exists || (!currentUser.IsAdmin() && !currentUser.IsTeacher() && currentUser.ID != question.AuthorID) {
			utils.NotFound(c, "题目不存在")
			return
		}
	}

	// 增加浏览量
	db.Model(&question).UpdateColumn("view_count", question.ViewCount+1)

	// 获取用户解题状态
	var userStatus *model.UserQuestionStatus
	var solution *model.Submission
	currentUser, isAuthenticated := middleware.GetCurrentUser(c)
	if isAuthenticated {
		db.Where("user_id = ? AND question_id = ?", currentUser.ID, question.ID).
			First(&userStatus)
		
		// 获取最佳提交
		if userStatus != nil && userStatus.BestSubmissionID != nil {
			db.First(&solution, *userStatus.BestSubmissionID)
		}
	}

	// 获取标签信息
	var tags []gin.H
	for _, tag := range question.Tags {
		tags = append(tags, gin.H{
			"id":           tag.ID,
			"name":         tag.Name,
			"display_name": tag.DisplayName,
			"color":        tag.Color,
		})
	}

	// 构造响应数据
	questionData := gin.H{
		"id":              question.ID,
		"title":           question.Title,
		"content":         question.Content,
		"input_format":    question.InputFormat,
		"output_format":   question.OutputFormat,
		"constraints":     question.Constraints,
		"sample_input":    question.SampleInput,
		"sample_output":   question.SampleOutput,
		"difficulty":      question.Difficulty,
		"time_limit":      question.TimeLimit,
		"memory_limit":    question.MemoryLimit,
		"source":          question.Source,
		"tags":            tags,
		"view_count":      question.ViewCount,
		"like_count":      question.LikeCount,
		"solution_count":  question.SolutionCount,
		"submission_count": question.SubmissionCount,
		"accepted_count":  question.AcceptedCount,
		"acceptance_rate": question.GetAcceptanceRate(),
		"created_at":      question.CreatedAt,
	}

	// 添加作者信息
	if question.Author.ID != 0 {
		questionData["author"] = gin.H{
			"id":       question.Author.ID,
			"username": question.Author.Username,
		}
	}

	// 添加用户状态信息
	if userStatus != nil {
		statusDisplay := "未开始"
		switch userStatus.Status {
		case model.SolutionStatusSolved:
			statusDisplay = "已完成"
		case model.SolutionStatusAttempted:
			statusDisplay = "尝试过"
		}

		questionData["user_status"] = gin.H{
			"status":            statusDisplay,
			"submission_count":  userStatus.SubmissionCount,
			"first_solved_at":   userStatus.FirstSolvedAt,
			"last_attempt_at":   userStatus.LastAttemptAt,
		}
	}

	// 添加解答信息
	var solutionData gin.H
	if solution != nil {
		solutionData = gin.H{
			"id":             solution.ID,
			"language":       solution.Language,
			"status":         solution.Status,
			"status_display": solution.GetStatusDisplayName(),
			"score":          solution.Score,
			"execution_time": solution.ExecutionTime,
			"memory_used":    solution.MemoryUsed,
			"created_at":     solution.CreatedAt,
		}
	}
	questionData["solution"] = solutionData

	utils.Success(c, questionData)
}

// CreateQuestion 创建题目
func (h *QuestionHandler) CreateQuestion(c *gin.Context) {
	var req CreateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	// 检查权限：只有教师和管理员可以创建题目
	if !user.IsTeacher() && !user.IsAdmin() {
		utils.Forbidden(c, "权限不足")
		return
	}

	// 设置默认值
	if req.TimeLimit <= 0 {
		req.TimeLimit = 1000
	}
	if req.MemoryLimit <= 0 {
		req.MemoryLimit = 256
	}

	// 生成slug
	slug := strings.ToLower(strings.ReplaceAll(req.Title, " ", "-"))

	db := database.GetDB()

	// 创建题目
	question := model.Question{
		Title:        req.Title,
		Slug:         slug,
		Content:      req.Content,
		Difficulty:   model.Difficulty(req.Difficulty),
		TimeLimit:    req.TimeLimit,
		MemoryLimit:  req.MemoryLimit,
		AuthorID:     user.ID,
		Status:       model.QuestionStatusDraft,
	}

	if req.InputFormat != "" {
		question.InputFormat = &req.InputFormat
	}
	if req.OutputFormat != "" {
		question.OutputFormat = &req.OutputFormat
	}
	if req.Constraints != "" {
		question.Constraints = &req.Constraints
	}
	if req.SampleInput != "" {
		question.SampleInput = &req.SampleInput
	}
	if req.SampleOutput != "" {
		question.SampleOutput = &req.SampleOutput
	}
	if req.Source != "" {
		question.Source = &req.Source
	}

	if err := db.Create(&question).Error; err != nil {
		utils.InternalServerError(c, "创建题目失败")
		return
	}

	// 关联标签
	if len(req.TagIDs) > 0 {
		var tags []model.Tag
		db.Where("id IN ?", req.TagIDs).Find(&tags)
		if err := db.Model(&question).Association("Tags").Replace(tags); err != nil {
			utils.InternalServerError(c, "关联标签失败")
			return
		}
	}

	utils.SuccessWithMessage(c, "题目创建成功", gin.H{
		"id": question.ID,
	})
}

// UpdateQuestion 更新题目
func (h *QuestionHandler) UpdateQuestion(c *gin.Context) {
	id := c.Param("id")
	questionID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		utils.BadRequest(c, "题目ID格式错误")
		return
	}

	var req UpdateQuestionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationError(c, "参数验证失败: "+err.Error())
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	db := database.GetDB()
	var question model.Question
	if err := db.First(&question, uint(questionID)).Error; err != nil {
		utils.NotFound(c, "题目不存在")
		return
	}

	// 检查权限：只有作者、教师和管理员可以更新题目
	if question.AuthorID != user.ID && !user.IsTeacher() && !user.IsAdmin() {
		utils.Forbidden(c, "权限不足")
		return
	}

	// 更新题目信息
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
		updates["slug"] = strings.ToLower(strings.ReplaceAll(req.Title, " ", "-"))
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Difficulty != "" {
		updates["difficulty"] = req.Difficulty
	}
	if req.TimeLimit > 0 {
		updates["time_limit"] = req.TimeLimit
	}
	if req.MemoryLimit > 0 {
		updates["memory_limit"] = req.MemoryLimit
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	// 处理可为空的字段
	updates["input_format"] = req.InputFormat
	updates["output_format"] = req.OutputFormat
	updates["constraints"] = req.Constraints
	updates["sample_input"] = req.SampleInput
	updates["sample_output"] = req.SampleOutput
	updates["source"] = req.Source

	if len(updates) > 0 {
		if err := db.Model(&question).Updates(updates).Error; err != nil {
			utils.InternalServerError(c, "更新题目失败")
			return
		}
	}

	// 更新标签关联
	if req.TagIDs != nil {
		var tags []model.Tag
		db.Where("id IN ?", req.TagIDs).Find(&tags)
		if err := db.Model(&question).Association("Tags").Replace(tags); err != nil {
			utils.InternalServerError(c, "更新标签失败")
			return
		}
	}

	utils.SuccessWithMessage(c, "题目更新成功", nil)
}

// DeleteQuestion 删除题目
func (h *QuestionHandler) DeleteQuestion(c *gin.Context) {
	id := c.Param("id")
	questionID, err := strconv.ParseUint(id, 10, 32)
	if err != nil {
		utils.BadRequest(c, "题目ID格式错误")
		return
	}

	user, exists := middleware.GetCurrentUser(c)
	if !exists {
		utils.Unauthorized(c, "请先登录")
		return
	}

	db := database.GetDB()
	var question model.Question
	if err := db.First(&question, uint(questionID)).Error; err != nil {
		utils.NotFound(c, "题目不存在")
		return
	}

	// 检查权限：只有作者和管理员可以删除题目
	if question.AuthorID != user.ID && !user.IsAdmin() {
		utils.Forbidden(c, "权限不足")
		return
	}

	// 软删除题目（设置为归档状态）
	question.Status = model.QuestionStatusArchived
	if err := db.Save(&question).Error; err != nil {
		utils.InternalServerError(c, "删除题目失败")
		return
	}

	utils.SuccessWithMessage(c, "题目删除成功", nil)
}