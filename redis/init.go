package redis

import (
	"strings"
	"time"

	"github.com/FZambia/sentinel"
	"github.com/gomodule/redigo/redis"
)

const (
	// ModelOfMaster 主从模式，默认是哨兵模式，需要配置/环境变量: olympus.redis.${name}.mode: "master"
	ModelOfMaster = "master"
)

// option 连接参数
type option struct {
	addr     string
	password string
	db       int32
	mode     string

	maxActive   int32
	maxIdle     int32
	MaxLifetime time.Duration
	IdleTimeout time.Duration
}

// newPool 创建redis连接池
func newPool(opt option) (pool *redis.Pool, err error) {
	pool = &redis.Pool{
		MaxActive:       int(opt.maxActive),
		MaxIdle:         int(opt.maxIdle),
		MaxConnLifetime: opt.MaxLifetime,
		IdleTimeout:     opt.IdleTimeout,
		// 在创建连接池的时候，需要把结构Pool中的Wait设置为true，表示等待 Wait
		// 默认为false，为false时，表示如果连接池使用完，不需要等待连接释放，直接返回“redigo: connection pool exhausted”错误，
		// Wait 为true时，如果连接池使用完，需要等待归还连接池，返回可用的连接对象。
		// redis连接池默认连接数为200，QPS远远大于200且没有设置wait=True时，会出现"redigo: connection pool exhausted"错误
		// doc: https://vearne.cc/archives/545
		Wait: true,
		Dial: func() (redis.Conn, error) { return dial(opt) },
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			return err
		},
	}
	return
}

// dial redis连接，支持主从模式和哨兵模式
func dial(opt option) (conn redis.Conn, err error) {
	if opt.mode == ModelOfMaster {
		params := []redis.DialOption{redis.DialDatabase(int(opt.db))}
		if opt.password != "" {
			params = append(params, redis.DialPassword(opt.password))
		}

		conn, err = redis.Dial("tcp", opt.addr, params...)
		return
	} else {
		// 参考: https://github.com/FZambia/sentinel/blob/master/sentinel.go#L23
		sntnl := &sentinel.Sentinel{
			Addrs:      strings.Split(opt.addr, ","),
			MasterName: "mymaster",
			Dial: func(addr string) (redis.Conn, error) {
				timeout := 500 * time.Millisecond
				opt := []redis.DialOption{
					redis.DialConnectTimeout(timeout),
					redis.DialReadTimeout(timeout),
					redis.DialWriteTimeout(timeout),
				}
				c, err := redis.Dial("tcp", addr, opt...)
				if err != nil {
					return nil, err
				}

				return c, nil
			},
		}

		masterAddr, err := sntnl.MasterAddr()
		if err != nil {
			return conn, err
		}

		params := []redis.DialOption{redis.DialDatabase(int(opt.db))}
		if opt.password != "" {
			params = append(params, redis.DialPassword(opt.password))
		}

		// 参考: https://github.com/FZambia/sentinel/blob/master/sentinel.go#L35
		conn, err = redis.Dial("tcp", masterAddr, params...)
		return conn, err
	}
}
