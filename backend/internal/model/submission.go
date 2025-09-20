package model

import (
	"encoding/json"
	"time"

	"github.com/jinzhu/gorm"
)

// SubmissionStatus 提交状态枚举
type SubmissionStatus string

const (
	StatusPending              SubmissionStatus = "pending"
	StatusJudging              SubmissionStatus = "judging"
	StatusAccepted             SubmissionStatus = "accepted"
	StatusWrongAnswer          SubmissionStatus = "wrong_answer"
	StatusTimeLimitExceeded    SubmissionStatus = "time_limit_exceeded"
	StatusMemoryLimitExceeded  SubmissionStatus = "memory_limit_exceeded"
	StatusRuntimeError         SubmissionStatus = "runtime_error"
	StatusCompileError         SubmissionStatus = "compile_error"
	StatusSystemError          SubmissionStatus = "system_error"
)

// ProgrammingLanguage 编程语言枚举
type ProgrammingLanguage string

const (
	LanguageC          ProgrammingLanguage = "c"
	LanguageCPP        ProgrammingLanguage = "cpp"
	LanguageJava       ProgrammingLanguage = "java"
	LanguagePython     ProgrammingLanguage = "python"
	LanguagePython3    ProgrammingLanguage = "python3"
	LanguageJavaScript ProgrammingLanguage = "javascript"
	LanguageGo         ProgrammingLanguage = "go"
	LanguageRust       ProgrammingLanguage = "rust"
)

// JudgeResult 判题结果详情
type JudgeResult struct {
	TestCases []TestCaseResult `json:"test_cases"`
	Summary   JudgeSummary     `json:"summary"`
}

// TestCaseResult 测试用例结果
type TestCaseResult struct {
	ID           int              `json:"id"`
	Status       SubmissionStatus `json:"status"`
	ExecutionTime int             `json:"execution_time"` // 毫秒
	MemoryUsed   int             `json:"memory_used"`    // KB
	Input        string          `json:"input,omitempty"`
	Output       string          `json:"output,omitempty"`
	Expected     string          `json:"expected,omitempty"`
	ErrorMessage string          `json:"error_message,omitempty"`
}

// JudgeSummary 判题总结
type JudgeSummary struct {
	TotalTestCases  int `json:"total_test_cases"`
	PassedTestCases int `json:"passed_test_cases"`
	MaxExecutionTime int `json:"max_execution_time"` // 毫秒
	MaxMemoryUsed   int `json:"max_memory_used"`    // KB
}

// Submission 代码提交记录模型
type Submission struct {
	ID            uint                `gorm:"primary_key;auto_increment" json:"id"`
	UserID        uint                `gorm:"not null;index" json:"user_id"`
	QuestionID    uint                `gorm:"not null;index" json:"question_id"`
	Language      ProgrammingLanguage `gorm:"type:varchar(20);not null" json:"language" binding:"required"`
	Code          string              `gorm:"type:longtext;not null" json:"code" binding:"required"`
	Status        SubmissionStatus    `gorm:"type:enum('pending','judging','accepted','wrong_answer','time_limit_exceeded','memory_limit_exceeded','runtime_error','compile_error','system_error');default:'pending'" json:"status"`
	Score         int                 `gorm:"default:0" json:"score"`
	ExecutionTime *int                `json:"execution_time"` // 毫秒
	MemoryUsed    *int                `json:"memory_used"`    // KB
	ErrorMessage  *string             `gorm:"type:text" json:"error_message"`
	JudgeResult   *string             `gorm:"type:json" json:"-"` // 存储为JSON字符串
	IPAddress     *string             `gorm:"type:varchar(45)" json:"ip_address"`
	CreatedAt     time.Time           `json:"created_at"`

	// 关联关系
	User     User     `gorm:"foreignkey:UserID" json:"user,omitempty"`
	Question Question `gorm:"foreignkey:QuestionID" json:"question,omitempty"`
}

// TableName 设置表名
func (Submission) TableName() string {
	return "submissions"
}

// IsAccepted 判断是否通过
func (s *Submission) IsAccepted() bool {
	return s.Status == StatusAccepted
}

// IsPending 判断是否待判题
func (s *Submission) IsPending() bool {
	return s.Status == StatusPending || s.Status == StatusJudging
}

// GetJudgeResult 获取判题结果
func (s *Submission) GetJudgeResult() (*JudgeResult, error) {
	if s.JudgeResult == nil {
		return nil, nil
	}
	
	var result JudgeResult
	if err := json.Unmarshal([]byte(*s.JudgeResult), &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SetJudgeResult 设置判题结果
func (s *Submission) SetJudgeResult(result *JudgeResult) error {
	if result == nil {
		s.JudgeResult = nil
		return nil
	}
	
	data, err := json.Marshal(result)
	if err != nil {
		return err
	}
	
	resultStr := string(data)
	s.JudgeResult = &resultStr
	return nil
}

// GetStatusDisplayName 获取状态显示名称
func (s *Submission) GetStatusDisplayName() string {
	switch s.Status {
	case StatusPending:
		return "等待判题"
	case StatusJudging:
		return "判题中"
	case StatusAccepted:
		return "通过"
	case StatusWrongAnswer:
		return "答案错误"
	case StatusTimeLimitExceeded:
		return "超时"
	case StatusMemoryLimitExceeded:
		return "内存超限"
	case StatusRuntimeError:
		return "运行错误"
	case StatusCompileError:
		return "编译错误"
	case StatusSystemError:
		return "系统错误"
	default:
		return "未知状态"
	}
}

// GetLanguageDisplayName 获取编程语言显示名称
func (s *Submission) GetLanguageDisplayName() string {
	switch s.Language {
	case LanguageC:
		return "C"
	case LanguageCPP:
		return "C++"
	case LanguageJava:
		return "Java"
	case LanguagePython:
		return "Python 2"
	case LanguagePython3:
		return "Python 3"
	case LanguageJavaScript:
		return "JavaScript"
	case LanguageGo:
		return "Go"
	case LanguageRust:
		return "Rust"
	default:
		return string(s.Language)
	}
}

// BeforeCreate 创建前钩子
func (s *Submission) BeforeCreate(scope *gorm.Scope) error {
	// 可以在这里添加一些创建前的处理逻辑
	return nil
}

// AfterCreate 创建后钩子
func (s *Submission) AfterCreate(scope *gorm.Scope) error {
	// 创建提交后可以触发判题流程
	// 这里可以发送到判题队列或直接调用判题服务
	return nil
}