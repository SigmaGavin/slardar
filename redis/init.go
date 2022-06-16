package redis

import (
	"strings"
	"time"

	"github.com/FZambia/sentinel"
	redisx "github.com/gomodule/redigo/redis"
	"github.com/opencensus-integrations/redigo/redis"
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

type Pool struct {
	pool *redis.Pool
}

func (p Pool) Get() redisx.Conn {
	return redisx.Conn(p.pool.Get())
}

// newPool 创建redis连接池
func newPool(opt option) (p *Pool, err error) {
	pool := &redis.Pool{
		MaxActive:       int(opt.maxActive),
		MaxIdle:         int(opt.maxIdle),
		MaxConnLifetime: opt.MaxLifetime,
		IdleTimeout:     opt.IdleTimeout,
		Dial:            func() (redis.Conn, error) { return dial(opt) },
		TestOnBorrow: func(c redis.Conn, t time.Time) error {
			_, err := c.Do("PING")
			return err
		},
	}

	p = &Pool{pool: pool}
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
			Dial: func(addr string) (redisx.Conn, error) {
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
