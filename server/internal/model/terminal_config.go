package model

type TerminalConfig struct {
	BaseModel
	UserID   uint64 `gorm:"uniqueIndex;not null" json:"user_id"`
	Host     string `gorm:"type:varchar(255);default:127.0.0.1" json:"host"`
	Port     int    `gorm:"default:22" json:"port"`
	Username string `gorm:"type:varchar(64);default:root" json:"username"`
	Password string `gorm:"type:varchar(255)" json:"password,omitempty"` // AES encrypted in future; plain for now
}

func (TerminalConfig) TableName() string {
	return "terminal_configs"
}
