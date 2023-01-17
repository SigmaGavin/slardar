package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
)

// 将gin Context中 用户set的内容都copy到 Context中, 以便在aidi-gin中使用
func TransGinSet() gin.HandlerFunc {
	return func(c *gin.Context) {
		for k, v := range c.Keys {
			tmp := c.Request.Context()
			c.Request = c.Request.WithContext(context.WithValue(tmp, k, v))
		}

		c.Next()
	}
}
