package redis

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/go-redsync/redsync"
	"github.com/gomodule/redigo/redis"
	opentracing "github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"
	"golang.org/x/sync/singleflight"
)

// redis redigo库的封装
// 支持多个redis集群，根据name选取
// 所有redis操作需要传递ctx参数，支持超时控制?
// 支持opentracing
// 支持metrics上报prometheus
// TODO 支持 zset 操作

// Client redis client 封装
type Client struct {
	pool *redis.Pool
	name string
}

// Option 获取redis配置
type Option struct {
	Addr     string
	Password string
	DB       int32
	Mode     string
}

var clients = make(map[string]*Client, 16)
var lock = sync.RWMutex{}
var sf = singleflight.Group{}

var syncLock = sync.RWMutex{}
var syncs = make(map[string]*redsync.Redsync, 10)

// GetSync 获取分布式锁
// TODO: 这里维护了2个同样的连接池，需要合并一个
func GetSync(name string) (lock *redsync.Redsync) {
	syncLock.RLock()
	lock = syncs[name]
	syncLock.RUnlock()

	if lock != nil {
		return
	}

	opt := getOpt(name)
	v, _, _ := sf.Do("pool", func() (interface{}, error) {
		pool, err := newPool(opt)
		if err != nil {
			return nil, err
		}

		lock := redsync.New([]redsync.Pool{pool})
		syncs[name] = lock

		return lock, nil
	})

	return v.(*redsync.Redsync)
}

// getOpt 获取连接池参数
// 当redis QPS过高时，如果redis连接池设置的不合理则会出现
// "Cannot assign requested address" 错误
// 同时物理机的TIME_WAIT也会增加
// https://github.com/willdonggg/tech-blog/blob/master/Cannot%20assign%20requested%20address.md
func getOpt(name string) option {
	name = strings.ToLower(name)

	maxActive := nacos.GetInt32("redis." + name + ".max_active")
	if maxActive == 0 {
		maxActive = 1000
	}

	maxIdle := nacos.GetInt32("redis." + name + ".max_idle")
	if maxIdle == 0 {
		maxIdle = 1000
	}

	maxLifetime := nacos.GetInt32("redis." + name + ".max_lifetime")
	if maxLifetime == 0 {
		maxLifetime = 600
	}

	idleTimeout := nacos.GetInt32("redis." + name + ".idle_timeout")
	if idleTimeout == 0 {
		idleTimeout = 600
	}
	return option{
		addr:     nacos.GetString("redis." + name + ".addr"),
		password: nacos.GetString("redis." + name + ".password"),
		db:       nacos.GetInt32("redis." + name + ".db"),
		mode:     nacos.GetString("redis." + name + ".mode"),

		maxActive:   maxActive,                                // 连接池最大连接数  n * 实例数 <= 1w
		maxIdle:     maxIdle,                                  // 最大空闲连接数
		MaxLifetime: time.Duration(maxLifetime) * time.Second, // 连接存活最长时间
		IdleTimeout: time.Duration(idleTimeout) * time.Second, // 空闲连接存活时长
	}
}

// Get 获取指定
func Get(name string) (conn *Client) {
	lock.RLock()
	if conn, ok := clients[name]; ok {
		lock.RUnlock()
		return conn
	}
	lock.RUnlock()

	if conn != nil {
		return
	}

	opt := getOpt(name)
	// singleflight 提供了一个重复的函数调用抑制机制，并不能保证全局只调用一次
	v, _, _ := sf.Do("redis_pool"+name, func() (interface{}, error) {
		log.Get(context.TODO()).Debugf("[redis][pool] create: %s with sf", name)
		pool, err := newPool(opt)
		if err != nil {
			return nil, err
		}

		c := &Client{
			pool: pool,
			name: name,
		}

		lock.Lock()
		defer lock.Unlock()
		clients[name] = c
		registerStats(name, c)

		return c, nil
	})

	return v.(*Client)
}

// IsCacheMiss 判断是否存在该缓存
func IsCacheMiss(err error) bool {
	return err == redis.ErrNil
}

// Get 查询单个缓存
func (c *Client) Get(ctx context.Context, key string) (value string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Get")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] Get %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Get").Observe(duration.Seconds())
	}()

	value, err = redis.String(conn.Do("GET", key))
	return
}

// Set 设置单个缓存
func (c *Client) Set(ctx context.Context, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Set")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] Set %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Set").Observe(duration.Seconds())
	}()

	_, err = redis.String(conn.Do("SET", key, value))
	return
}

// SetPx 设置缓存和时间，毫秒
// SET ... PX 设置键的过期时间为 millisecond 毫秒
// SET ... EX 设置键的过期时间为 second 秒
func (c *Client) SetPx(ctx context.Context, key string, value string, expire int32) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetPx")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SetPx %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Set").Observe(duration.Seconds())
	}()

	_, err = redis.String(conn.Do("SET", key, value, "PX", expire))
	return
}

