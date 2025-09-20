package model

import (
	"time"
)

// SystemConfig 系统配置模型
type SystemConfig struct {
	Key         string    `gorm:"primary_key;type:varchar(100)" json:"key"`
	Value       string    `gorm:"type:text;not null" json:"value"`
	Description *string   `gorm:"type:varchar(255)" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName 设置表名
func (SystemConfig) TableName() string {
	return "system_configs"
}

// 系统配置键常量
const (
	ConfigSiteName                  = "site_name"
	ConfigSiteDescription           = "site_description"
	ConfigDefaultTimeLimit          = "default_time_limit"
	ConfigDefaultMemoryLimit        = "default_memory_limit"
	ConfigMaxCodeLength             = "max_code_length"
	ConfigSupportedLanguages        = "supported_languages"
	ConfigEmailVerificationExpires  = "email_verification_expires"
	ConfigSessionExpires            = "session_expires"
	ConfigMaxSubmissionsPerMinute   = "max_submissions_per_minute"
	ConfigAllowRegistration         = "allow_registration"
	ConfigRequireEmailVerification  = "require_email_verification"
	ConfigMaintenanceMode           = "maintenance_mode"
	ConfigMaintenanceMessage        = "maintenance_message"
)

// 默认系统配置
var DefaultSystemConfigs = map[string]string{
	ConfigSiteName:                  "中山大学刷题平台",
	ConfigSiteDescription:           "提升编程能力，从刷题开始",
	ConfigDefaultTimeLimit:          "1000",
	ConfigDefaultMemoryLimit:        "256",
	ConfigMaxCodeLength:             "65535",
	ConfigSupportedLanguages:        `["cpp", "java", "python", "javascript", "go"]`,
	ConfigEmailVerificationExpires:  "300",
	ConfigSessionExpires:            "604800",
	ConfigMaxSubmissionsPerMinute:   "10",
	ConfigAllowRegistration:         "true",
	ConfigRequireEmailVerification:  "true",
	ConfigMaintenanceMode:           "false",
	ConfigMaintenanceMessage:        "系统维护中，请稍后再试",
}