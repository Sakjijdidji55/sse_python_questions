package config

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置结构体
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Email    EmailConfig    `mapstructure:"email"`
	Upload   UploadConfig   `mapstructure:"upload"`
	System   SystemConfig   `mapstructure:"system"`
	CORS     CORSConfig     `mapstructure:"cors"`
	Log      LogConfig      `mapstructure:"log"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host    string `mapstructure:"host"`
	Port    string `mapstructure:"port"`
	Mode    string `mapstructure:"mode"`
	Timeout time.Duration
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Name     string `mapstructure:"name"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Charset  string `mapstructure:"charset"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret    string        `mapstructure:"secret"`
	ExpiresIn time.Duration `mapstructure:"expires_in"`
}

// EmailConfig 邮件配置
type EmailConfig struct {
	SMTPHost     string `mapstructure:"smtp_host"`
	SMTPPort     int    `mapstructure:"smtp_port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	FromEmail    string `mapstructure:"from_email"`
}

// UploadConfig 上传配置
type UploadConfig struct {
	Path              string   `mapstructure:"path"`
	MaxSize           string   `mapstructure:"max_size"`
	AllowedImageTypes []string `mapstructure:"allowed_image_types"`
}

// SystemConfig 系统配置
type SystemConfig struct {
	DefaultPageSize              int           `mapstructure:"default_page_size"`
	MaxPageSize                  int           `mapstructure:"max_page_size"`
	PasswordMinLength            int           `mapstructure:"password_min_length"`
	VerificationCodeExpires      time.Duration `mapstructure:"verification_code_expires"`
}

// CORSConfig 跨域配置
type CORSConfig struct {
	AllowOrigins []string `mapstructure:"allow_origins"`
	AllowMethods []string `mapstructure:"allow_methods"`
	AllowHeaders []string `mapstructure:"allow_headers"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level string `mapstructure:"level"`
	File  string `mapstructure:"file"`
}

var AppConfig *Config

// LoadConfig 加载配置
func LoadConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")
	viper.AddConfigPath(".")

	// 设置环境变量前缀
	viper.SetEnvPrefix("APP")
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	// 从环境变量读取配置
	bindEnvVars()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("No config file found, using defaults and environment variables")
		} else {
			return fmt.Errorf("error reading config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return fmt.Errorf("unable to decode into struct: %w", err)
	}

	// 解析持续时间字符串
	if err := parseDurations(&config); err != nil {
		return fmt.Errorf("error parsing durations: %w", err)
	}

	AppConfig = &config
	return nil
}

// setDefaults 设置默认配置值
func setDefaults() {
	// 服务器默认配置
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.mode", "debug")

	// 数据库默认配置
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "3306")
	viper.SetDefault("database.name", "sysu_question_platform")
	viper.SetDefault("database.user", "root")
	viper.SetDefault("database.charset", "utf8mb4")

	// Redis默认配置
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", "6379")
	viper.SetDefault("redis.db", 0)

	// JWT默认配置
	viper.SetDefault("jwt.expires_in", "7d")

	// 邮件默认配置
	viper.SetDefault("email.smtp_port", 587)

	// 上传默认配置
	viper.SetDefault("upload.path", "./uploads")
	viper.SetDefault("upload.max_size", "10MB")
	viper.SetDefault("upload.allowed_image_types", []string{"jpg", "jpeg", "png", "gif"})

	// 系统默认配置
	viper.SetDefault("system.default_page_size", 20)
	viper.SetDefault("system.max_page_size", 100)
	viper.SetDefault("system.password_min_length", 6)
	viper.SetDefault("system.verification_code_expires", "5m")

	// CORS默认配置
	viper.SetDefault("cors.allow_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allow_headers", []string{"Origin", "Content-Type", "Authorization"})

	// 日志默认配置
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.file", "logs/app.log")
}

// bindEnvVars 绑定环境变量
func bindEnvVars() {
	// 服务器配置
	viper.BindEnv("server.host", "SERVER_HOST")
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.mode", "GIN_MODE")

	// 数据库配置
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.name", "DB_NAME")
	viper.BindEnv("database.user", "DB_USER")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.charset", "DB_CHARSET")

	// Redis配置
	viper.BindEnv("redis.host", "REDIS_HOST")
	viper.BindEnv("redis.port", "REDIS_PORT")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("redis.db", "REDIS_DB")

	// JWT配置
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.expires_in", "JWT_EXPIRES_IN")

	// 邮件配置
	viper.BindEnv("email.smtp_host", "SMTP_HOST")
	viper.BindEnv("email.smtp_port", "SMTP_PORT")
	viper.BindEnv("email.username", "SMTP_USERNAME")
	viper.BindEnv("email.password", "SMTP_PASSWORD")
	viper.BindEnv("email.from_email", "FROM_EMAIL")

	// 上传配置
	viper.BindEnv("upload.path", "UPLOAD_PATH")
	viper.BindEnv("upload.max_size", "MAX_UPLOAD_SIZE")

	// 系统配置
	viper.BindEnv("system.default_page_size", "DEFAULT_PAGE_SIZE")
	viper.BindEnv("system.max_page_size", "MAX_PAGE_SIZE")
	viper.BindEnv("system.password_min_length", "PASSWORD_MIN_LENGTH")
	viper.BindEnv("system.verification_code_expires", "VERIFICATION_CODE_EXPIRES")

	// 日志配置
	viper.BindEnv("log.level", "LOG_LEVEL")
	viper.BindEnv("log.file", "LOG_FILE")
}

// parseDurations 解析持续时间配置
func parseDurations(config *Config) error {
	var err error

	// 解析JWT过期时间
	jwtExpiresStr := viper.GetString("jwt.expires_in")
	config.JWT.ExpiresIn, err = time.ParseDuration(jwtExpiresStr)
	if err != nil {
		return fmt.Errorf("invalid jwt.expires_in duration: %w", err)
	}

	// 解析验证码过期时间
	codeExpiresStr := viper.GetString("system.verification_code_expires")
	if codeExpiresStr != "" {
		config.System.VerificationCodeExpires, err = time.ParseDuration(codeExpiresStr)
		if err != nil {
			return fmt.Errorf("invalid system.verification_code_expires duration: %w", err)
		}
	} else {
		config.System.VerificationCodeExpires = 5 * time.Minute
	}

	// 设置服务器超时
	config.Server.Timeout = 30 * time.Second

	return nil
}

// GetDSN 获取数据库连接字符串
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=%s&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.Name, c.Charset)
}

// GetRedisAddr 获取Redis地址
func (c *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// GetServerAddr 获取服务器地址
func (c *ServerConfig) GetServerAddr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

// IsDevelopment 判断是否为开发环境
func (c *Config) IsDevelopment() bool {
	return c.Server.Mode == "debug"
}

// IsProduction 判断是否为生产环境
func (c *Config) IsProduction() bool {
	return c.Server.Mode == "release"
}

// CreateUploadDir 创建上传目录
func (c *UploadConfig) CreateUploadDir() error {
	if _, err := os.Stat(c.Path); os.IsNotExist(err) {
		if err := os.MkdirAll(c.Path, 0755); err != nil {
			return fmt.Errorf("failed to create upload directory: %w", err)
		}
	}
	return nil
}