package mongox

import (
	"context"
	"testing"
	"time"

	"miniapp/pkg/ctxkit"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Demo struct {
	// 这里建议使用 ObjectID
	ID primitive.ObjectID `json:"-" bson:"-"`

	Name string `json:"name" bson:"name"`
	Age  int32  `json:"age" bson:"age"`

	// mongo db的时间是UTC时间
	CreateTime time.Time `json:"create_time" bson:"create_time"`
}

func TestCollection_FindOne(t *testing.T) {
	ctx := context.TODO()
	ctx = ctxkit.WithTraceID(ctx, "2b4465eb75dca17c")
	conn := Get(ctx, "test")

	d := Demo{
		Name:       "test_d",
		Age:        10,
		CreateTime: time.Now(),
	}
	result, err := conn.Collection("a").InsertOne(ctx, d)
	assert.Nil(t, err)

	var ok bool
	d.ID, ok = result.InsertedID.(primitive.ObjectID)
	assert.True(t, ok)

	q, err := conn.Collection("a").FindOne(ctx, map[string]interface{}{"_id": d.ID})
	assert.Nil(t, err)

	var expect Demo
	err = q.Decode(&expect)
	assert.Nil(t, err)

	assert.Equal(t, d.Name, expect.Name)
	assert.Equal(t, d.Age, expect.Age)
	assert.Equal(t, d.CreateTime.UTC().Format(time.RFC3339), expect.CreateTime.UTC().Format(time.RFC3339))

	dr, err := conn.Collection("a").DeleteOne(ctx, map[string]interface{}{"_id": d.ID})
	assert.Nil(t, err)
	assert.Equal(t, dr.DeletedCount, int64(1))
}

func TestCollection_Find(t *testing.T) {
	ctx := context.TODO()
	ctx = ctxkit.WithTraceID(ctx, "5aa747902af0b6c5")
	conn := Get(ctx, "test")

	d1 := Demo{Name: "test", Age: 10, CreateTime: time.Now()}
	d2 := Demo{Name: "test", Age: 13, CreateTime: time.Now()}
	d3 := Demo{Name: "这是测试", Age: -1, CreateTime: time.Now()}

	result, err := conn.Collection("a").InsertMany(ctx, []interface{}{d1, d2, d3})
	assert.Nil(t, err)
	ids := result.InsertedIDs
	assert.Equal(t, len(ids), 3)

	d1.ID = result.InsertedIDs[0].(primitive.ObjectID)
	d2.ID = result.InsertedIDs[1].(primitive.ObjectID)
	d3.ID = result.InsertedIDs[2].(primitive.ObjectID)

	// 默认按id升序排序
	list, err := conn.Collection("a").Find(ctx, map[string]interface{}{})
	assert.Nil(t, err)

	var except []Demo
	err = list.All(ctx, &except)
	assert.Nil(t, err)
	assert.Equal(t, len(except), 3)

	dr, err := conn.Collection("a").DeleteMany(ctx, map[string]interface{}{"name": "test"})
	assert.Nil(t, err)
	assert.Equal(t, dr.DeletedCount, int64(2))

	list, err = conn.Collection("a").Find(ctx, map[string]interface{}{})
	assert.Nil(t, err)
	for list.Next(ctx) {
		var temp Demo
		err = list.Decode(&temp)
		assert.Nil(t, err)
	}
	defer list.Close(ctx)

	dr, err = conn.Collection("a").DeleteMany(ctx, map[string]interface{}{})
	assert.Nil(t, err)
	assert.Equal(t, dr.DeletedCount, int64(1))
}
