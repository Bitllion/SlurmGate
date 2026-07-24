package model

import "encoding/json"

type AuditLog struct {
	ID        uint64 `gorm:"primarykey;autoIncrement" json:"id"`
	UserID    uint64 `gorm:"index" json:"user_id"`
	Username  string `gorm:"type:varchar(32)" json:"username"`
	Action    string `gorm:"type:varchar(64);not null" json:"action"`
	Resource  string `gorm:"type:varchar(128)" json:"resource"`
	Detail    string `gorm:"type:json" json:"detail"`
	IPAddress string `gorm:"type:varchar(45)" json:"ip_address"`
	CreatedAt int64  `gorm:"autoCreateTime:milli" json:"created_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

func (a *AuditLog) SetDetail(v interface{}) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	a.Detail = string(data)
	return nil
}
