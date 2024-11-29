package middleware

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"gitlab.hobot.cc/aidi/slardar/ctxkit"
	"gitlab.hobot.cc/aidi/slardar/env"
)

type IPDUIDCheckResult struct {
	Code int        `json:"code"`
	Msg  string     `json:"msg"`
	Data IPDUIDData `json:"data"`
}

type IPDUIDData struct {
	Result bool `json:"result"`
}

var (
	UIDIPDCheckURL = "/api/auth/v2/user/internal/in/project"
	Client         = resty.New().SetTimeout(time.Second * 1)
)

// IPDAuth 判断用户请求的项目资源是否有权限访问
func IPDAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		ipdID := c.Request.Header.Get("X-IPD-ID")
		uName := ctxkit.GetAccessUName(c.Request.Context())
		if ipdID == "" || uName == "" {
			c.Next()
			return
		}
		endPoint := Scheme + "://" + SCMap[env.ServiceMode]
		bodyParams := map[string]string{
			"username":   uName,
			"project_no": ipdID,
		}
		response, err := Client.R().
			SetHeader("Authorization", "Bearer "+ctxkit.GetToken(c.Request.Context())).
			SetHeader("Content-Type", "application/json").
			SetBody(bodyParams).Post(endPoint + UIDIPDCheckURL)
		if err != nil || response.StatusCode() != 200 {
			c.Next()
			return
		}
		result := IPDUIDCheckResult{}
		err = json.Unmarshal(response.Body(), &result)
		if err != nil {
			c.Next()
			return
		}
		if !result.Data.Result {
			c.AbortWithStatusJSON(http.StatusForbidden, "no permission to access this project")
			return
		}
		c.Next()
	}
}
