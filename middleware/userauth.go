package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-resty/resty/v2"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/ctxkit"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

const (
	HobotSessionKey = "hsess"              // oauth session key name(cookie name)
	HobotCtxUser    = "Hobot-User"         // middleware user info
	CookieTokenName = "user-token"         // oauth Deprecated cookie token
	HeaderTokenNew  = "X-Forwarded-Token"  // oauth token
	HeaderToken     = "X-Forwarded-User"   // oauth token, Deprecated for uname
	HeaderUName     = "X-Forwarded-Uname"  // oauth header uname
	HeaderUID       = "X-Forwarded-Uid"    // oauth header uid
	HeaderDomain    = "X-Forwarded-Orga"   // oauth header domain
	HeaderDomainID  = "X-Forwarded-Orgaid" // oauth header domain id
	HeaderHost      = "X-Forwarded-Host"   // oauth header host
	SessionURIName  = "uri-session"        //oauth cookie username
	CookieDeviceID  = "device-id"          //oauth cookie uniq id for device
)

var (
	Scheme         = "http"
	DevDomain      = "aidi-dev.hobot.cc"
	TestDomain     = "aidi-test.hobot.cc"
	ProdDomain     = "aidi.hobot.cc"
	SaasTestDomain = "aidi-test.hobot.ai"
	SaasProdDomain = "aidi.horizon.ai"
	SCMap          = map[env.RunMode]string{
		env.DevMode:      DevDomain,
		env.TestMode:     TestDomain,
		env.ProdMode:     ProdDomain,
		env.SaasTestMode: SaasTestDomain,
		env.SaasProdMode: SaasProdDomain,
	}
)

// UserAuthSvc userauth identify service
type UserAuthSvc struct {
	Endpoint        string        //auth identify base domain
	Request         *http.Request //current request
	skippedAuthURLs []string      //skip auth urls prefix
}

// UserInfo user basic info
type UserInfo struct {
	UID    int64  `json:"u_id"`
	UName  string `json:"u_name"`
	OUID   int64  `json:"ou_id"`
	OUName string `json:"ou_name"`
	Token  string `json:"token"`
}

// SetDomain set req base domain
func (us *UserAuthSvc) SetEndpoint(domain string) {
	us.Endpoint = domain
}

// GetEndpoint try get base domain from env and config and http request
func (us *UserAuthSvc) GetEndpoint() string {
	if us.Endpoint != "" {
		return us.Endpoint
	}
	env.Init()
	if baseDomainTmp, ok := SCMap[env.ServiceMode]; ok {
		us.Endpoint = Scheme + "://" + baseDomainTmp
	}
	return us.Endpoint
}

// SetToken set req header token
func (us *UserAuthSvc) SetToken(token string) {
	if us.Request == nil {
		us.Request = &http.Request{}
	}
	if us.Request.Header == nil {
		us.Request.Header = http.Header{}
	}
	us.Request.Header.Add(HeaderTokenNew, token)
}

// GetUserToken get user token from cookie > header
func (us *UserAuthSvc) GetUserToken() string {
	r := us.Request
	userToken := r.Header.Get(HeaderTokenNew)
	if userToken == "" {
		// CookieTokenName(user-token)
		if ck, e := r.Cookie(CookieTokenName); e == nil {
			userToken = ck.Value
			// 增加warning日志,推动原cookie 传递token方式调整
			log.Get(r.Context()).Warningf("Req_Deprecated_userauth_method")
			log.Get(r.Context()).Debugf("get token from cookie: %s - %s", CookieTokenName, userToken)
		}
	}
	if userToken == "" {
		userToken = r.Header.Get(HeaderToken)
		if userToken != "" {
			log.Get(r.Context()).Debugf("get token from header: %s - %s", HeaderToken, userToken)
		}
	} else {
		log.Get(r.Context()).Debugf("get token from header: %s - %s", HeaderTokenNew, userToken)
	}
	// 从header HobotToken(X-Forwarded-User)取token,原先既可以放用户名(<50)也可以放用户token(>50),排除掉用户名的情况
	if userToken != "" {
		if len(userToken) < 50 {
			// 增加warning日志,推动原header X-Forwarded-User 明文传递uname调整
			if time.Now().Unix()%10 == 0 {
				log.Get(r.Context()).Warning("Req_Deprecated_userauth_method_fromcookie", r)
			}
			userToken = ""
		}
	}
	return userToken
}

