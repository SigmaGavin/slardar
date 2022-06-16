package redis

import (
	"context"
	"testing"

	"gitlab.hobot.cc/aidi/slardar/env"

	"github.com/opencensus-integrations/redigo/redis"
	"github.com/rafaeljusto/redigomock"
	"github.com/stretchr/testify/assert"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/nacos"
)

var (
	setKey   = "TestClient_Set_Func"
	setValue = "TestClient_Set_Value"

	hSetKey = "TestClient_HGetAll_Func"

	incrKey         = "TestClient_Incr_Func"
	incrValue int32 = 1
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

	pool := &redis.Pool{
		// Return the same connection mock for each Get() call.
		Dial:    func() (redis.Conn, error) { return conn, nil },
		MaxIdle: 10,
	}

	client = &Client{
		name: name,
		pool: pool,
	}

	config := struct{}{}
	nacos.Init("", "", "", "", &config)
	log.Init()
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
	assert.Equal(t, v, int32(1))

	v, err = cli.Decr(ctx, incrKey, incrValue)
	assert.Nil(t, err)
	assert.Equal(t, v, int32(0))
}

func TestGet(t *testing.T) {
	config := struct{}{}
	// 需要先配置环境变量
	// APP_NAME/AITC_MODE/CONF_PATH
	env.Init()
	nacos.Init("model", "DEFAULT_GROUP", "aidi.olympus", "config", &config)
	log.Init()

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
	assert.Equal(t, result, int32(10))

	result, err = conn.Decr(ctx, key, 5)
	assert.Nil(t, err)
	assert.Equal(t, result, int32(5))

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
