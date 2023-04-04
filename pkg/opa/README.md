# 基于`OPA`(open-policy-agent)权限策略控制

### 策略控制
使用文档参考: `https://horizonrobotics.feishu.cn/wiki/wikcnT1ZP0VuS5yhdcITDgcVSig`

### 使用方式
```go
func main() {
    // 先初始化env.nacos...等
    env.Init()
    log.Init()
    nacos.Init()

    // 初始化opa客户端
    // WithXXX()函数是可选的
    client, err := opa.NewClient(env.ServiceName,
        WithDebug(true),
        WithLongPollTimeoutSeconds(10),
        WithOpaURL(opaURLOfDev),  // 当私有化部署时，可以直接从环境变量SLARDAR.OPA.URL中获取
        WithMinDelaySeconds(10),
        WithMaxDelaySeconds(20),
    )
    if err != nil {
    	// TODO
    }
    defer client.Stop()
    
    // 再初始化其他...
}

// 业务函数
func Do() {
    input := opa.InputResource{
	    Action: "BUCKET_FILE_READ",
	    Project: "RDS20230101",
	    ResID: "auto_tmp",
	    Type: "bucket",
	    Attrs: map[string]string{},
    }
    
    allowed, err := opa.Decision(ctx, input)
    if err != nil {
        return
    }
    
    if !allowed {
        // TODO	
    }
}
```
