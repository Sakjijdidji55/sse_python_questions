package model

import (
	"time"

	"github.com/jinzhu/gorm"
)

// Difficulty 题目难度枚举
type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

// QuestionStatus 题目状态枚举
type QuestionStatus string

const (
	QuestionStatusDraft     QuestionStatus = "draft"
	QuestionStatusPublished QuestionStatus = "published"
	QuestionStatusArchived  QuestionStatus = "archived"
)

// Question 题目模型
type Question struct {
	ID              uint           `gorm:"primary_key;auto_increment" json:"id"`
	Title           string         `gorm:"type:varchar(200);not null" json:"title" binding:"required,max=200"`
	Slug            string         `gorm:"type:varchar(200);not null;unique_index" json:"slug"`
	Content         string         `gorm:"type:longtext;not null" json:"content" binding:"required"`
	InputFormat     *string        `gorm:"type:text" json:"input_format"`
	OutputFormat    *string        `gorm:"type:text" json:"output_format"`
	Constraints     *string        `gorm:"type:text" json:"constraints"`
	SampleInput     *string        `gorm:"type:text" json:"sample_input"`
	SampleOutput    *string        `gorm:"type:text" json:"sample_output"`
	Difficulty      Difficulty     `gorm:"type:enum('easy','medium','hard');default:'easy'" json:"difficulty"`
	TimeLimit       int            `gorm:"default:1000" json:"time_limit"` // 毫秒
	MemoryLimit     int            `gorm:"default:256" json:"memory_limit"` // MB
	Source          *string        `gorm:"type:varchar(100)" json:"source"`
	AuthorID        uint           `gorm:"not null;index" json:"author_id"`
	Status          QuestionStatus `gorm:"type:enum('draft','published','archived');default:'draft'" json:"status"`
	ViewCount       int            `gorm:"default:0" json:"view_count"`
	LikeCount       int            `gorm:"default:0" json:"like_count"`
	SolutionCount   int            `gorm:"default:0" json:"solution_count"`
	SubmissionCount int            `gorm:"default:0" json:"submission_count"`
	AcceptedCount   int            `gorm:"default:0" json:"accepted_count"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	// 关联关系
	Author            User                   `gorm:"foreignkey:AuthorID" json:"author,omitempty"`
	Tags              []Tag                  `gorm:"many2many:question_tags" json:"tags,omitempty"`
	Submissions       []Submission           `gorm:"foreignkey:QuestionID" json:"submissions,omitempty"`
	UserStatuses      []UserQuestionStatus   `gorm:"foreignkey:QuestionID" json:"user_statuses,omitempty"`
	Favorites         []UserFavorite         `gorm:"foreignkey:QuestionID" json:"favorites,omitempty"`
	ContestQuestions  []ContestQuestion      `gorm:"foreignkey:QuestionID" json:"contest_questions,omitempty"`
}

// TableName 设置表名
func (Question) TableName() string {
	return "questions"
}

// BeforeCreate 创建前钩子
func (q *Question) BeforeCreate(scope *gorm.Scope) error {
	if q.Slug == "" {
		// 这里可以根据标题生成slug，简单起见使用ID
		// 在实际应用中可能需要更复杂的slug生成逻辑
		q.Slug = q.Title
	}
	return nil
}

// IsPublished 判断题目是否已发布
func (q *Question) IsPublished() bool {
	return q.Status == QuestionStatusPublished
}

// GetAcceptanceRate 获取通过率
func (q *Question) GetAcceptanceRate() float64 {
	if q.SubmissionCount == 0 {
		return 0
	}
	return float64(q.AcceptedCount) / float64(q.SubmissionCount) * 100
}

// Tag 标签模型
type Tag struct {
	ID          uint      `gorm:"primary_key;auto_increment" json:"id"`
	Name        string    `gorm:"type:varchar(50);not null;unique_index" json:"name" binding:"required,max=50"`
	DisplayName string    `gorm:"type:varchar(50);not null" json:"display_name" binding:"required,max=50"`
	Color       string    `gorm:"type:varchar(7);default:'#3B82F6'" json:"color"`
	Description *string   `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联关系
	Questions []Question `gorm:"many2many:question_tags" json:"questions,omitempty"`
}

// TableName 设置表名
func (Tag) TableName() string {
	return "tags"
}

// QuestionTag 题目标签关联模型
type QuestionTag struct {
	QuestionID uint      `gorm:"primary_key" json:"question_id"`
	TagID      uint      `gorm:"primary_key" json:"tag_id"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联关系
	Question Question `gorm:"foreignkey:QuestionID" json:"question,omitempty"`
	Tag      Tag      `gorm:"foreignkey:TagID" json:"tag,omitempty"`
}

// TableName 设置表名
func (QuestionTag) TableName() string {
	return "question_tags"
}

// SolutionStatus 解题状态枚举
type SolutionStatus string

const (
	SolutionStatusNotStarted SolutionStatus = "not_started"
	SolutionStatusAttempted  SolutionStatus = "attempted"
	SolutionStatusSolved     SolutionStatus = "solved"
)

// UserQuestionStatus 用户解题状态模型
type UserQuestionStatus struct {
	ID               uint           `gorm:"primary_key;auto_increment" json:"id"`
	UserID           uint           `gorm:"not null;index" json:"user_id"`
	QuestionID       uint           `gorm:"not null;index" json:"question_id"`
	Status           SolutionStatus `gorm:"type:enum('not_started','attempted','solved');default:'not_started'" json:"status"`
	BestSubmissionID *uint          `json:"best_submission_id"`
	SubmissionCount  int            `gorm:"default:0" json:"submission_count"`
	FirstSolvedAt    *time.Time     `json:"first_solved_at"`
	LastAttemptAt    *time.Time     `json:"last_attempt_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`

	// 关联关系
	User           User        `gorm:"foreignkey:UserID" json:"user,omitempty"`
	Question       Question    `gorm:"foreignkey:QuestionID" json:"question,omitempty"`
	BestSubmission *Submission `gorm:"foreignkey:BestSubmissionID" json:"best_submission,omitempty"`
}

// TableName 设置表名
func (UserQuestionStatus) TableName() string {
	return "user_question_status"
}

// IsSolved 判断是否已解决
func (uqs *UserQuestionStatus) IsSolved() bool {
	return uqs.Status == SolutionStatusSolved
}

// UserFavorite 用户收藏模型
type UserFavorite struct {
	ID         uint      `gorm:"primary_key;auto_increment" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	QuestionID uint      `gorm:"not null;index" json:"question_id"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联关系
	User     User     `gorm:"foreignkey:UserID" json:"user,omitempty"`
	Question Question `gorm:"foreignkey:QuestionID" json:"question,omitempty"`
}

// TableName 设置表名
func (UserFavorite) TableName() string {
	return "user_favorites"
}