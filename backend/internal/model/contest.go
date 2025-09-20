package model

import (
	"time"
)

// ContestType 竞赛类型枚举
type ContestType string

const (
	ContestTypeIndividual ContestType = "individual"
	ContestTypeTeam      ContestType = "team"
)

// ContestStatus 竞赛状态枚举
type ContestStatus string

const (
	ContestStatusUpcoming ContestStatus = "upcoming"
	ContestStatusRunning  ContestStatus = "running"
	ContestStatusEnded    ContestStatus = "ended"
)

// Contest 竞赛模型
type Contest struct {
	ID               uint          `gorm:"primary_key;auto_increment" json:"id"`
	Title            string        `gorm:"type:varchar(200);not null" json:"title" binding:"required,max=200"`
	Description      *string       `gorm:"type:text" json:"description"`
	Type             ContestType   `gorm:"type:enum('individual','team');default:'individual'" json:"type"`
	Status           ContestStatus `gorm:"type:enum('upcoming','running','ended');default:'upcoming'" json:"status"`
	StartTime        time.Time     `gorm:"not null" json:"start_time" binding:"required"`
	EndTime          time.Time     `gorm:"not null" json:"end_time" binding:"required"`
	Duration         int           `gorm:"not null" json:"duration"` // 分钟
	MaxParticipants  *int          `json:"max_participants"`
	AuthorID         uint          `gorm:"not null;index" json:"author_id"`
	Rules            *string       `gorm:"type:text" json:"rules"`
	ParticipantCount int           `gorm:"default:0" json:"participant_count"`
	IsPublic         bool          `gorm:"default:true" json:"is_public"`
	Password         *string       `gorm:"type:varchar(100)" json:"password,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`

	// 关联关系
	Author              User                   `gorm:"foreignkey:AuthorID" json:"author,omitempty"`
	Questions           []Question             `gorm:"many2many:contest_questions" json:"questions,omitempty"`
	ContestQuestions    []ContestQuestion      `gorm:"foreignkey:ContestID" json:"contest_questions,omitempty"`
	Participants        []ContestParticipant   `gorm:"foreignkey:ContestID" json:"participants,omitempty"`
}

// TableName 设置表名
func (Contest) TableName() string {
	return "contests"
}

// IsUpcoming 判断竞赛是否即将开始
func (c *Contest) IsUpcoming() bool {
	return c.Status == ContestStatusUpcoming || time.Now().Before(c.StartTime)
}

// IsRunning 判断竞赛是否正在进行
func (c *Contest) IsRunning() bool {
	now := time.Now()
	return c.Status == ContestStatusRunning || (now.After(c.StartTime) && now.Before(c.EndTime))
}

// IsEnded 判断竞赛是否已结束
func (c *Contest) IsEnded() bool {
	return c.Status == ContestStatusEnded || time.Now().After(c.EndTime)
}

// GetCurrentStatus 获取当前状态
func (c *Contest) GetCurrentStatus() ContestStatus {
	now := time.Now()
	if now.Before(c.StartTime) {
		return ContestStatusUpcoming
	} else if now.After(c.EndTime) {
		return ContestStatusEnded
	} else {
		return ContestStatusRunning
	}
}

// CanJoin 判断是否可以加入竞赛
func (c *Contest) CanJoin() bool {
	if !c.IsPublic {
		return false
	}
	if c.MaxParticipants != nil && c.ParticipantCount >= *c.MaxParticipants {
		return false
	}
	return c.IsUpcoming() || c.IsRunning()
}

// GetRemainingTime 获取剩余时间（秒）
func (c *Contest) GetRemainingTime() int64 {
	if c.IsEnded() {
		return 0
	}
	if c.IsUpcoming() {
		return int64(c.StartTime.Sub(time.Now()).Seconds())
	}
	return int64(c.EndTime.Sub(time.Now()).Seconds())
}

// ContestQuestion 竞赛题目关联模型
type ContestQuestion struct {
	ContestID  uint      `gorm:"primary_key" json:"contest_id"`
	QuestionID uint      `gorm:"primary_key" json:"question_id"`
	OrderNum   int       `gorm:"default:0" json:"order_num"`
	Points     int       `gorm:"default:100" json:"points"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联关系
	Contest  Contest  `gorm:"foreignkey:ContestID" json:"contest,omitempty"`
	Question Question `gorm:"foreignkey:QuestionID" json:"question,omitempty"`
}

// TableName 设置表名
func (ContestQuestion) TableName() string {
	return "contest_questions"
}

// ContestParticipant 竞赛参与者模型
type ContestParticipant struct {
	ID                 uint       `gorm:"primary_key;auto_increment" json:"id"`
	ContestID          uint       `gorm:"not null;index" json:"contest_id"`
	UserID             uint       `gorm:"not null;index" json:"user_id"`
	TeamName           *string    `gorm:"type:varchar(100)" json:"team_name"`
	TotalScore         int        `gorm:"default:0" json:"total_score"`
	SolvedCount        int        `gorm:"default:0" json:"solved_count"`
	PenaltyTime        int        `gorm:"default:0" json:"penalty_time"`
	Rank               *int       `json:"rank"`
	LastSubmissionTime *time.Time `json:"last_submission_time"`
	JoinedAt           time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"joined_at"`

	// 关联关系
	Contest Contest `gorm:"foreignkey:ContestID" json:"contest,omitempty"`
	User    User    `gorm:"foreignkey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (ContestParticipant) TableName() string {
	return "contest_participants"
}

// GetDisplayName 获取显示名称
func (cp *ContestParticipant) GetDisplayName() string {
	if cp.TeamName != nil && *cp.TeamName != "" {
		return *cp.TeamName
	}
	// 这里需要加载User关联数据才能获取用户名
	return "参赛者"
}

// UpdateScore 更新分数
func (cp *ContestParticipant) UpdateScore(points int, submissionTime time.Time) {
	cp.TotalScore += points
	cp.SolvedCount++
	cp.LastSubmissionTime = &submissionTime
	// 这里可以添加罚时计算逻辑
}