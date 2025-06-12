package redis

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/gomodule/redigo/redis"
	"github.com/rafaeljusto/redigomock"
	"github.com/stretchr/testify/assert"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/nacos"
)

var (
	setKey   = "TestClient_Set_Func"
	setValue = "TestClient_Set_Value"

	hSetKey = "TestClient_HGetAll_Func"

	incrKey         = "TestClient_Incr_Func"
	incrValue int64 = 1

	msetValue = map[string]string{
		setKey: setValue,
	}
)

func getClient(name string) (client *Client) {
	// 参考: https://github.com/rafaeljusto/redigomock#connections-pool
	conn := redigomock.NewConn()

	// 需要 mock 的命令
	conn.Command("SET", setKey, setValue).Expect("ok")
	conn.Command("GET", setKey).Expect(setValue)
	conn.Command("DEL", setKey).Expect("ok")

	conn.Command("HSET", hSetKey, setKey, setValue).Expect("ok")
	conn.Command("HGET", hSetKey, setKey).Expect(setValue)
	conn.Command("HDEL", hSetKey, setKey).Expect("ok")
	conn.Command("HGETALL", hSetKey).ExpectMap(map[string]string{
		setKey: setValue,
	})

	conn.Command("INCRBY", incrKey, incrValue).Expect(int64(1))
	conn.Command("DECRBY", incrKey, incrValue).Expect(int64(0))

	conn.Command("MSET", setKey, setValue).Expect("ok")
	conn.Command("MGET", setKey).ExpectSlice(setValue)

	pool := &redis.Pool{
		// Return the same connection mock for each Get() call.
		Dial:    func() (redis.Conn, error) { return conn, nil },
		MaxIdle: 10,
	}

	client = &Client{
		name: name,
		pool: pool,
	}

	return
}

func TestClient_Set(t *testing.T) {
	cli := getClient("TestClient_Set")

	ctx := context.TODO()

	err := cli.Set(ctx, setKey, setValue)
	assert.Nil(t, err)

	v, err := cli.Get(ctx, setKey)
	assert.Nil(t, err)
	assert.Equal(t, v, setValue)

	err = cli.Del(ctx, setKey)
	assert.Nil(t, err)
}

func TestClient_MSet(t *testing.T) {
	cli := getClient("TestClient_MSet")

	ctx := context.TODO()

	err := cli.MSet(ctx, msetValue)
	assert.Nil(t, err)

	v, err := cli.MGet(ctx, []string{setKey})
	assert.Nil(t, err)
	assert.Equal(t, v, []string{
		setValue,
	})
}

func TestClient_HGetAll(t *testing.T) {
	cli := getClient("TestClient_HGetAll")

	ctx := context.TODO()
	err := cli.HSet(ctx, hSetKey, setKey, setValue)
	assert.Nil(t, err)

	v, err := cli.HGet(ctx, hSetKey, setKey)
	assert.Nil(t, err)
	assert.Equal(t, v, setValue)

	all, err := cli.HGetAll(ctx, hSetKey)
	assert.Nil(t, err)
	assert.Equal(t, all[setKey], setValue)

	err = cli.HDel(ctx, hSetKey, setKey)
	assert.Nil(t, err)
}

func TestClient_Incr(t *testing.T) {
	cli := getClient("TestClient_Incr")
	ctx := context.TODO()

	v, err := cli.Incr(ctx, incrKey, incrValue)
	assert.Nil(t, err)
	assert.Equal(t, v, int64(1))

	v, err = cli.Decr(ctx, incrKey, incrValue)
	assert.Nil(t, err)
	assert.Equal(t, v, int64(0))
}

func init() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	nacos.Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
}

func TestClient_Expire(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}
	conn := Get("default")
	ctx := context.TODO()
	key := "_test_key_2"
	value := "_test_value_2"
	err := conn.Set(ctx, key, value)
	assert.Nil(t, err)

	err = conn.Expire(ctx, key, 10) // 10s
	assert.Nil(t, err)

	ttl, err := conn.TTL(ctx, key)
	assert.Nil(t, err)
	assert.True(t, ttl <= 10)

	err = conn.Del(ctx, key)
	assert.Nil(t, err)
}

