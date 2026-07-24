package model

type JobTemplate struct {
	BaseModel
	UserID        uint64 `gorm:"not null;index" json:"user_id"`
	Name          string `gorm:"type:varchar(128);not null" json:"name"`
	Description   string `gorm:"type:text" json:"description"`
	PartitionName string `gorm:"type:varchar(64)" json:"partition_name"`
	Nodes         int    `gorm:"default:1" json:"nodes"`
	CPU           int    `gorm:"default:1" json:"cpu"`
	MemoryMB      int    `gorm:"default:1024" json:"memory_mb"`
	GPU           int    `gorm:"default:0" json:"gpu"`
	Walltime      string `gorm:"type:varchar(16)" json:"walltime"`
	ScriptContent string `gorm:"type:text" json:"script_content"`
}

func (JobTemplate) TableName() string {
	return "job_templates"
}
