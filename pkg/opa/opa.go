package opa

/**
参考:
	https://www.openpolicyagent.org/docs/latest/integration/#integrating-with-the-go-sdk
	https://pkg.go.dev/github.com/open-policy-agent/opa/rego
	https://github.com/open-policy-agent/example-api-authz-go
*/

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"gitlab.hobot.cc/aidi/slardar/ctxkit"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/nacos"

	"github.com/open-policy-agent/opa/logging"
	"github.com/open-policy-agent/opa/sdk"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"golang.org/x/sync/singleflight"
	"gopkg.in/yaml.v2"
)

const (
	defaultLongPollTimeout = 60
	defaultMinDelaySeconds = 10
	defaultMaxDelaySeconds = 20

	opaURLOfDev      = "http://aidi-dev.hobot.cc/api/auth/v1/open/bundle"
	opaURLOfTest     = "http://aidi-test.hobot.cc/api/auth/v1/open/bundle"
	opaURLOfProd     = "http://aidi.hobot.cc/api/auth/v1/open/bundle"
	opaURLOfSaasTest = "http://aidi-test.horizon.ai/api/auth/v1/open/bundle"
	opaURLOfSaasProd = "http://aidi.horizon.ai/api/auth/v1/open/bundle"
)

var (
	sfg singleflight.Group
	rwl sync.RWMutex

	client    *Client
	opaURLMap = map[env.RunMode]string{
		env.DevMode:      opaURLOfDev,
		env.TestMode:     opaURLOfTest,
		env.PreMode:      opaURLOfProd,
		env.ProdMode:     opaURLOfProd,
		env.SaasTestMode: opaURLOfSaasTest,
		env.SaasProdMode: opaURLOfSaasProd,
	}
)

type Client struct {
	opa *sdk.OPA // opa 客户端
	opt *options
}

// Option is the options for Client
type Option func(*options)

type options struct {
	url                       string // 请求策略文件的url
	longPollingTimeoutSeconds int
	minDelaySeconds           int
	maxDelaySeconds           int
	debug                     bool   // 是否开启debug模式，默认不开启，可以设置环境或者显示指定
	name                      string // 记录app id，方便打印log
}

// WithOpaURL set the default url
func WithOpaURL(url string) Option {
	return func(o *options) {
		o.url = url
	}
}

// WithDebug 显示开启debug模式
func WithDebug(debug bool) Option {
	return func(o *options) {
		o.debug = debug
	}
}

// WithLongPollTimeoutSeconds 指定timeout
func WithLongPollTimeoutSeconds(timeout int) Option {
	return func(o *options) {
		o.longPollingTimeoutSeconds = timeout
	}
}

func WithMinDelaySeconds(second int) Option {
	return func(o *options) {
		o.minDelaySeconds = second
	}
}

func WithMaxDelaySeconds(second int) Option {
	return func(o *options) {
		o.maxDelaySeconds = second
	}
}

// NewClient 创建opa客户端和初始化
func NewClient(name string, opts ...Option) (cli *Client, err error) {
	rwl.RLock()
	if client != nil {
		rwl.RUnlock()
		return client, nil
	}
	rwl.RUnlock()

	v, err, _ := sfg.Do(name, func() (interface{}, error) {
		opt := &options{
			name:                      name,
			longPollingTimeoutSeconds: defaultLongPollTimeout,
			minDelaySeconds:           defaultMinDelaySeconds,
			maxDelaySeconds:           defaultMaxDelaySeconds,
			url:                       opaURLMap[env.ServiceMode],
		}

		// 可以兼容环境变量 SLARDAR.OPA.DEBUG
		if nacos.Get("SLARDAR.OPA.DEBUG") == "on" {
			opt.debug = true
		}

		// 兼容环境变量，方便私有化部署
		if nacos.GetString("SLARDAR.OPA.URL") != "" {
			opt.url = nacos.GetString("SLARDAR.OPA.URL")
		}

		for _, option := range opts {
			option(opt)
		}

		cli = &Client{opt: opt}
		err = cli.initOpaClient(context.TODO())

		rwl.Lock()
		defer rwl.Unlock()
		client = cli

		return cli, err
	})
	if err != nil {
		return
	}

	return v.(*Client), nil
}

