package common

import (
	"crypto/subtle"

	error2 "rbac/api/error"
	"rbac/conf"

	"github.com/gin-gonic/gin"
)

// InternalAuthMiddleware 服务间内部调用鉴权
// 校验请求头 X-Internal-Key 与配置的 server.internal_key 一致（常数时间比较）
func InternalAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := c.GetHeader("X-Internal-Key")
		expected := conf.ConfGlobal.Server.InternalKey
		if expected == "" || subtle.ConstantTimeCompare([]byte(key), []byte(expected)) != 1 {
			ResponseError(c, error2.RbacInvalidPermission)
			c.Abort()
			return
		}
		c.Next()
	}
}
