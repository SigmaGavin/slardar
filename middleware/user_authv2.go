package middleware

import (
	"context"
	"crypto/rsa"
	"errors"
	"net/http"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/secret"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/golang-jwt/jwt/v4/request"
)

const (

	// slardarTokenVersionV2 slardar默认的token版本
	slardarTokenVersionV2 = "v2" // 20230302
)

var (
	// TokenVersion token version
	TokenVersion = slardarTokenVersionV2
)

// UserInfoV2 token中存储的用户信息
type UserInfoV2 struct {
	UID      int64
	HashUID  int64
	UserName string
	Email    string
	Tenant   string // 公司域
	TenantID int    // 公司域id
	// Organization 租户name
	// Deprecated: Use Tenant instead.
	Organization string //公司域 @Deprecated use Tenant
	// OrganizationID 租户id
	// Deprecated: Use TenantID instead.
	OrganizationID int //公司域id @Deprecated use TenantID
	// Version token对应的version信息，不对外开放
	Version string
}

// CustomClaims jwt
type CustomClaims struct {
	*jwt.StandardClaims
	TokenType string
	UserInfoV2
}

// UserAuthV2 auth v2版本，基于JWT认证方式
// 参考: https://github.com/golang-jwt/jwt
// V2开始，所有的token都是在http header{ Authorization： Bearer ... }
// 注意：这里只是获取和解析token，并没有强制校验是否登录，如果业务方想要鉴权，可以使用gin group()分类请求，再针对需要登录的请求加LoginCheck()中间件
func UserAuthV2() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := request.AuthorizationHeaderExtractor.ExtractToken(c.Request)
		if err != nil && err != request.ErrNoTokenInRequest {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": err.Error()})
			return
		}

		ctx := c.Request.Context()
		if err != nil { // 兼容Cookie
			if ck, e := c.Request.Cookie(CookieTokenName); e == nil {
				token = ck.Value
				log.Get(ctx).Debugf("[auth][compatible] get token from cookie: %s - url: %s", CookieTokenName, c.Request.URL.Path) // 增加warning日志,推动原cookie 传递token方式调整
			}
		}

		if len(token) == 0 {
			return
		}

		// 解析token
		userinfo, err := parseTokenV2(ctx, token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": 11, "msg": err.Error()})
			return
		}

		ctx = ctxkit.SetAccessUName(ctx, userinfo.UserName)
		ctx = ctxkit.SetAccessUID(ctx, userinfo.UID)
		ctx = ctxkit.SetAccessHashUID(ctx, userinfo.HashUID)
		ctx = ctxkit.SetAccessTenantID(ctx, userinfo.TenantID)
		ctx = ctxkit.SetAccessTenantName(ctx, userinfo.Tenant)
		ctx = ctxkit.SetAccessOUID(ctx, userinfo.TenantID) // TODO 后续不再支持
		ctx = ctxkit.SetAccessOUName(ctx, userinfo.Tenant) // TODO 后续不再支持
		ctx = ctxkit.SetAccessIP(ctx, c.ClientIP())
		ctx = ctxkit.SetToken(ctx, token)
		c.Set("user", userinfo)

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// getVerifyKey 解析token的public key
func getVerifyKey() (key *rsa.PublicKey, err error) {
	publicKey := secret.GetString("slardar.token.key")
	if publicKey == "" {
		publicKey = `-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA4f5wg5l2hKsTeNem/V41
fGnJm6gOdrj8ym3rFkEU/wT8RDtnSgFEZOQpHEgQ7JL38xUfU0Y3g6aYw9QT0hJ7
mCpz9Er5qLaMXJwZxzHzAahlfA0icqabvJOMvQtzD6uQv6wPEyZtDTWiQi9AXwBp
HssPnpYGIn20ZZuNlX2BrClciHhCPUIIZOQn/MmqTD31jSyjoQoV7MhhMTATKJx2
XrHhR+1DcKJzQBSTAGnpYVaqpsARap+nwRipr3nUTuxyGohBTSmjJ2usSeQXHI3b
ODIRe1AuTyHceAbewn8b462yEWKARdpd9AjQW5SIVPfdsz5B6GlYQ5LdYKtznTuy
7wIDAQAB
-----END PUBLIC KEY-----`
	}

	key, err = jwt.ParseRSAPublicKeyFromPEM([]byte(publicKey))
	return
}

// parseTokenV2 解析token
func parseTokenV2(ctx context.Context, token string) (userinfo UserInfoV2, err error) {
	ti, err := jwt.ParseWithClaims(token, &CustomClaims{}, func(ti *jwt.Token) (interface{}, error) {
		return getVerifyKey()
	})
	if err != nil {
		return
	}

	claim, ok := ti.Claims.(*CustomClaims)
	if !ok {
		err = errors.New("cannot convert claim to CustomClaims")
		return
	}

	//验证token，如果token被修改过则为false
	if !ti.Valid && claim.UserName == "" {
		err = errors.New("token is invalid")
		return
	}

	// 对于Slardar版本慢与服务端，需要log提示
	if TokenVersion < claim.Version {
		log.Get(ctx).Warnf("[middleware][auth] server token is %s but client is: %s, please upgrade", claim.Version, TokenVersion)
	}

	// 兼容租户原命名
	if claim.TenantID == 0 {
		claim.TenantID = claim.OrganizationID
	}
	if claim.Tenant == "" {
		claim.Tenant = claim.Organization
	}

	userinfo.UID = claim.UID
	userinfo.HashUID = claim.HashUID
	userinfo.UserName = claim.UserName
	userinfo.TenantID = claim.TenantID
	userinfo.Tenant = claim.Tenant
	userinfo.OrganizationID = claim.TenantID
	userinfo.Organization = claim.Tenant

	return
}

// LoginCheck 登录校验，可以配合UserAuthV2()使用
func LoginCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		uid := ctxkit.GetAccessUID(ctx)
		if uid < 1 {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 1, "msg": "must login"})
			return
		}

		c.Next()
	}
}
