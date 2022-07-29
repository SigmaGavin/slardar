package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gitlab.hobot.cc/aidi/slardar/ctxkit"
)

type UserInfo struct {
	UID    int64  `json:"u_name"`
	UName  string `json:"u_id"`
	OUName string `json:"ou_name"`
	OUID   int64  `json:"ou_id"`
}

// GinUserAuth gin用户认证中间件，进行用户鉴权并将用户信息写入ctx
func GinUserAuth(skippedAuthURLs []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		ctx := c.Request.Context()
		//skip check token
		for _, authURL := range skippedAuthURLs {
			if strings.HasPrefix(path, authURL) {
				c.Next()
				return
			}
		}

		// get userid and username from header,
		uName := c.Request.Header.Get("X-Forwarded-User")
		if uName == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{"err_msg": "not login"})
			return
		}
		ctx = ctxkit.SetAccessUName(ctx, uName)

		uID := c.Request.Header.Get("X-Forwarded-Uid")
		if uID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{"err_msg": "not login"})
			return
		}
		uIDInt, errGetUID := strconv.Atoi(uID)
		if uIDInt == 0 || errGetUID != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{"err_msg": "not login"})
			return
		}
		ctx = ctxkit.SetAccessUID(ctx, int64(uIDInt))

		ouName := c.Request.Header.Get("X-Forwarded-Orga")
		ouID := c.Request.Header.Get("X-Forwarded-Orgaid")
		ouIDInt, _ := strconv.Atoi(ouID)
		userInfo := UserInfo{
			UID:    int64(uIDInt),
			UName:  uName,
			OUName: ouName,
			OUID:   int64(ouIDInt),
		}
		ctx = context.WithValue(ctx, ctxkit.AccessOUIDKey, ouIDInt)
		ctx = context.WithValue(ctx, ctxkit.AccessOUNameKey, ouName)
		c.Set("user", userInfo)

		ctx = context.WithValue(ctx, ctxkit.AccessIPKey, c.ClientIP())

		// 提取token
		token, _ := c.Cookie("user-token")
		ctx = ctxkit.SetToken(ctx, token)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}

}
