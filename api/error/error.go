package error

import (
	"fmt"
)

var (

	// ======================base code =========================//
	Success          = &AppError{Code: 0, Message: "success"}
	MissingParameter = &AppError{Code: 499, Message: "缺少参数"}
	InternalError    = &AppError{Code: 500, Message: "网络开小差了 请稍后重试"}

	// ======================base code =========================//

	// RBAC
	RbacAccountAlreadyExists = &AppError{Code: 600, Message: "账号已存在"}
	RbacRoleNotFound         = &AppError{Code: 601, Message: "角色不存在"}
	RbacInvalidPermission    = &AppError{Code: 602, Message: "权限无效"}
	RbacMobileExists         = &AppError{Code: 603, Message: "手机号已存在"}
	LoginPassWord            = &AppError{Code: 604, Message: "账号密码错误"}
	AccountDisabled          = &AppError{Code: 605, Message: "账号已禁用"}
	RbacRoleHasAccounts      = &AppError{Code: 606, Message: "该角色下仍有关联账号，无法删除"}
	ConfigKeyExists          = &AppError{Code: 607, Message: "配置键已存在"}
	ConfigNotFound           = &AppError{Code: 608, Message: "配置不存在"}
	CaptchaInvalid           = &AppError{Code: 609, Message: "验证码错误或已过期"}

	// SSO（husky 工单系统单点登录）
	SSOCodeInvalid = &AppError{Code: 620, Message: "登录凭证无效或已过期"}
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"error"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("code=%d, msg=%s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}
