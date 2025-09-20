package database

import (
	"fmt"
	"log"
	"time"

	"github.com/jinzhu/gorm"
	_ "github.com/go-sql-driver/mysql"
	"sysu-question-platform/internal/config"
	"sysu-question-platform/internal/model"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() error {
	var err error
	
	cfg := config.AppConfig.Database
	dsn := cfg.GetDSN()
	
	DB, err = gorm.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// 设置连接池参数
	DB.DB().SetMaxIdleConns(10)           // 设置空闲连接池中连接的最大数量
	DB.DB().SetMaxOpenConns(100)          // 设置打开数据库连接的最大数量
	DB.DB().SetConnMaxLifetime(time.Hour) // 设置连接可复用的最大时间

	// 启用日志
	if config.AppConfig.IsDevelopment() {
		DB.LogMode(true)
	}

	// 自动迁移数据库结构
	if err := autoMigrate(); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database connected successfully")
	return nil
}

// autoMigrate 自动迁移数据库表结构
func autoMigrate() error {
	return DB.AutoMigrate(
		&model.User{},
		&model.Tag{},
		&model.Question{},
		&model.QuestionTag{},
		&model.Submission{},
		&model.UserQuestionStatus{},
		&model.UserFavorite{},
		&model.Contest{},
		&model.ContestQuestion{},
		&model.ContestParticipant{},
		&model.UserStats{},
		&model.SystemConfig{},
		&model.UserSession{},
		&model.EmailVerification{},
	).Error
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}

// Transaction 执行事务
func Transaction(fn func(*gorm.DB) error) error {
	tx := DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}