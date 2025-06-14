package xsync

import (
	"context"
	"fmt"
	"time"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/redis"

	"github.com/pkg/errors"
)

// Quick Start
// import "gitlab.carizon.work/software/see/infra/hermes/slardar/pkg/xsync"
//
// async := xsync.New(需要锁定的键值)
// // async.SetExp(锁超时时间,单位为秒，默认1s)
//
// err = async.Run(ctx, func(ctx context.Context) error {
//    需要串行执行的内容
// })
//
// // if err != nil && !IsMissingLockErr(err) {
// //   出现的其他错误
// // }
// // if IsMissingLockErr(err) {
// //   说明并发时未获得锁
// // }

// ErrMissingLock 未获得锁
var ErrMissingLock = errors.Errorf("missing lock")

// 判断是否是未获得锁的错误
func IsMissingLockErr(err error) bool {
	return err == ErrMissingLock
}

// Async 分布式锁
type Async struct {
	key           string        // 业务锁的键值
	exp           int32         // 锁的超时时间(秒)
	retryCnt      int32         // 未获得锁的重试次数 // 注意业务接口总超时时间
	retryInterval time.Duration // 未获得锁的重试间隔(毫秒) // 注意业务接口总超时时间
	name          string        // redis集群， 参考gitlab.carizon.work/software/see/infra/hermes/slardar/redis的使用方式
}

// New 构建一个 Asyc 对象
// 默认超时时间1s
// 默认不重试
func New(name string, key string) *Async {
	a := new(Async)
	a.key = key
	a.exp = 1
	a.name = name
	return a
}

// SetExp 设置超时时间(秒)
// exp 默认为1
// exp >= 1
func (async *Async) SetExp(exp time.Duration) error {
	if exp.Seconds() < 1 {
		return errors.Errorf("exp must > 0")
	}

	async.exp = int32(exp.Seconds())

	return nil
}

// SetRetry 设置同一个协程中未获得锁的情况下的重试次数，及等待间隔
// 默认不重试
// 次数cnt 和 间隔interval 必须>=0
// 原则上非特殊情况不鼓励重试
func (async *Async) SetRetry(cnt int32, interval time.Duration) error {
	if cnt < 0 {
		return errors.Errorf("cnt must >= 0")
	}
	if interval < 0 {
		return errors.Errorf("interval must >= 0")
	}

	async.retryCnt = cnt
	async.retryInterval = interval

	return nil
}

// Run 运行
func (async Async) Run(ctx context.Context, cb func(ctx context.Context) error) (err error) {
	var ts Item
	for i := int32(0); i < async.retryCnt+1; i++ {
		ts, err = Lock(ctx, async.name, async.key, async.exp)
		if err != nil {
			return
		}
		if !ts.HasLock() {
			time.Sleep(async.retryInterval)
			continue
		}
		defer func() {
			_, err := ts.Unlock(ctx, async.name, async.key)
			if err != nil {
				log.Get(ctx).Errorf("[Async][Unlock] key: %s, error: %+v", async.key, err)
			}
		}()

		return cb(ctx)
	}
	return ErrMissingLock
}

// Item 锁的内容
type Item int64

// HasLock 是否有获得锁
func (item Item) HasLock() bool {
	return item > 0
}

func keyFmt(key string) string {
	return fmt.Sprintf("k:l:%s", key)
}

// Lock 业务上锁
// name: 指定的redis集群
// exp: 单位是秒
func Lock(ctx context.Context, name string, key string, exp int32) (Item, error) {
	if exp < 1 {
		err := errors.Errorf("exp must > 0")
		return 0, err
	}

	conn := redis.Get(name)
	ts := time.Now().UnixNano()
	success, err := conn.SetNx(ctx, keyFmt(key), fmt.Sprint(ts), exp*1000)
	if err != nil || !success {
		return 0, nil
	}

	return Item(ts), nil
}

// Unlock 业务解锁
// name: 指定的redis集群
func (item Item) Unlock(ctx context.Context, name string, key string) (isSuccess bool, err error) {
	conn := redis.Get(name)

	script := `
		if redis.call("get", KEYS[1]) == ARGV[1]
		then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`

	val, err := conn.Eval(ctx, script, []string{keyFmt(key)}, int64(item))
	if err != nil {
		return
	}

	v, err := redis.EvalInt64(val, err)
	if err != nil {
		return
	}

	return v != 0, nil
}
