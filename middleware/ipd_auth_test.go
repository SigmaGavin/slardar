package middleware

import (
	"testing"

	"github.com/gin-gonic/gin"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"
)

func TestIPDAuth(t *testing.T) {
	router := gin.Default()
	router.Use(UserAuthV2())
	router.Use(IPDAuth())
	router.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "hello world:" + ctxkit.GetAccessUName(c.Request.Context()),
		})
	})
	router.Run("127.0.0.1:8080")
}