type serviceInfo struct {
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type config struct {
	Services []serviceInfo `yaml:"services"`
	Bundles  struct {
		Authz struct {
			Service  string `yaml:"service"`
			Resource string `yaml:"resource"`
			Persist  bool   `yaml:"persist"`
			Polling  struct {
				LongPollingTimeoutSeconds int `yaml:"long_polling_timeout_seconds"`
				MinDelaySeconds           int `yaml:"min_delay_seconds"`
				MaxDelaySeconds           int `yaml:"max_delay_seconds"`
			} `yaml:"polling"`
		} `yaml:"authz"`
	} `yaml:"bundles"`
	DecisionLogs struct {
		Console bool `yaml:"console"`
	} `yaml:"decision_logs"`
}

// initOpaClient 初始化策略配置
func (cli *Client) initOpaClient(ctx context.Context) (err error) {
	data := config{
		Services: []serviceInfo{{Name: cli.opt.name, URL: cli.opt.url}},
		Bundles: struct {
			Authz struct {
				Service  string `yaml:"service"`
				Resource string `yaml:"resource"`
				Persist  bool   `yaml:"persist"`
				Polling  struct {
					LongPollingTimeoutSeconds int `yaml:"long_polling_timeout_seconds"`
					MinDelaySeconds           int `yaml:"min_delay_seconds"`
					MaxDelaySeconds           int `yaml:"max_delay_seconds"`
				} `yaml:"polling"`
			} `yaml:"authz"`
		}{
			Authz: struct {
				Service  string `yaml:"service"`
				Resource string `yaml:"resource"`
				Persist  bool   `yaml:"persist"`
				Polling  struct {
					LongPollingTimeoutSeconds int `yaml:"long_polling_timeout_seconds"`
					MinDelaySeconds           int `yaml:"min_delay_seconds"`
					MaxDelaySeconds           int `yaml:"max_delay_seconds"`
				} `yaml:"polling"`
			}{
				Service:  cli.opt.name,
				Resource: "bundle.tar.gz",
				Persist:  false,
				Polling: struct {
					LongPollingTimeoutSeconds int `yaml:"long_polling_timeout_seconds"`
					MinDelaySeconds           int `yaml:"min_delay_seconds"`
					MaxDelaySeconds           int `yaml:"max_delay_seconds"`
				}{
					LongPollingTimeoutSeconds: cli.opt.longPollingTimeoutSeconds,
					MinDelaySeconds:           cli.opt.minDelaySeconds,
					MaxDelaySeconds:           cli.opt.maxDelaySeconds,
				},
			},
		},
		//DecisionLogs: struct {
		//	Console bool `yaml:"console"`
		//}{Console: true},
	}

	conf, err := yaml.Marshal(data)
	if err != nil {
		return
	}

	opa, err := sdk.New(ctx, sdk.Options{
		Config: bytes.NewReader(conf),
		Logger: logging.New(),
	})
	if err != nil {
		return
	}

	cli.opa = opa
	return
}

func (cli *Client) Stop() {
	if cli.opa == nil {
		return
	}

	cli.opa.Stop(context.TODO())
}

type InputInfo struct {
	Resource InputResource `json:"resource"`
	Request  InputRequest  `json:"request"`
}

func (i InputInfo) String() string {
	return fmt.Sprintf("action: %s, project: %s, res_id: %s, type: %s attrs: %+v",
		i.Resource.Action, i.Resource.Project, i.Resource.ResID, i.Resource.Type, i.Resource.Attrs)
}

type InputResource struct {
	Action  string            `json:"action"`
	Attrs   map[string]string `json:"attrs"`
	Project string            `json:"project"`
	ResID   string            `json:"res_id"`
	Type    string            `json:"type"`
}

type InputRequest struct {
	HTTP struct {
		Headers map[string]string `json:"headers"`
	} `json:"http"`
}

// Decision 判断是否对某个资源有权限
func Decision(ctx context.Context, resource InputResource) (result bool, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Decision")
	defer span.Finish()
	span.SetTag(string(ext.Component), "opa")
	span.SetTag("resource_id", resource.ResID)
	span.SetTag("type", resource.Type)
	span.SetTag("action", resource.Action)
	span.SetTag("project", resource.Project)

	input := InputInfo{
		Resource: resource,
		Request: InputRequest{
			HTTP: struct {
				Headers map[string]string `json:"headers"`
			}{Headers: map[string]string{
				"authorization": "Bearer " + ctxkit.GetToken(ctx),
			}},
		},
	}
	if client.opt.debug {
		log.Get(ctx).Debugf("[opa][decision] input: %s", input.String())
	}

	if client == nil {
		err = errors.New("opa/decision err: client is nil")
		return
	}

	// 构建request
	inputData, err := json.Marshal(input)
	if err != nil {
		err = errors.New("opa/decision err when json.Marshal and msg: " + err.Error())
		return
	}
	var tmp interface{}
	err = json.Unmarshal(inputData, &tmp)
	if err != nil {
		err = errors.New("opa/decision err when json.Unmarshal and msg: " + err.Error())
		return
	}

	data, err := client.opa.Decision(ctx, sdk.DecisionOptions{
		Now:   time.Now(),
		Path:  "/rbac/response",
		Input: tmp,
	})
	if err != nil {
		err = errors.New("opa/decision Decision(): " + err.Error())
		return
	}

	// 401: token 检查失败 403 权限校验未通过
	decision, ok := data.Result.(map[string]interface{})
	if !ok {
		err = errors.New("opa/decision result assert failed, result not rego.ResultSet")
		return
	}

	check, ok := decision["http_status"].(int)
	if ok && check == 401 {
		err = errors.New("token is invalid")
		return
	}

	allowed, ok := decision["allowed"].(bool)
	if !ok {
		err = errors.New("opa/decision allowed assert failed, allowed not bool")
		return
	}

	result = allowed
	if client.opt.debug {
		log.Get(ctx).Debugf("[opa][decision] result: %v", result)
	}

	return
}
