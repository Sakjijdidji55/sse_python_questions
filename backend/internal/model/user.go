package model

import (
	"time"

	"github.com/jinzhu/gorm"
)

// UserRole 用户角色枚举
type UserRole string

const (
	RoleStudent UserRole = "student"
	RoleTeacher UserRole = "teacher"
	RoleAdmin   UserRole = "admin"
)

// UserStatus 用户状态枚举
type UserStatus string

const (
	StatusActive   UserStatus = "active"
	StatusInactive UserStatus = "inactive"
	StatusBanned   UserStatus = "banned"
)

// User 用户模型
type User struct {
	ID             uint       `gorm:"primary_key;auto_increment" json:"id"`
	Username       string     `gorm:"type:varchar(50);not null;unique_index" json:"username" binding:"required,min=3,max=50"`
	Email          string     `gorm:"type:varchar(100);not null;unique_index" json:"email" binding:"required,email"`
	PasswordHash   string     `gorm:"type:varchar(255);not null" json:"-"`
	AvatarURL      string     `gorm:"type:varchar(255);default:'/static/avatars/default.jpg'" json:"avatar_url"`
	Role           UserRole   `gorm:"type:enum('student','teacher','admin');default:'student'" json:"role"`
	StudentID      *string    `gorm:"type:varchar(20)" json:"student_id"`
	RealName       *string    `gorm:"type:varchar(50)" json:"real_name"`
	School         string     `gorm:"type:varchar(100);default:'中山大学'" json:"school"`
	Major          *string    `gorm:"type:varchar(50)" json:"major"`
	Grade          *int       `gorm:"type:int(4)" json:"grade"`
	Status         UserStatus `gorm:"type:enum('active','inactive','banned');default:'active'" json:"status"`
	EmailVerified  bool       `gorm:"default:false" json:"email_verified"`
	LastLoginAt    *time.Time `json:"last_login_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	// 关联关系
	CreatedQuestions     []Question             `gorm:"foreignkey:AuthorID" json:"created_questions,omitempty"`
	Submissions          []Submission           `gorm:"foreignkey:UserID" json:"submissions,omitempty"`
	QuestionStatuses     []UserQuestionStatus   `gorm:"foreignkey:UserID" json:"question_statuses,omitempty"`
	Favorites            []UserFavorite         `gorm:"foreignkey:UserID" json:"favorites,omitempty"`
	CreatedContests      []Contest              `gorm:"foreignkey:AuthorID" json:"created_contests,omitempty"`
	ContestParticipants  []ContestParticipant   `gorm:"foreignkey:UserID" json:"contest_participants,omitempty"`
	Stats                *UserStats             `gorm:"foreignkey:UserID" json:"stats,omitempty"`
	Sessions             []UserSession          `gorm:"foreignkey:UserID" json:"sessions,omitempty"`
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}

// BeforeCreate 创建前钩子
func (u *User) BeforeCreate(scope *gorm.Scope) error {
	if u.AvatarURL == "" {
		u.AvatarURL = "/static/avatars/default.jpg"
	}
	return nil
}

// IsAdmin 判断是否为管理员
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// IsTeacher 判断是否为教师
func (u *User) IsTeacher() bool {
	return u.Role == RoleTeacher
}

// IsStudent 判断是否为学生
func (u *User) IsStudent() bool {
	return u.Role == RoleStudent
}

// IsActive 判断用户是否激活
func (u *User) IsActive() bool {
	return u.Status == StatusActive
}

// UserStats 用户统计模型
type UserStats struct {
	UserID                uint      `gorm:"primary_key" json:"user_id"`
	TotalSubmissions      int       `gorm:"default:0" json:"total_submissions"`
	AcceptedSubmissions   int       `gorm:"default:0" json:"accepted_submissions"`
	SolvedQuestions       int       `gorm:"default:0" json:"solved_questions"`
	EasySolved            int       `gorm:"default:0" json:"easy_solved"`
	MediumSolved          int       `gorm:"default:0" json:"medium_solved"`
	HardSolved            int       `gorm:"default:0" json:"hard_solved"`
	ContestParticipated   int       `gorm:"default:0" json:"contest_participated"`
	ContestRankSum        int       `gorm:"default:0" json:"contest_rank_sum"`
	MaxStreak             int       `gorm:"default:0" json:"max_streak"`
	CurrentStreak         int       `gorm:"default:0" json:"current_streak"`
	LastSolveDate         *time.Time `gorm:"type:date" json:"last_solve_date"`
	Rating                int       `gorm:"default:1200" json:"rating"`
	Contribution          int       `gorm:"default:0" json:"contribution"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`

	// 关联关系
	User User `gorm:"foreignkey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (UserStats) TableName() string {
	return "user_stats"
}

// GetAccuracy 获取正确率
func (us *UserStats) GetAccuracy() float64 {
	if us.TotalSubmissions == 0 {
		return 0
	}
	return float64(us.AcceptedSubmissions) / float64(us.TotalSubmissions) * 100
}

// GetAverageRank 获取平均排名
func (us *UserStats) GetAverageRank() float64 {
	if us.ContestParticipated == 0 {
		return 0
	}
	return float64(us.ContestRankSum) / float64(us.ContestParticipated)
}

// UserSession 用户会话模型
type UserSession struct {
	ID         uint      `gorm:"primary_key;auto_increment" json:"id"`
	UserID     uint      `gorm:"not null;index" json:"user_id"`
	Token      string    `gorm:"type:varchar(512);not null;index" json:"token"`
	DeviceInfo *string   `gorm:"type:varchar(255)" json:"device_info"`
	IPAddress  *string   `gorm:"type:varchar(45)" json:"ip_address"`
	ExpiresAt  time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`

	// 关联关系
	User User `gorm:"foreignkey:UserID" json:"user,omitempty"`
}

// TableName 设置表名
func (UserSession) TableName() string {
	return "user_sessions"
}

// IsExpired 判断会话是否已过期
func (us *UserSession) IsExpired() bool {
	return time.Now().After(us.ExpiresAt)
}

// VerificationType 验证类型枚举
type VerificationType string

const (
	VerificationRegister     VerificationType = "register"
	VerificationResetPassword VerificationType = "reset_password"
	VerificationChangeEmail  VerificationType = "change_email"
)

// EmailVerification 邮箱验证模型
type EmailVerification struct {
	ID        uint             `gorm:"primary_key;auto_increment" json:"id"`
	Email     string           `gorm:"type:varchar(100);not null;index" json:"email"`
	Code      string           `gorm:"type:varchar(10);not null;index" json:"code"`
	Type      VerificationType `gorm:"type:enum('register','reset_password','change_email');default:'register'" json:"type"`
	Used      bool             `gorm:"default:false" json:"used"`
	ExpiresAt time.Time        `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time        `json:"created_at"`
}

// TableName 设置表名
func (EmailVerification) TableName() string {
	return "email_verifications"
}

// IsExpired 判断验证码是否已过期
func (ev *EmailVerification) IsExpired() bool {
	return time.Now().After(ev.ExpiresAt)
}

// IsValid 判断验证码是否有效
func (ev *EmailVerification) IsValid() bool {
	return !ev.Used && !ev.IsExpired()
}