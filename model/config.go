package model

import "time"

// SystemConfig 系统配置（key-value）
type SystemConfig struct {
	Id             int64     `gorm:"column:id;primaryKey;not null" json:"id"`
	ConfigKey      string    `gorm:"column:config_key;type:varchar(100);unique_index:uk_config_key;not null;default:''" json:"config_key"`
	ConfigValue    string    `gorm:"column:config_value;type:text;not null" json:"config_value"`
	Remark         string    `gorm:"column:remark;type:varchar(255);not null;default:''" json:"remark"`
	UpdaterId      int64     `gorm:"column:updater_id;not null;default:0" json:"updater_id"`
	UpdaterName    string    `gorm:"column:updater_name;type:varchar(50);not null;default:''" json:"updater_name"`
	UpdaterAccount string    `gorm:"column:updater_account;type:varchar(50);not null;default:''" json:"updater_account"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
}

// SystemConfigQuery 配置列表查询
type SystemConfigQuery struct {
	Paging
	ConfigKey string `json:"config_key" form:"config_key"` // 模糊
	Remark    string `json:"remark" form:"remark"`         // 模糊
}

// SystemConfigCreateReq 新增
type SystemConfigCreateReq struct {
	ConfigKey   string `json:"config_key" binding:"required"`
	ConfigValue string `json:"config_value"`
	Remark      string `json:"remark"`
}

// SystemConfigUpdateReq 修改（key 不可改）
type SystemConfigUpdateReq struct {
	ConfigValue string `json:"config_value"`
	Remark      string `json:"remark"`
}
