# `Nacos`配置中心

## 接入手册

### 1. 在配置中心创建配置文件 
开发环境: `http://nacos.aidi-dev.hobot.cc/nacos/#/`

测试环境: `http://nacos.aidi-test.hobot.cc/nacos/#/`

线上环境: `http://nacos.aidi.hobot.cc/nacos/#/`

### 2. 代码中使用
```go
// 程序启动时
import (
    "gitlab.hobot.cc/aidi/slardar/env"
    "gitlab.hobot.cc/aidi/slardar/log"
    "gitlab.hobot.cc/aidi/slardar/nacos"
)

// 注意，需要先配置环境变量
// AITC_MODE: dev/uat/prod
// APP_NAME: local.app/aidi.model.a/aidi.data.b
env.Init()
log.Init()

namespace := "model"       // 对应配置中心的namespace
confName := "aidi.olympus" // 对应配置中心的配置名
group := "DEFAULT_GROUP"   // 配置中心的
filename := "config"       // 同步到本地的配置文件名
conf := struct{}{}         // 程序中的配置映射对象，非yaml格式，可以传nil
nacos.Init(namespace, group, confName, filename, &conf)

// 后续读取配置
// conf.ThisIsA
// nacos.GetString("FIELD_NAME")
```

### 3. `SDK`特性
1. 会自动从配置中心同步配置到本地，支持热更新

2. 可以通过环境变量配置`nacos`地址，也可以通过环境变量`CONF_PATH`存放本地配置文件

3. 配置兼容环境变量，前提是配置字段要大写。