/*
Package env 提供AIDI PDT后端服务的基础配置

包括服务的名称、运行环境、加载的配置文件路径、JAEGER配置

*/
package env

import (
	"log"
	"os"
	"strconv"
	"sync"
)

type RunMode int64

// 各类运行环境定义以及获取服务名称、运行环境的环境变量定义
const (
	LocalMode    RunMode = iota // 本地环境
	DevMode                     // 开发环境
	TestMode                    // 测试环境
	PreMode                     // 预发布环境
	ProdMode                    // 线上环境
	SaasTestMode                // 公有云测试环境
	SaasProdMode                // 公有云线上环境

	EnvAppName      = "APP_NAME"
	EnvRunMode      = "AITC_MODE"
	EnvConfPath     = "CONF_PATH"
	EnvTraceAgent   = "JAEGER_TRACE_AGENT"
	EnvTraceSampler = "JAEGER_TRACE_SAMPLER"
	EnvClusterName  = "CLUSTER_NAME"
)

var runModeMap = map[string]RunMode{
	"local":     LocalMode,
	"dev":       DevMode,
	"test":      TestMode,
	"uat":       TestMode,
	"pre":       PreMode,
	"online":    ProdMode,
	"prod":      ProdMode,
	"saas-test": SaasTestMode,
	"saas-prod": SaasProdMode,
}

// runModelString mode->env
var runModelString = map[RunMode]string{
	LocalMode:    "local",
	DevMode:      "dev",
	TestMode:     "test",
	PreMode:      "pre",
	ProdMode:     "prod",
	SaasTestMode: "saas-test",
	SaasProdMode: "saas-prod",
}

var (
	// ServiceName 服务的名称，全PDT唯一,对应环境变量APP_NAME
	ServiceName string
	// ServiceMode 服务的运行环境，包括本地、开发、测试、预生产、生产环境, 同时区别是否为公有云环境，对应环境变量AITC_MODE
	ServiceMode RunMode
	// ConfPath 服务的配置文件存放路径
	ConfPath string
	// JaegerTraceAgent JAEGER服务地址
	JaegerTraceAgent string
	// JaegerTraceSampler JAEGER采样频率
	JaegerTraceSampler float64
	// ClusterName 服务所在的集群信息
	ClusterName string
)

var once = &sync.Once{}

// Init 从环境变量中获取服务的基础配置信息
// TODO: 从配置中心获取服务配置
func Init() {
	once.Do(func() {
		getDefaultConfFromEnv()
	})
}

func getDefaultConfFromEnv() {
	ServiceName = os.Getenv(EnvAppName)
	if ServiceName == "" {
		log.Fatal("empty app name")
	}
	runEnv := os.Getenv(EnvRunMode)
	if runEnv == "" {
		log.Fatal("empty run mode")
	}
	runMode, ok := runModeMap[runEnv]
	if !ok {
		log.Fatal("invalid run mode")
	}
	ServiceMode = runMode
	ConfPath = os.Getenv(EnvConfPath)
	if ConfPath == "" {
		confPath, err := os.Getwd()
		if err != nil {
			log.Fatal("conf path is empty")
		}
		ConfPath = confPath
	}
	JaegerTraceAgent = os.Getenv(EnvTraceAgent)
	JaegerTraceSampler = 0.0
	if sampler := os.Getenv(EnvTraceSampler); sampler != "" {
		samplerVal, err := strconv.ParseFloat(sampler, 64)
		if err == nil {
			JaegerTraceSampler = samplerVal
		}
	}
	clusterName := os.Getenv(EnvClusterName)
	if clusterName == "" {
		log.Println("env CLUSTER_NAME is empty, use default idc")
		clusterName = "idc"
	}
	ClusterName = clusterName

}

// GetDeployEnv 获取机器的环境
func GetDeployEnv(mode RunMode) string {
	return runModelString[mode]
}
