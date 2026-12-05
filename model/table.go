package model

import "time"

const (
	AccountTable          = "account"
	LoginLogTable         = "login_log"
	OperationLogTable     = "operation_log"
	SiteMessageTable      = "site_message"
	SiteMessageInboxTable = "site_message_inbox"
	SystemConfigTable     = "system_config"
	RbacRoleTable         = "role"
	RbacPageTable         = "page"
	RbacRolePageTable     = "role_page"
	RbacAccountRoleTable  = "account_role"
)

// 账号状态
const (
	AccountStatusEnable  = 1 // 启用
	AccountStatusDisable = 2 // 禁用
)

// 登录结果
const (
	LoginStatusSuccess = 1 // 成功
	LoginStatusFail    = 2 // 失败
)

// Account 账户（平台统一身份表， husky 工单系统的业务字段已并入）
type Account struct {
	Id int64 `gorm:"column:id;primaryKey;not null" json:"id" form:"id"`
	// UserName 账号姓名
	UserName string `gorm:"column:user_name;type:varchar(50);not null" json:"user_name" form:"user_name"`
	// Mobile 电话
	Mobile string `gorm:"column:mobile;type:varchar(50);unique_index:mobile;not null" json:"mobile" form:"mobile"`
	// AccountNumber 登录账号
	AccountNumber string `gorm:"column:account_number;type:varchar(50);unique_index:account_number;not null" json:"account_number" form:"account_number"`
	// Password 密码
	Password string `gorm:"column:password;type:varchar(50);not null" json:"password" form:"password"`
	// Email 邮箱（来自 husky 用户体系）
	Email string `gorm:"column:email;type:varchar(255);not null;default:''" json:"email" form:"email"`
	// Avatar 头像（来自 husky 用户体系）
	Avatar string `gorm:"column:avatar;type:varchar(500);not null;default:''" json:"avatar" form:"avatar"`
	// Department 部门（来自 husky 用户体系）
	Department string `gorm:"column:department;type:varchar(100);not null;default:''" json:"department" form:"department"`
	// Title 职位（来自 husky 用户体系）
	Title string `gorm:"column:title;type:varchar(100);not null;default:''" json:"title" form:"title"`
	// Skills 技能标签 JSON 数组，如 ["network","hardware"]（来自 husky 用户体系）
	Skills string `gorm:"column:skills;type:text" json:"skills" form:"skills"`
	// MaxLoad 最大并发处理工单数（来自 husky 用户体系）
	MaxLoad int `gorm:"column:max_load;type:int;not null;default:10" json:"max_load" form:"max_load"`
	// Status 账号状态 1启用 2禁用
	Status int `gorm:"column:status;type:smallint;not null;default:1" json:"status" form:"status"`
	// LastLoginAt 最后一次登录时间
	LastLoginAt *time.Time `gorm:"column:last_login_at" json:"last_login_at" form:"last_login_at"`
	// CreatedAt 创建时间（GORM 自动填充）
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" form:"created_at"`
	// UpdatedAt 更新时间（GORM 自动填充）
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updated_at" form:"updated_at"`
}

// LoginLog 登录日志
type LoginLog struct {
	Id            int64     `gorm:"column:id;primaryKey;not null" json:"id"`
	AccountId     int64     `gorm:"column:account_id;not null;default:0" json:"account_id"`
	AccountNumber string    `gorm:"column:account_number;type:varchar(50);not null;default:''" json:"account_number"`
	LoginIp       string    `gorm:"column:login_ip;type:varchar(64);not null;default:''" json:"login_ip"`
	UserAgent     string    `gorm:"column:user_agent;type:varchar(255);not null;default:''" json:"user_agent"`
	Status        int       `gorm:"column:status;type:smallint;not null;default:0" json:"status"` // 1成功 2失败
	Message       string    `gorm:"column:message;type:varchar(100);not null;default:''" json:"message"`
	CreatedAt     time.Time `gorm:"column:created_at" json:"created_at"`
}

// 操作日志模块
const (
	OpModuleRole     = 1 // 角色
	OpModuleRolePage = 2 // 角色页面权限
	OpModuleAccount  = 3 // 账号角色
	OpModulePage     = 4 // 页面资源
	OpModuleConfig   = 5 // 系统配置
)

// 操作类型
const (
	OpActionCreate = 1 // 新增
	OpActionUpdate = 2 // 修改
	OpActionDelete = 3 // 删除
	OpActionAssign = 4 // 分配/绑定
	OpActionRemove = 5 // 移除
)

