## Introduction

gmetrics是对gin接入Prometheus的封装

默认记录gin http server的指标，支持传入自定义指标，自定义处理函数

## Default Metrics

| Name                    | Type      | **Labels**                | Exposed Information                                |
| ----------------------- | --------- | ------------------------- | -------------------------------------------------- |
| gin_request_uv          | Counter   | {"host"}                  | all the server received ip num                     |
| gin_request_total       | Counter   | {"uri", "method", "code"} | all the server received request num with every uri |
| gin_request_body_total  | Counter   | nil                       | the server received request body size, unit byte   |
| gin_response_body_total | Counter   | nil                       | the server send response body size, unit byte      |
| gin_request_duration    | Histogram | {"uri", "method"}         | the time server took to handle the request         |

## Usage

### 四种指标类型及对应操作

Counter：Inc、Add

Gauge：Inc、Add、Set

Histogram：Observe

Summary：Observe

### option

WithCloseDefault：关闭默认指标

WithExtraMetricHandle：扩展gin中间件自定义metrics处理

WithMetricPath： 定义metrics访问路径

WithReqDuration：定义gin_request_duration请求时间统计维度，[]float64{0.1, 0.5, 1, 5}

WithExcludeFn：过滤掉不需要的path

WithBloomFilter：自定义统计uv的BloomFilter，默认内存版，多实例可使用Redis版（需要注意清理），不统计传入nil

### 实例

中间件使用见 example 内

```go
import  "gitlab.carizon.work/software/see/infra/hermes/slardar/pkg/gmetrics"

......
got, err := gmetrics.NewMonitor("nameSpace", nil) // 初始化metrics
if err != nil {
	log.Fatal(err)
}
r := gin.Default()
err = got.Use(r) // 注册自定义metrics路由
if err != nil {
	log.Fatal(err)
}

groupgot, err := gmetrics.NewMonitor("nameSpace", nil) // 初始化metrics
g := r.Group("/g")
err = groupgot.UseGroup(g) // 注册自定义metrics路由
if err != nil {
	log.Fatal(err)
}
......
```



## Grafana

提供默认的图标供参考，可以修改配置导入使用。

### 接入参考：

替换**配置json中**的metrics名称，主要为**命名空间的替换**，如dap_gin_request_total --> {{yours namespace}}_gin_request_total，名字替换完成后，在grafana中导入配置，即可显示指标看板。

![image-20220523154004290](grafana/grafana-import.png)

参考的grafana图表，[Grafana configuration](grafana/gmetrics.json)。

![grafana1](grafana/grafana1.png)

![grafana2](grafana/grafana2.png)

![grafana3](grafana/grafana3.png)

![grafana4](grafana/grafana4.png)

## AlertManager

### 告警等级示例

- warning
- critical

### 告警规则示例

通用规则（对于默认指标的告警规则）

| 名称           | 等级     | 告警持续时间 | 统计时长 | 阈值 | 描述                         |
| -------------- | -------- | ------------ | -------- | ---- | ---------------------------- |
| dap-up         | critical | for 1m       | -        | -    | 服务是否启动                 |
| dap-qps        | warning  | for 1m       | 过去1m   | 500  | 服务QPS过高                  |
| dap-latency    | critical | for 30s      | 过去1m   | 3s   | 服务p99延迟过高              |
| dap-goroutione | warning  | for 30s      | -        | 500  | 服务协程数过高               |
| dap-http-code  | critical | for 1m       | 过去1m   | 10%  | 服务http返回状态码错误率过高 |

业务规则（根据业务自定义的指标的告警规则）

| 名称            | 等级     | 告警持续时间 | 统计时长 | 阈值 | 描述                         |
| --------------- | -------- | ------------ | -------- | ---- | ---------------------------- |
| dap-biz-code    | critical | for 1m       | 过去1m   | 10%  | 服务业务返回状态码错误率过高 |
| dap-mongo-error | critical | for 1m       | 过去1m   | 10%  | 服务操作mongo错误率过高      |
| ......          |          |              |          |      |                              |

### 接入参考：

告警**rule文件**中修改alert告警规则：

替换alert.**expr**中**指标名称**，如dap_gin_request_total --> {{yours namespace}}_gin_request_total；

修改group.**name**和alert.**team**名称，与运维确定告警所需要的label；

将告警规则文件和飞书群ID给到运维进行配置。

参考的告警规则，[Alert rule](alert/alert.rules)。

![alert1](alert/alert1.png)

![alert2](alert/alert2.png)

![alert3](alert/alert3.png)

