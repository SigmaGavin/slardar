# Redis

1. 现状
   
   当前IDC集群中(开发/测试/线上)都是部署哨兵模式，但是公有云环境是主备模式，为了兼容2套环境，需要对`redis api`进行改造。


2. 设计目标
* 兼容主备/哨兵模式
* 支持多集群
* 支持ctx参数
* 支持链路追踪
* 支持日志打印行为
* 支持metrics(https://github.com/gomodule/redigo/issues/367)

3. 示例

    redis主备模式集群配置
    ```yaml
    redis.default.addr: "127.0.0.1:6379"
    redis.default.password: ""
    redis.default.db: 0
    redis.default.mode: "master" # 默认是哨兵模式，主备模式需要配置master
    ```

    redis使用
    ```golang
    import "gitlab.carizon.work/software/see/infra/hermes/slardar/redis"

    ctx := context.TODO()
    key := ""

    conn := redis.Get("default")
    value, err := conn.Get(ctx, key)
    if err != nil {
	        return
    }
    ```
   
    redis哨兵模式集群配置
    ```yaml
    redis.idc.addr: "10.19.22.20:26379,10.19.22.21:26379,10.19.22.22:26379"
    redis.idc.password: "oBzMhkl6w2Df1WFbssWq"
    redis.idc.db: 1
    redis.idc.mode: "" // 空串或者不配置该参数都是表示哨兵模式
    ```

   redis使用
    ```golang
    import "gitlab.carizon.work/software/see/infra/hermes/slardar/redis"

    ctx := context.TODO()
    key := ""
    value := ""

    conn := redis.Get("idc")
    err := conn.Set(ctx, key, value)
    if err != nil {
	        return
    }
    ```
   
4. QA
   1. Q: 为什么使用`redigo`库?
      A: 因为支持连接池
      
   2. Q: 为什么放在`utils`包下?
      A: 因为`redis`功能和业务无关，不应该放到业务包中，也方便其他app引用
  
   3. Q: `test case`如何跑起来?
      A: 首先设置环境变量"CONF_PATH"，在goland中可以直接run
      