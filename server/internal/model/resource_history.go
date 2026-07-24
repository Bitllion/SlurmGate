package model

import "time"

type ResourceHistory struct {
	ID         uint64    `gorm:"primarykey;autoIncrement" json:"id"`
	MetricType string    `gorm:"type:varchar(32);not null" json:"metric_type"`
	Value      float64   `json:"value"`
	Total      float64   `json:"total"`
	NodeCount  int       `json:"node_count"`
	JobRunning int       `json:"job_running"`
	JobPending int       `json:"job_pending"`
	RecordedAt time.Time `gorm:"autoCreateTime" json:"recorded_at"`
}

func (ResourceHistory) TableName() string {
	return "resource_history"
}