func TestGet(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}
	conn := Get("default")

	ctx := context.TODO()
	key := "_test_key"
	value := "_test_value"
	err := conn.Set(ctx, key, value)
	assert.Nil(t, err)

	expect, err := conn.Get(ctx, key)
	assert.Nil(t, err)
	assert.Equal(t, value, expect)

	err = conn.Del(ctx, key)
	assert.Nil(t, err)

	_, err = conn.Get(ctx, key)
	assert.True(t, IsCacheMiss(err))

	hKey := "_test_h_key"
	hValue := "_test_h_value"
	err = conn.HSet(ctx, key, hKey, hValue)
	assert.Nil(t, err)

	expect, err = conn.HGet(ctx, key, hKey)
	assert.Nil(t, err)
	assert.Equal(t, expect, hValue)

	err = conn.HDel(ctx, key, hKey)
	assert.Nil(t, err)

	_, err = conn.HGet(ctx, key, hKey)
	assert.True(t, IsCacheMiss(err))

	err = conn.Del(ctx, key)
	assert.Nil(t, err)

	result, err := conn.Incr(ctx, key, 10)
	assert.Nil(t, err)
	assert.Equal(t, result, int64(10))

	result, err = conn.Decr(ctx, key, 5)
	assert.Nil(t, err)
	assert.Equal(t, result, int64(5))

	err = conn.Del(ctx, key)
	assert.Nil(t, err)

	// 第一次不存在则写入
	nKey := "_set_nx_key_"
	success, err := conn.SetNx(ctx, nKey, value, 1000)
	assert.Nil(t, err)
	assert.True(t, success)

	// 第二次写入失败
	success, err = conn.SetNx(ctx, nKey, "1", 1000)
	assert.Nil(t, err)
	assert.True(t, !success)

	err = conn.Del(ctx, nKey)
	assert.Nil(t, err)
}

func TestSet(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}
	conn := Get("default")

	ctx := context.TODO()
	key := "_test_set_key"
	value := "_test_set_value"

	err := conn.SAdd(ctx, key, value)
	assert.Nil(t, err)

	list, err := conn.SMembers(ctx, key)
	assert.Nil(t, err)
	assert.Equal(t, list, []string{value})

	err = conn.SRem(ctx, key, value)
	assert.Nil(t, err)
}

func TestList(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}
	conn := Get("default")

	ctx := context.TODO()
	key := "_test_list_key"
	vleft := "_test_list_left"
	vright := "_test_list_left"

	err := conn.LPUSH(ctx, key, vleft)
	assert.Nil(t, err)

	err = conn.RPUSH(ctx, key, vright)
	assert.Nil(t, err)

	count, err := conn.Llen(ctx, key)
	assert.Nil(t, err)
	assert.Equal(t, count, 2)

	v1, err := conn.LPOP(ctx, key)
	assert.Nil(t, err)
	assert.Equal(t, v1, vleft)

	v2, err := conn.RPOP(ctx, key)
	assert.Nil(t, err)
	assert.Equal(t, v2, vright)
}

func TestClient_Eval(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}

	// 测试用例借鉴 https://github.com/gomodule/redigo/blob/master/redis/script_test.go#L52
	conn := Get("default")
	ctx := context.TODO()
	script := fmt.Sprintf("--%d\nreturn {KEYS[1],KEYS[2],ARGV[1],ARGV[2]}", time.Now().UnixNano())
	keys := []string{"key1", "key2"}
	args := []interface{}{"arg1", "arg2"}
	expect, err := conn.Eval(ctx, script, keys, args...)
	assert.Nil(t, err)

	reply := []interface{}{[]byte("key1"), []byte("key2"), []byte("arg1"), []byte("arg2")}

	if !reflect.DeepEqual(expect, reply) {
		t.Errorf("s.Do(c, ..); = %v, want %v", expect, reply)
	}
}

func TestClient_HIncrBy_Exists(t *testing.T) {
	if os.Getenv("TEST_REDIS") != "1" {
		t.Skip()
	}
	conn := Get("default")

	ctx := context.TODO()
	hkey := "_test_hash_key"
	field := "_test_hash_field"
	v, err := conn.HIncrBy(ctx, hkey, field, 1)
	assert.Nil(t, err)
	assert.Equal(t, int64(1), v)

	v, err = conn.HIncrBy(ctx, hkey, field, 1)
	assert.Nil(t, err)
	assert.Equal(t, int64(2), v)

	exists, err := conn.Exists(ctx, hkey)
	assert.Nil(t, err)
	assert.True(t, exists)

	err = conn.Del(ctx, hkey)
	assert.Nil(t, err)

	exists, err = conn.Exists(ctx, hkey)
	assert.Nil(t, err)
	assert.False(t, exists)

}