// SetNx 如果key不存在，则将value写入, 同时设置key的超时时间(毫秒)
// 返回是否写入成功
func (c *Client) SetNx(ctx context.Context, key string, value string, expire int32) (success bool, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SetNx")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SetNx %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Set").Observe(duration.Seconds())
	}()

	_, err = redis.String(conn.Do("SET", key, value, "PX", expire, "NX"))
	if err == nil {
		success = true
	}

	if err == redis.ErrNil {
		// 已存在，写入失败，success默认值是false
		err = nil
	}

	return
}

// Mset 批量设置缓存
func (c *Client) MSet(ctx context.Context, data map[string]string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "MSet")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)

	log.Get(ctx).Infof("[Redis:%s] MSet %v", c.name, data)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "MSet").Observe(duration.Seconds())
	}()

	args := make([]interface{}, 0, len(data)*2)
	for k, v := range data {
		args = append(args, k, v)
	}

	_, err = conn.Do("MSET", args...)
	return
}

// Mget 批量获取缓存
func (c *Client) MGet(ctx context.Context, keys []string) (data []string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "MGet")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)

	log.Get(ctx).Infof("[Redis:%s] MGet %s", c.name, strings.Join(keys, " "))

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "MGet").Observe(duration.Seconds())
	}()

	args := make([]interface{}, 0, len(keys))
	for _, k := range keys {
		args = append(args, k)
	}

	data, err = redis.Strings(conn.Do("MGET", args...))
	return

}

// Del 删除指定key
func (c *Client) Del(ctx context.Context, keys ...string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Del")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", strings.Join(keys, " "))

	log.Get(ctx).Infof("[Redis:%s] Del %s", c.name, strings.Join(keys, " "))

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Del").Observe(duration.Seconds())
	}()

	args := make([]interface{}, 0, len(keys))
	for _, v := range keys {
		args = append(args, v)
	}

	_, err = conn.Do("DEL", args...)
	return
}

// HSet 设置 hash set 中的 kv
func (c *Client) HSet(ctx context.Context, hashKey, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "HSet")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", hashKey)

	log.Get(ctx).Infof("[Redis:%s] HSet %s:%s", c.name, hashKey, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "HSet").Observe(duration.Seconds())
	}()

	_, err = conn.Do("HSET", hashKey, key, value)
	return
}

// HGet 获取 hash set 中指定的 key
func (c *Client) HGet(ctx context.Context, hashKey, key string) (value string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "HGet")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", hashKey)

	log.Get(ctx).Infof("[Redis:%s] HGet %s:%s", c.name, hashKey, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "HGet").Observe(duration.Seconds())
	}()

	value, err = redis.String(conn.Do("HGET", hashKey, key))
	return
}

// HDel 删除 hash set 中指定的 key
func (c *Client) HDel(ctx context.Context, hashKey, key string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "HDel")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", hashKey)

	log.Get(ctx).Infof("[Redis:%s] HDel %s:%s", c.name, hashKey, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "HDel").Observe(duration.Seconds())
	}()

	_, err = conn.Do("HDEL", hashKey, key)
	return
}

// HGetAll 获取 hash set 中所有的 kv
func (c *Client) HGetAll(ctx context.Context, hashKey string) (list map[string]string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "HGetAll")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", hashKey)

	log.Get(ctx).Infof("[Redis:%s] HGetAll %s", c.name, hashKey)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "HGetAll").Observe(duration.Seconds())
	}()

	list, err = redis.StringMap(conn.Do("HGETALL", hashKey))
	return
}

// HIncrBy hash set 增加 key 指定的哈希集中指定字段的数值
func (c *Client) HIncrBy(ctx context.Context, hashKey, key string, value int64) (result int64, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "HIncrBy")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", hashKey)

	log.Get(ctx).Infof("[Redis:%s] HIncrBy %s:%s", c.name, hashKey, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "HIncrBy").Observe(duration.Seconds())
	}()

	result, err = redis.Int64(conn.Do("HINCRBY", hashKey, key, value))
	return
}

// SAdd 为集合增加一个元素
func (c *Client) SAdd(ctx context.Context, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SAdd")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SAdd %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "SAdd").Observe(duration.Seconds())
	}()

	_, err = conn.Do("SAdd", key, value)
	return
}

// SRem 从集合中删除一个元素
func (c *Client) SRem(ctx context.Context, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SRem")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SRem %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "SRem").Observe(duration.Seconds())
	}()

	_, err = conn.Do("SRem", key, value)
	return
}

