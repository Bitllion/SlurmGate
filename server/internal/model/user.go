package model

import "time"

type User struct {
	BaseModel
	Username       string `gorm:"type:varchar(32);uniqueIndex;not null" json:"username"`
	Email          string `gorm:"type:varchar(128);uniqueIndex;not null" json:"email"`
	PasswordHash   string `gorm:"type:varchar(255);not null" json:"-"`
	Role           string `gorm:"type:varchar(32);default:user" json:"role"`
	Status         string `gorm:"type:varchar(16);default:pending" json:"status"`
	SSHPublicKey   string `gorm:"type:text" json:"ssh_public_key"`
	QuotaDiskMB    int    `gorm:"default:1024" json:"quota_disk_mb"`
	QuotaJobs      int    `gorm:"default:10" json:"quota_jobs"`
	LoginFailCount int    `gorm:"default:0" json:"-"`
	LockUntil      *int64 `gorm:"default:null" json:"-"`
	LastLoginAt    *time.Time `json:"last_login_at"`
}

func (User) TableName() string {
	return "users"
}
