package http

import (
	"rbac/model"
	"rbac/server/common"
	"rbac/service"

	"github.com/gin-gonic/gin"
)

// ConfigHandler 系统配置中心
type ConfigHandler struct {
	svc *service.Service
}

func NewConfigHandler(svc *service.Service) *ConfigHandler {
	return &ConfigHandler{svc: svc}
}

func (h *ConfigHandler) List(c *gin.Context) {
	req := model.SystemConfigQuery{}
	if err := c.ShouldBindQuery(&req); err != nil {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	data, err := h.svc.RbacService.GetSystemConfigList(c.Request.Context(), req)
	if err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, data)
}

func (h *ConfigHandler) GetByKey(c *gin.Context) {
	key := c.Param("key")
	if key == "" {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	data, err := h.svc.RbacService.GetSystemConfigByKey(c.Request.Context(), key)
	if err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, data)
}

func (h *ConfigHandler) Create(c *gin.Context) {
	ctx := common.WithOperator(c)
	req := &model.SystemConfigCreateReq{}
	if err := c.ShouldBindJSON(req); err != nil {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	if err := h.svc.RbacService.AddSystemConfig(ctx, req); err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, nil)
}

func (h *ConfigHandler) Update(c *gin.Context) {
	ctx := common.WithOperator(c)
	id := common.GetInt64(c, "id")
	if id <= 0 {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	req := &model.SystemConfigUpdateReq{}
	if err := c.ShouldBindJSON(req); err != nil {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	if err := h.svc.RbacService.ModifySystemConfig(ctx, id, req); err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, nil)
}

func (h *ConfigHandler) Delete(c *gin.Context) {
	ctx := common.WithOperator(c)
	id := common.GetInt64(c, "id")
	if id <= 0 {
		common.ResponseError(c, common.InvalidParam)
		return
	}
	if err := h.svc.RbacService.DeleteSystemConfig(ctx, id); err != nil {
		common.StandardOutput(c, err)
		return
	}
	common.ResponseSuccess(c, nil)
}