// GetSessKey get session key from cookie
func (us *UserAuthSvc) GetSessKey() (sesskey string) {
	r := us.Request
	if sessKey, ce := r.Cookie(HobotSessionKey); ce == nil {
		sesskey = sessKey.Value
	}
	return
}

// ParseToken parse token from {userauth}/api/oauth/oauth_login
// req {basedomain}/api/oauth/oauth_login to parse token
func (us *UserAuthSvc) ParseToken() (user *UserInfo, err error) {
	r := us.Request
	endPoint := us.Endpoint
	userToken := us.GetUserToken()
	req := resty.New().R()
	authURI := ""
	if endPoint == "" {
		endPoint = us.GetEndpoint()
	}
	if endPoint == "" {
		return nil, errors.New("userauth endPoint is empty")
	}
	authURI = fmt.Sprintf("%s/api/oauth_login", endPoint)
	if userToken == "" {
		sessKey := us.GetSessKey()
		if sessKey == "" {
			return nil, errors.New("get token info err")
		}
		urlInfo, err := url.Parse(authURI)
		if err != nil {
			return nil, fmt.Errorf("parse token url err:" + err.Error())
		}
		hc := &http.Cookie{
			Name:     HobotSessionKey,
			Value:    sessKey,
			MaxAge:   864000,
			Path:     "/",
			Domain:   urlInfo.Host,
			Secure:   false,
			HttpOnly: true,
		}
		req.SetCookie(hc)
	} else {
		req.SetHeader(HeaderTokenNew, userToken)
	}
	resp, err := req.Get(authURI)
	if err != nil {
		return nil, errors.New("parse token err:" + err.Error())
	}
	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("parse token resp no ok, code:%d, body:%s", resp.StatusCode(), string(resp.Body()))
	}
	uidStr := resp.Header().Get(HeaderUID)
	uid, _ := strconv.ParseInt(uidStr, 10, 64)
	ouidStr := resp.Header().Get(HeaderDomainID)
	ouid, _ := strconv.Atoi(ouidStr)
	user = &UserInfo{
		UName:  resp.Header().Get(HeaderUName),
		UID:    uid,
		OUName: resp.Header().Get(HeaderDomain),
		OUID:   int64(ouid),
		Token:  resp.Header().Get(HeaderTokenNew),
	}
	r.Header.Set(HeaderTokenNew, resp.Header().Get(HeaderTokenNew))
	r.Header.Set(HeaderUID, resp.Header().Get(HeaderUID))
	r.Header.Set(HeaderUName, resp.Header().Get(HeaderUName))
	r.Header.Set(HeaderDomainID, resp.Header().Get(HeaderDomainID))
	r.Header.Set(HeaderDomain, resp.Header().Get(HeaderDomain))
	return user, nil
}

// GinIdentify parse user info by token and save to gin context
// if you are not use gin, you can implement a self method by use UserAuthSvc.ParseToken
func GinIdentify(skippedAuthURLs []string, baseDomain string) gin.HandlerFunc {
	return func(c *gin.Context) {
		us := &UserAuthSvc{Request: c.Request}
		if strings.HasPrefix(baseDomain, "http") {
			us.SetEndpoint(baseDomain)
		} else if baseDomain != "" {
			us.SetEndpoint(Scheme + "://" + baseDomain)
		}
		userInfo, err := us.ParseToken()
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, map[string]interface{}{"err_msg": "token parse err:" + err.Error()})
			return
		}
		// for slardar/log
		reqCtx := c.Request.Context()
		reqCtx = ctxkit.SetAccessUID(reqCtx, userInfo.UID)
		reqCtx = ctxkit.SetAccessUName(reqCtx, userInfo.UName)
		reqCtx = ctxkit.SetAccessOUName(reqCtx, userInfo.OUName)
		reqCtx = ctxkit.SetAccessOUID(reqCtx, int(userInfo.OUID))
		c.Request = c.Request.WithContext(reqCtx)
		// for gin.Context
		c.Set(HobotCtxUser, userInfo)
		c.Next()
	}
}

// GinUserInfo get user info from gin context
func GinUserInfo(c *gin.Context) *UserInfo {
	if v, e := c.Get(HobotCtxUser); e {
		return v.(*UserInfo)
	}
	return &UserInfo{}
}

// GinUserAuth gin用户认证中间件，进行用户鉴权并将用户信息写入ctx
// Deprecated: use GinIdentify instead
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
