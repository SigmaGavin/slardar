package mongox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Collection is a wrapper on mongo.Collection with tracing Capability
type Collection struct {
	*mongo.Collection
	Name   string
	DBName string
}

// BulkWrite is a tracing wrapper around mongo collection BulkWrite
func (collection *Collection) BulkWrite(ctx context.Context, models []mongo.WriteModel,
	opts ...*options.BulkWriteOptions) (result *mongo.BulkWriteResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("Mongo.%v.BulkWrite", collection.Name))
	defer span.Finish()

	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), fmt.Sprintf("models::%v", models))

	s := time.Now()
	result, err = collection.Collection.BulkWrite(ctx, models, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][bulk_write] db_name: %s, collect_name: %s models: %v, cost: %v",
		collection.DBName, collection.Name, models, d)

	cmd := "BulkWrite"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// InsertOne is a tracing wrapper around mongo collection InsertOne
func (collection *Collection) InsertOne(ctx context.Context, document interface{},
	opts ...*options.InsertOneOptions) (result *mongo.InsertOneResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("Mongo.%v.InsertOne", collection.Name))
	defer span.Finish()

	query, _ := json.Marshal(document)
	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.InsertOne(ctx, document, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][insert_one] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "InsertOne"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// InsertMany is a tracing wrapper around mongo collection InsertMany
func (collection *Collection) InsertMany(ctx context.Context, documents []interface{},
	opts ...*options.InsertManyOptions) (result *mongo.InsertManyResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("Mongo.%v.InsertMany", collection.Name))
	defer span.Finish()

	query, _ := json.Marshal(documents)
	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.InsertMany(ctx, documents, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][insert_many] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "InsertMany"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// DeleteOne is a tracing wrapper around mongo collection DeleteOne
func (collection *Collection) DeleteOne(ctx context.Context, filter interface{},
	opts ...*options.DeleteOptions) (result *mongo.DeleteResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("Mongo.%v.DeleteOne", collection.Name))
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.DeleteOne(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][delete_one] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "DeleteOne"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// DeleteMany is a tracing wrapper around mongo collection DeleteMany
func (collection *Collection) DeleteMany(ctx context.Context, filter interface{},
	opts ...*options.DeleteOptions) (result *mongo.DeleteResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("Mongo.%v.DeleteMany", collection.Name))
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.DeleteMany(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][delete_many] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "DeleteMany"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// UpdateOne is a tracing wrapper around mongo collection UpdateOne
func (collection *Collection) UpdateOne(ctx context.Context, filter interface{}, update interface{},
	opts ...*options.UpdateOptions) (result *mongo.UpdateResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "UpdateOne")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.UpdateOne(ctx, filter, update, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][update_one] db_name: %s, collect_name: %s query: %s, update: %v, cost: %v",
		collection.DBName, collection.Name, string(query), update, d)

	cmd := "UpdateOne"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// UpdateMany is a tracing wrapper around mongo collection UpdateMany
func (collection *Collection) UpdateMany(ctx context.Context, filter interface{}, update interface{},
	opts ...*options.UpdateOptions) (result *mongo.UpdateResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "UpdateMany")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.UpdateMany(ctx, filter, update, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][update_many] db_name: %s, collect_name: %s query: %s, update: %v, cost: %v",
		collection.DBName, collection.Name, string(query), update, d)

	cmd := "UpdateMany"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// ReplaceOne is a tracing wrapper around mongo collection ReplaceOne
func (collection *Collection) ReplaceOne(ctx context.Context, filter interface{}, replacement interface{},
	opts ...*options.ReplaceOptions) (result *mongo.UpdateResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "ReplaceOne")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.ReplaceOne(ctx, filter, replacement, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][replace_one] db_name: %s, collect_name: %s query: %s, replacement: %v, cost: %v",
		collection.DBName, collection.Name, string(query), replacement, d)

	cmd := "ReplaceOne"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// Aggregate is a tracing wrapper around mongo collection Aggregate
func (collection *Collection) Aggregate(ctx context.Context, pipeline interface{},
	opts ...*options.AggregateOptions) (cursor *mongo.Cursor, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Aggregate")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), fmt.Sprintf("pipeline::%v", pipeline))

	s := time.Now()
	cursor, err = collection.Collection.Aggregate(ctx, pipeline, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][aggregate] db_name: %s, collect_name: %s pipeline: %v, cost: %v",
		collection.DBName, collection.Name, pipeline, d)

	cmd := "Aggregate"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// CountDocuments is a tracing wrapper around mongo collection CountDocuments
