package http

import (
	error2 "rbac/api/error"
	"rbac/server/common"
	"rbac/service"

	"github.com/gin-gonic/gin"
)

// SSOHandler 与 husky 工单系统单点登录
type SSOHandler struct {
	svc *service.Service
}

func NewSSOHandler(svc *service.Service) *SSOHandler {
	return &SSOHandler{svc: svc}
}

// Issue 为当前登录用户签发一次性入场券
// 挂在 admin 组：能通过 JWT + 权限中间件的人才能拿 code
func (h *SSOHandler) Issue(c *gin.Context) {
	uid := common.GetUid(c)
	code, err := h.svc.SSOService.IssueCode(c.Request.Context(), uid)
	if err != nil {
		common.ResponseError(c, error2.InternalError)
		return
	}
	common.ResponseSuccess(c, gin.H{"code": code, "expire_in": 60})
}

// Redeem 核销入场券换取身份
// 不挂 JWT，仅限 husky 服务端凭 X-Internal-Key 内部调用
func (h *SSOHandler) Redeem(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Code == "" {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	id, err := h.svc.SSOService.Redeem(c.Request.Context(), req.Code)
	if err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, id)
}
