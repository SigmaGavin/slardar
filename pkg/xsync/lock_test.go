package xsync

import (
	"context"
	"os"
	"testing"
	"time"

	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/redis"

	"github.com/stretchr/testify/assert"
)

func init() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	nacos.Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
}

func TestGetLock(t *testing.T) {
	ctx := context.TODO()
	key := "testkey"

	r := redis.Get("default")
	defer r.Del(ctx, keyFmt(key))

	lock, err := Lock(ctx, "default", key, 1)
	assert.Nil(t, err)
	assert.Equal(t, true, lock.HasLock())

	// 上锁后无法再获取锁
	lock, err = Lock(ctx, "default", key, 5)
	assert.Nil(t, err)
	assert.Equal(t, false, lock.HasLock())

	// 1s钟原锁过期可重新获取(验证不会死锁)
	time.Sleep(1100 * time.Millisecond)
	lock, err = Lock(ctx, "default", key, 1)
	assert.Nil(t, err)
	assert.Equal(t, true, lock.HasLock())
}

func TestGetLockWithZeroExp(t *testing.T) {
	_, err := Lock(context.TODO(), "default", "testkey", 0)
	assert.NotNil(t, err)
	assert.Equal(t, "exp must > 0", err.Error())
}

func TestUnlock(t *testing.T) {
	ctx := context.TODO()
	key := "testkeyunlock11"

	r := redis.Get("default")
	defer r.Del(ctx, keyFmt(key))

	lock, err := Lock(ctx, "default", key, 5)
	assert.Nil(t, err)
	assert.Equal(t, true, lock.HasLock())

	// 解锁失败, 不是自己上得锁
	unlockSuccess, err := Item(222).Unlock(ctx, "default", key)
	assert.Nil(t, err)
	assert.Equal(t, false, unlockSuccess)

	// 解锁成功
	unlockSuccess, err = lock.Unlock(ctx, "default", key)
	assert.Nil(t, err)
	assert.Equal(t, true, unlockSuccess)

	// 重复解锁
	unlockSuccess, err = lock.Unlock(ctx, "default", key)
	assert.Nil(t, err)
	assert.Equal(t, false, unlockSuccess)
}

func TestSetExp(t *testing.T) {
	async := New("default", "demo")
	async.SetExp(2*time.Hour + 59*time.Minute + 60*time.Second)
	assert.Equal(t, int32(10800), async.exp)
}

func TestAsync(t *testing.T) {
	ctx := context.TODO()
	key := "testkeyAsync"

	r := redis.Get("default")
	defer r.Del(ctx, keyFmt(key))

	ts, err := Lock(ctx, "default", key, 30)
	defer ts.Unlock(ctx, "default", key)
	assert.Nil(t, err)

	async := New("default", key)
	var i int32

	err = async.Run(ctx, func(ctx context.Context) error {
		i++
		return nil
	})
	assert.Equal(t, true, IsMissingLockErr(err))
	assert.Equal(t, int32(0), i)

	ts.Unlock(ctx, "default", key)
	err = async.Run(ctx, func(ctx context.Context) error {
		i++
		return nil
	})
	assert.Nil(t, err)
	assert.Equal(t, int32(1), i)
}