func (collection *Collection) CountDocuments(ctx context.Context, filter interface{},
	opts ...*options.CountOptions) (count int64, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "CountDocuments")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	count, err = collection.Collection.CountDocuments(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][count_documents] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "CountDocuments"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// EstimatedDocumentCount is a tracing wrapper around mongo collection EstimatedDocumentCount
func (collection *Collection) EstimatedDocumentCount(ctx context.Context,
	opts ...*options.EstimatedDocumentCountOptions) (count int64, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "CountDocuments")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mongo.client")
	span.SetTag(string(ext.DBInstance), collection.DBName)

	s := time.Now()
	count, err = collection.Collection.EstimatedDocumentCount(ctx, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][estimated_document_count] db_name: %s, collect_name: %s cost: %v",
		collection.DBName, collection.Name, d)

	cmd := "EstimatedDocumentCount"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// Distinct is a tracing wrapper around mongo collection Distinct
func (collection *Collection) Distinct(ctx context.Context, fieldName string, filter interface{},
	opts ...*options.DistinctOptions) (result []interface{}, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Distinct")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result, err = collection.Collection.Distinct(ctx, fieldName, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][distinct] db_name: %s, collect_name: %s field_name:%s, filter: %s, cost: %v",
		collection.DBName, collection.Name, fieldName, string(query), d)

	cmd := "Distinct"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// Find is a tracing wrapper around mongo collection Find
func (collection *Collection) Find(ctx context.Context, filter interface{},
	opts ...*options.FindOptions) (cursor *mongo.Cursor, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Find")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	cursor, err = collection.Collection.Find(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][find] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "Find"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// FindOne is a tracing wrapper around mongo collection FindOne
func (collection *Collection) FindOne(ctx context.Context, filter interface{},
	opts ...*options.FindOneOptions) (result *mongo.SingleResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "FindOne")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result = collection.Collection.FindOne(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][find_one] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, string(query), d)

	cmd := "FindOne"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// FindOneAndDelete is a tracing wrapper around mongo collection FindOneAndDelete
func (collection *Collection) FindOneAndDelete(ctx context.Context, filter interface{},
	opts ...*options.FindOneAndDeleteOptions) (result *mongo.SingleResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "FindOneAndDelete")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result = collection.Collection.FindOneAndDelete(ctx, filter, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][find_one_and_delete] db_name: %s, collect_name: %s query: %s, cost: %v",
		collection.DBName, collection.Name, query, d)

	cmd := "FindOneAndDelete"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// FindOneAndReplace is a tracing wrapper around mongo collection FindOneAndReplace
func (collection *Collection) FindOneAndReplace(ctx context.Context, filter interface{}, replacement interface{},
	opts ...*options.FindOneAndReplaceOptions) (result *mongo.SingleResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "FindOneAndReplace")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result = collection.Collection.FindOneAndReplace(ctx, filter, replacement, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][find_one_and_replace] db_name: %s, collect_name: %s filter: %v, replacement:%v, cost: %v",
		collection.DBName, collection.Name, filter, replacement, d)

	cmd := "FindOneAndReplace"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}

// FindOneAndUpdate is a tracing wrapper around mongo collection FindOneAndUpdate
func (collection *Collection) FindOneAndUpdate(ctx context.Context, filter interface{}, update interface{},
	opts ...*options.FindOneAndUpdateOptions) (result *mongo.SingleResult, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "FindOneAndUpdate")
	defer span.Finish()

	query, _ := json.Marshal(filter)
	span.SetTag(string(ext.Component), "mongo")
	span.SetTag(string(ext.DBInstance), collection.DBName)
	span.SetTag(string(ext.DBStatement), string(query))

	s := time.Now()
	result = collection.Collection.FindOneAndUpdate(ctx, filter, update, opts...)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Infof("[mongox][find_one_and_update] db_name: %s, collect_name: %s filter: %v, update:%v, cost: %v",
		collection.DBName, collection.Name, filter, update, d)

	cmd := "FindOneAndUpdate"
	sqlDurations.WithLabelValues(collection.DBName, collection.Name, cmd).Observe(d.Seconds())
	return
}
