package db

import (
	"fmt"
	"log"
	"time"

	"slurm-web/server/internal/config"
	"slurm-web/server/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(cfg *config.DatabaseConfig) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, cfg.Charset)

	var err error
	logLevel := logger.Warn
	if cfg.Database == "slurm_web" {
		logLevel = logger.Info
	}
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)

	// Auto migrate
	if err := DB.AutoMigrate(
		&model.User{},
		&model.JobTemplate{},
		&model.AuditLog{},
		&model.ResourceHistory{},
		&model.TerminalConfig{},
	); err != nil {
		return fmt.Errorf("auto migrate failed: %w", err)
	}

	// Seed default admin
	if err := seedAdmin(); err != nil {
		log.Printf("Seed admin warning: %v", err)
	}

	return nil
}

func seedAdmin() error {
	var count int64
	DB.Model(&model.User{}).Where("role = ?", "admin").Count(&count)
	if count > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	admin := &model.User{
		Username:     "admin",
		Email:        "admin@slurm.local",
		PasswordHash: string(hash),
		Role:         "admin",
		Status:       "active",
		QuotaDiskMB:  10240,
		QuotaJobs:    100,
	}
	return DB.Create(admin).Error
}
