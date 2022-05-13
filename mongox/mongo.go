package mongox

import (
	"context"
	"strings"
	"sync"

	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/nacos"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"golang.org/x/sync/singleflight"
)

type ObjectID primitive.ObjectID

var (
	ErrNotFound = mongo.ErrNoDocuments
)

// Configuration provides configuration for MongoDB driver
type Configuration struct {
	URI      string `required:"true" split_words:"true"`
	Database string `required:"true"`
}

var (
	sfg singleflight.Group
	rwl sync.RWMutex

	dbs = map[string]*DB{}
)

type DB struct {
	instance *mongo.Database
	name     string
}

// Collection gets a handle for a given collection in the database.
func (db *DB) Collection(name string, opts ...*options.CollectionOptions) *Collection {
	collection := db.instance.Collection(name, opts...)
	return &Collection{
		Collection: collection,
		Name:       name,    // collection name
		DBName:     db.name, // db name
	}
}

func Get(ctx context.Context, name string, opts ...*options.DatabaseOptions) *DB {
	rwl.RLock()
	if db, ok := dbs[name]; ok {
		rwl.RUnlock()
		return db
	}
	rwl.RUnlock()

	v, err, _ := sfg.Do(name, func() (interface{}, error) {
		// uri格式参照
		// mongodb://[username:password@]host1[:port1][,...hostN[:portN]][/[defaultauthdb][?options]]
		uri := nacos.GetString(strings.ToUpper("MONGO_" + name + "_DSN"))

		clientOptions := options.Client().ApplyURI(uri)
		client, err := mongo.Connect(ctx, clientOptions)
		if err != nil {
			return nil, err
		}

		err = client.Ping(ctx, readpref.Primary())
		if err != nil {
			return nil, err
		}

		// TODO 指标监控
		dbName := nacos.GetString(strings.ToUpper("MONGO_" + name + "_DB"))
		conn := client.Database(dbName, opts...)
		db := &DB{
			instance: conn,
			name:     name,
		}

		rwl.Lock()
		defer rwl.Unlock()
		dbs[name] = db

		return db, nil
	})

	if err != nil {
		log.Get(ctx).Panic(err)
	}

	return v.(*DB)
}
