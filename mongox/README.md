# `mongox`

`mongox`是在[`golang-mongo-driver`](go.mongodb.org/mongo-driver/mongo)基础上封装的一套`api`以适应业务，实现以下目标
* 支持多`mongo`实例
* 记录`mongo`增删改查操作的日志和`cost`耗时
* 上报`opentracing`追踪数据
* 汇总`prometheus`监控指标(TODO: 添加连接池`metrics`)

### 使用前需知:
1. 本`api`没有提供创建文档，索引等`DDL`命令，所有数据库变更请和`DBA`沟通之后，由`DBA`/运维操作
2. `mongo`提供了非常灵活的数据结构(表格式)，因此给代码可读性和可预测性变差，因此不推荐在`mongo`同一个字段存储不同类型

## 使用示例
0. 配置
```toml
# mongodb://[username:password@]host1[:port1][,...hostN[:portN]][/[defaultauthdb][?options]]
MONGO_TEST_DSN = "mongodb://admin:123456@127.0.0.1:27015,127.0.0.1:27016,127.0.0.1:27017/model_dev"
MONGO_TEST_DB = "model_dev"
```

1. 创建`collection`
略

2. 代码
```golang
type Demo struct {
	ID         primitive.ObjectID `json:"-" bson:"-"`
	Name       string             `json:"name" bson:"name"`
	Age        int32              `json:"age" bson:"age"`
	CreateTime time.Time          `json:"create_time" bson:"create_time"`
}


func AddDemo(ctx context.Context, d Demo) (id ObjectID, err error) {
    conn := Get(ctx, "test") // test对应配置中的字段
    result, err := conn.Collection("a").InsertOne(ctx, d) // 集合a需要先手动创建好
    if err != nil {
    	return
    }
    
    objID = result.InsertedID.(primitive.ObjectID)
    id = ObjectID(objID)
    return
}

func DeleteByName(ctx context.Context, name string) (err error) {
    conn := Get(ctx, "test") 
    result, err := conn.Collection("a").DeleteOne(ctx, map[string]interface{}{"name": name})
    if err != nil {
    	return
    }
    
    // fmt.Println(result.DeletedCount)
}
```
更多示例可以参考[test case](./mongo_test.go)
