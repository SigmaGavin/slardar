# `Secret`基础设施密钥管理

## 更新日志

`v0.4.2`
* 首次添加

`v0.4.7`
* 增加多个Get类型的接口

## 接入手册

### 1. 代码中使用

由于当前版本中，密钥信息维护在nacos里，请确保应用已经对接过nacos

```go
// 程序启动时
import (
    "gitlab.carizon.work/software/see/infra/hermes/slardar/secret"
)

// 这里的key请找DBA进行分配，申请流程参见 https://horizonrobotics.feishu.cn/wiki/wikcnmasLIzcnLUDttV9Tt8DqEc#Fug8dU00Mo4u2IxqbvwcEd2rnbb
secret.Init()
mysqlAddrs := secret.GetString("infra.config.mysql.AAI.uni_api")

```