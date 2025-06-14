package sqlx

import (
	"context"
	"database/sql/driver"
	"time"

	"github.com/ngrok/sqlmw"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/env"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/log"
)

// observer 拦截器：观察所有sql执行情况
// 执行SQL前会回调对应的函数
// 实现自 github.com/ngrok/sqlmw::Interceptor
type observer struct {
	sqlmw.NullInterceptor
	name string
}

// ConnExecContext 执行Exec SQL
func (o observer) ConnExecContext(ctx context.Context, conn driver.ExecerContext,
	query string, args []driver.NamedValue) (result driver.Result, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Exec")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), query)

	s := time.Now()
	result, err = conn.ExecContext(ctx, query, args)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s exec: %s args: %v, cost: %v", o.name, query, values(args), d)

	table, cmd := parseSQL(query)
	sqlDurations.WithLabelValues(o.name, table, cmd).Observe(d.Seconds())

	span.SetTag("cmd", cmd)
	span.SetTag("table_name", table)

	return
}

// ConnQueryContext 执行Query SQL
func (o observer) ConnQueryContext(ctx context.Context, conn driver.QueryerContext,
	query string, args []driver.NamedValue) (rows driver.Rows, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Query")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), query)

	s := time.Now()
	rows, err = conn.QueryContext(ctx, query, args)
	d := time.Since(s)

	// 有参数的查询存在stmt，在stmt中会有日志输出
	// 没有查询的查询不存在stmt
	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s query: %s args: %v cost: %v", o.name, query, values(args), d)

	table, cmd := parseSQL(query)
	sqlDurations.WithLabelValues(o.name, table, cmd).Observe(d.Seconds())

	span.SetTag("cmd", cmd)
	span.SetTag("table_name", table)

	return
}

// ConnPrepareContext prepare
// mysql-driver会向MySQL发起 prepared statement请求，获取到对应的stmt后将其返回
// 参考: https://manjusaka.itscoder.com/posts/2020/01/05/simple-introdution-about-sql-prepared/
func (o observer) ConnPrepareContext(ctx context.Context, conn driver.ConnPrepareContext,
	query string) (stmt driver.Stmt, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "Prepare")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), query)

	s := time.Now()
	stmt, err = conn.PrepareContext(ctx, query)
	d := time.Since(s)

	// log.Get(ctx).Debugf("[sqlx] name: %s prepare: %s args: %v cost: %v",
	//	o.name, query, nil, d)

	table, cmd := parseSQL(query)
	sqlDurations.WithLabelValues(o.name, table, "prepare").Observe(d.Seconds())

	span.SetTag("cmd", cmd)
	span.SetTag("table_name", table)

	return
}

// StmtExecContext exec stmt
func (o observer) StmtExecContext(ctx context.Context, stmt driver.StmtExecContext,
	query string, args []driver.NamedValue) (result driver.Result, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "StmtExec")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), query)

	s := time.Now()
	result, err = stmt.ExecContext(ctx, args)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s exec stmt: %s, args: %v, cost: %v", o.name, query, values(args), d)

	table, cmd := parseSQL(query)
	sqlDurations.WithLabelValues(o.name, table, cmd+"-stmt").Observe(d.Seconds())

	span.SetTag("cmd", cmd)
	span.SetTag("table_name", table)

	return
}

// StmtQueryContext query stmt
func (o observer) StmtQueryContext(ctx context.Context, stmt driver.StmtQueryContext,
	query string, args []driver.NamedValue) (rows driver.Rows, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "StmtQuery")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), query)

	s := time.Now()
	rows, err = stmt.QueryContext(ctx, args)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s, query stmt: %s, args: %v, cost: %v", o.name, query, values(args), d)

	table, cmd := parseSQL(query)
	sqlDurations.WithLabelValues(o.name, table, cmd+"-stmt").Observe(d.Seconds())

	span.SetTag("cmd", cmd)
	span.SetTag("table_name", table)

	return
}

// ConnBeginTx 开启事务
func (o observer) ConnBeginTx(ctx context.Context, conn driver.ConnBeginTx, txOpts driver.TxOptions) (tx driver.Tx, err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "trans")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), "begin")

	s := time.Now()
	tx, err = conn.BeginTx(ctx, txOpts)
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s, begin, cost: %v", o.name, d)
	sqlDurations.WithLabelValues(o.name, "", "begin").Observe(d.Seconds())
	return
}

// TxCommit 提交
func (o observer) TxCommit(ctx context.Context, tx driver.Tx) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "trans")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), "commit")

	s := time.Now()
	err = tx.Commit()
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqlx] name: %s, commit, cost: %v", o.name, d)
	sqlDurations.WithLabelValues(o.name, "", "commit").Observe(d.Seconds())
	return
}

// TxRollback 回滚
func (o observer) TxRollback(ctx context.Context, tx driver.Tx) (err error) {
	span, ctx := opentracing.StartSpanFromContext(ctx, "trans")
	defer span.Finish()

	span.SetTag(string(ext.Component), "mysql")
	span.SetTag(string(ext.DBInstance), o.name)
	span.SetTag(string(ext.DBStatement), "rollback")

	s := time.Now()
	err = tx.Rollback()
	d := time.Since(s)

	log.Get(ctx).WithFields(log.Fields{
		"app_id":      env.ServiceName,
		"env":         env.GetDeployEnv(env.ServiceMode),
		"instance_id": env.InstanceID,
	}).Debugf("[sqldb] name:%s, rollback, cost: %v", o.name, d)

	sqlDurations.WithLabelValues(o.name, "", "rollback").Observe(d.Seconds())
	return
}