// OperationLog RBAC 操作日志（角色变更、页面权限变更等）
type OperationLog struct {
	Id              int64     `gorm:"column:id;primaryKey;not null" json:"id"`
	Module          int       `gorm:"column:module;type:smallint;not null;default:0" json:"module"`
	Action          int       `gorm:"column:action;type:smallint;not null;default:0" json:"action"`
	TargetType      string    `gorm:"column:target_type;type:varchar(32);not null;default:''" json:"target_type"`
	TargetId        int64     `gorm:"column:target_id;not null;default:0" json:"target_id"`
	TargetName      string    `gorm:"column:target_name;type:varchar(100);not null;default:''" json:"target_name"`
	Content         string    `gorm:"column:content;type:varchar(500);not null;default:''" json:"content"`
	OperatorId      int64     `gorm:"column:operator_id;not null;default:0" json:"operator_id"`
	OperatorName    string    `gorm:"column:operator_name;type:varchar(50);not null;default:''" json:"operator_name"`
	OperatorAccount string    `gorm:"column:operator_account;type:varchar(50);not null;default:''" json:"operator_account"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
}

// Role 用户角色表
type Role struct {
	Id int64 `gorm:"column:id;primaryKey;not null" json:"id" form:"id"`
	// RoleName 角色名称
	RoleName string `gorm:"column:role_name;type:varchar(50);not null" json:"role_name" form:"role_name"`
	// CreatedAt 创建时间（GORM 自动填充）
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" form:"created_at"`
}

type AccountRole struct {
	Id        int64     `gorm:"column:id;primaryKey;not null" json:"id" form:"id"`
	AccountId int64     `gorm:"column:account_id;not null" json:"account_id" form:"account_id"`
	RoleId    int64     `gorm:"column:role_id;not null" json:"role_id" form:"role_id"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" form:"created_at"`
}

// RolePage 角色与页面/按钮关联
type RolePage struct {
	Id     int64 `gorm:"column:id;primaryKey;not null" json:"id" form:"id"`
	RoleId int64 `gorm:"column:role_id;not null" json:"role_id" form:"role_id"`
	PageId int64 `gorm:"column:page_id;not null" json:"page_id" form:"page_id"`
}

// 页面类型
const (
	PageTypeMenu   = 1 // 菜单
	PageTypeButton = 2 // 按钮
)

// 默认 CRUD 按钮编码
const (
	ButtonQuery  = "query"
	ButtonCreate = "create"
	ButtonUpdate = "update"
	ButtonDelete = "delete"
)

type Page struct {
	Id int64 `gorm:"column:id;primaryKey;not null" json:"id" form:"id"`
	// PageName 菜单/按钮名称
	PageName string `gorm:"column:page_name;type:varchar(50);not null" json:"page_name" form:"page_name"`
	// Icon 菜单图标（Element Plus Icons 组件名，如 Setting / User）
	Icon string `gorm:"column:icon;type:varchar(64);not null;default:''" json:"icon" form:"icon"`
	// Url 前端路由（菜单用）
	Url string `gorm:"column:url;type:varchar(255);not null" json:"url" form:"url"`
	// 父级id
	ParentId int64 `gorm:"column:parent_id;not null" json:"parent_id" form:"parent_id"`
	// 页面等级 1一级菜单 2二级菜单 3按钮
	PageLevel int `gorm:"column:page_level;type:int;not null" json:"page_level" form:"page_level"`
	// PageType 1菜单 2按钮
	PageType int `gorm:"column:page_type;type:smallint;not null;default:1" json:"page_type" form:"page_type"`
	// ButtonCode 按钮编码 query/create/update/delete
	ButtonCode string `gorm:"column:button_code;type:varchar(50);not null;default:''" json:"button_code" form:"button_code"`
	// ApiMethod 对应 HTTP 方法，按钮用
	ApiMethod string `gorm:"column:api_method;type:varchar(16);not null;default:''" json:"api_method" form:"api_method"`
	// ApiPath 对应 Gin FullPath，如 /api/admin/account/:id
	ApiPath string `gorm:"column:api_path;type:varchar(255);not null;default:''" json:"api_path" form:"api_path"`
	// Sort 展示排序，数字越大越靠前；同值按创建时间倒序
	Sort int `gorm:"column:sort;type:int;not null;default:0" json:"sort" form:"sort"`
	// CreatedAt 创建时间（GORM 自动填充）
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at" form:"created_at"`
	// ApiPrefix 创建二级菜单时传入，自动挂 CRUD 按钮；不入库
	ApiPrefix string `gorm:"-" json:"api_prefix,omitempty" form:"api_prefix"`
}