// SIsMember 查询元素是否是集合的成员
func (c *Client) SIsMember(ctx context.Context, key, value string) (isMember int, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SIsMember")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SIsMember %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "SIsMember").Observe(duration.Seconds())
	}()

	isMember, err = redis.Int(conn.Do("SIsMember", key, value))
	return
}

// SMembers 获取集合中的所有的成员
func (c *Client) SMembers(ctx context.Context, key string) (list []string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "SMembers")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] SMembers %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "SMembers").Observe(duration.Seconds())
	}()

	list, err = redis.Strings(conn.Do("SMembers", key))
	return
}

// LPUSH 从左边向列表中PUSH值
func (c *Client) LPUSH(ctx context.Context, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "LPUSH")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] LPUSH %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "LPUSH").Observe(duration.Seconds())
	}()

	_, err = conn.Do("LPUSH", key, value)
	return
}

// RPUSH 从右边向列表中PUSH值
func (c *Client) RPUSH(ctx context.Context, key, value string) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "RPUSH")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] RPUSH %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "RPUSH").Observe(duration.Seconds())
	}()

	_, err = conn.Do("RPUSH", key, value)
	return
}

// LPOP 从最左边移除值 并返回
func (c *Client) LPOP(ctx context.Context, key string) (value string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "LPOP")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] LPOP %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "LPOP").Observe(duration.Seconds())
	}()

	value, err = redis.String(conn.Do("LPOP", key))
	return
}

// RPOP 从最右边移除值 并返回
func (c *Client) RPOP(ctx context.Context, key string) (value string, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "RPOP")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] RPOP %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "RPOP").Observe(duration.Seconds())
	}()

	value, err = redis.String(conn.Do("RPOP", key))
	return
}

// Llen 获取列表长度
func (c *Client) Llen(ctx context.Context, key string) (value int, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "LLEN")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] LLEN %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "LLEN").Observe(duration.Seconds())
	}()

	value, err = redis.Int(conn.Do("LLEN", key))
	return
}

// Expire 设置过期时间，单位：秒
func (c *Client) Expire(ctx context.Context, key string, ttl int32) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Expire")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] Expire %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Expire").Observe(duration.Seconds())
	}()

	_, err = conn.Do("EXPIRE", key, ttl)
	return
}

// TTL 获取ttl
func (c *Client) TTL(ctx context.Context, key string) (ttl int, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "TTL")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] TTL %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "TTL").Observe(duration.Seconds())
	}()

	ttl, err = redis.Int(conn.Do("TTL", key))
	return
}

// Eval 运行脚本
func (c *Client) Eval(ctx context.Context, script string, keys []string, argvs ...interface{}) (reply interface{}, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Eval")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.script", script)

	log.Get(ctx).Infof("[Redis:%s] TTL %s", c.name, script)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Eval").Observe(duration.Seconds())
	}()

	keysAndArgs := make([]interface{}, 0, len(keys)+len(argvs))
	for _, key := range keys {
		keysAndArgs = append(keysAndArgs, key)
	}
	keysAndArgs = append(keysAndArgs, argvs...)

	// https://www.ucloud.cn/yun/37122.html
	eval := redis.NewScript(len(keys), script)
	reply, err = eval.Do(conn, keysAndArgs...) // eval 返回值有多种
	return
}

// Incr 对指定的key增加一个数值
func (c *Client) Incr(ctx context.Context, key string, value int64) (result int64, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Incr")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] incr %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Incr").Observe(duration.Seconds())
	}()

	result, err = redis.Int64(conn.Do("INCRBY", key, value))
	return
}

// Decr 对指定的key减去一个数值
func (c *Client) Decr(ctx context.Context, key string, value int64) (result int64, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Decr")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", key)

	log.Get(ctx).Infof("[Redis:%s] decr %s", c.name, key)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Decr").Observe(duration.Seconds())
	}()

	result, err = redis.Int64(conn.Do("DECRBY", key, value))
	return
}

// EvalInt64 解析eval返回值
func EvalInt64(reply interface{}, err error) (int64, error) {
	return redis.Int64(reply, err)
}

// Exists 指定的key是否存在
func (c *Client) Exists(ctx context.Context, keys ...string) (result bool, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Exists")
	defer span.Finish()
	span.SetTag(string(ext.Component), "redis")
	span.SetTag(string(ext.DBInstance), c.name)
	span.SetTag("redis.key", keys)

	log.Get(ctx).Infof("[Redis:%s] exists %s", c.name, keys)

	start := time.Now()
	conn := c.pool.Get()
	defer func() {
		conn.Close()

		duration := time.Since(start)
		redisDurations.WithLabelValues(c.name, "Exists").Observe(duration.Seconds())
	}()

	args := make([]interface{}, 0, len(keys))
	for _, v := range keys {
		args = append(args, v)
	}

	result, err = redis.Bool(conn.Do("EXISTS", args...))
	return
}
