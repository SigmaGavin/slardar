package sqlx

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/dlmiddlecote/sqlstats"
	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/reflectx"
	"github.com/ngrok/sqlmw"
	"github.com/prometheus/client_golang/prometheus"
	"gitlab.hobot.cc/aidi/slardar/nacos"
	"golang.org/x/sync/singleflight"
)

const (
	// defaultMaxOpenConns 最大连接数默认值
	defaultMaxOpenConns = 30
	// defaultMaxIdleConns 最大空闲连接数
	defaultMaxIdleConns = 10
	// defaultConnMaxLifetime 连接最长存活时间默认值
	defaultConnMaxLifetime = 30 * time.Minute
	// defaultConnMaxIdleTime 空闲连接最长存活时间
	defaultConnMaxIdleTime = 10 * time.Minute
)

var (
	sfg singleflight.Group
	rwl sync.RWMutex

	dbs         = map[string]*DB{}
	driverCount = int32(0)
)

// DB sqlx DB 封装
type DB struct {
	*sqlx.DB
}

// Tx sqlx Tx 封装
type Tx struct {
	*sqlx.Tx
}

// setDriverName 注册驱动时name不能重复，如果程序需要重启或者热更新需要重新连接数据库，可以避免重复注册
func setDriverName(prefix string) string {
	c := atomic.LoadInt32(&driverCount)
	name := fmt.Sprintf("db-mysql:%s-%d", prefix, c)
	c++
	atomic.StoreInt32(&driverCount, c)

	return name
}

// Get 根据配置名字创建并返回 DB 连接池对象
// Get 是并发安全的，可以在多协程下使用
//
// DB 配置名字格式为 db_{$name}_dsn
// DB 配置内容格式请参考 https://github.com/go-sql-driver/mysql#dsn-data-source-name
//
// Warning: 如果model中的字段设置time.Time格式，数据库中存储了timestamp/datetime类型，scan的时候自动转换，则需要在dsn中指定参数parseTime=true
func Get(ctx context.Context, name string) *DB {
	rwl.RLock()
	db := dbs[name]
	rwl.RUnlock()

	if db != nil {
		return db
	}

	v, _, _ := sfg.Do(name, func() (interface{}, error) {
		// 这里在注册一个新的driver
		// 使用sqlmw.Driver封装了github.com/go-sql-driver/mysql提供的驱动，为了添加log/opentracing/prometheus功能
		// 详见 https://gitlab.hobot.cc/aidi/slardar/-/blob/master/sqlx/observer.go
		dn := setDriverName(name)
		driver := sqlmw.Driver(mysql.MySQLDriver{}, observer{name: name})
		// 调用标准库的注册驱动方法 https://pkg.go.dev/database/sql#Register
		// 注意如果后续调用 Close() 方法，会关闭连接池，如果重新注册会触发panic
		sql.Register(dn, driver)

		sdb := sqlx.MustOpen(dn, nacos.GetString(strings.ToLower("db_"+name+"_dsn")))
		// 最大连接数
		maxOpenConns := nacos.GetInt32(strings.ToLower("db_" + name + "_max_open"))
		if maxOpenConns == 0 {
			maxOpenConns = defaultMaxOpenConns
		}
		sdb.SetMaxOpenConns(int(maxOpenConns))

		// 最大空闲连接数
		maxIdleConns := nacos.GetInt32(strings.ToLower("db_" + name + "_max_idle"))
		if maxIdleConns == 0 {
			maxIdleConns = defaultMaxIdleConns
		}
		sdb.SetMaxIdleConns(int(maxIdleConns))

		// TODO 在配置中设置
		sdb.SetConnMaxLifetime(defaultConnMaxLifetime)
		sdb.SetConnMaxIdleTime(defaultConnMaxIdleTime)

		db := &DB{sdb}

		if driverCount < 1 {
			collector := sqlstats.NewStatsCollector(name, db)
			prometheus.MustRegister(collector)
		}

		return db, nil
	})

	rwl.Lock()
	dbs[name] = v.(*DB)
	rwl.Unlock()

	return v.(*DB)
}

// MustBegin 封装 sqlx.DB.MustBegin
func (db *DB) MustBegin() *Tx {
	tx := db.DB.MustBegin()
	return &Tx{tx}
}

// Beginx 封装 sqlx.DB.Beginx
func (db *DB) Beginx() (*Tx, error) {
	tx, err := db.DB.Beginx()
	if err != nil {
		return nil, err
	}

	return &Tx{tx}, nil
}

func (db *DB) BeginTxx(ctx context.Context, opts *sql.TxOptions) (*Tx, error) {
	tx, err := db.DB.BeginTxx(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &Tx{tx}, nil
}

// InsertContext 生成并执行 insert 语句
func (db *DB) InsertContext(ctx context.Context, m Modeler) (sql.Result, error) {
	return insert(ctx, db, m)
}

func (db *DB) Insert(m Modeler) (sql.Result, error) {
	return db.InsertContext(context.TODO(), m)
}

// UpdateContext 生成并执行 update 语句，注意必须指定主键
// Warning: 这里model的全部字段都会被更新，即使没被赋值，使用的默认值
// 这里的行为跟gorm库不一样!!!
func (db *DB) UpdateContext(ctx context.Context, m Modeler) (sql.Result, error) {
	return update(ctx, db, m)
}

func (db *DB) Update(m Modeler) (sql.Result, error) {
	return db.UpdateContext(context.Background(), m)
}

// DeleteContext 生成并执行 delete 语句，注意必须指定主键
// 只会删除指定主键的model，其他删除条件不支持，需要使用exec
func (db *DB) DeleteContext(ctx context.Context, m Modeler) (sql.Result, error) {
	return deletex(ctx, db, m)
}

// GetMapper 添加 GetMapper 方法，方便与 Tx 统一
func (db *DB) GetMapper() *reflectx.Mapper {
	return db.Mapper
}

// InsertContext 生成并执行 insert 语句
func (tx *Tx) InsertContext(ctx context.Context, m Modeler) (sql.Result, error) {
	return insert(ctx, tx, m)
}

func (tx *Tx) Insert(m Modeler) (sql.Result, error) {
	return tx.InsertContext(context.Background(), m)
}

// UpdateContext 生成并执行 update 语句
func (tx *Tx) UpdateContext(ctx context.Context, m Modeler) (sql.Result, error) {
	return update(ctx, tx, m)
}

func (tx *Tx) Update(m Modeler) (sql.Result, error) {
	return tx.UpdateContext(context.Background(), m)
}

// GetMapper 添加 GetMapper 方法，方便与 DB 统一
func (tx *Tx) GetMapper() *reflectx.Mapper {
	return tx.Mapper
}

// CloseByName 根据名称 name 关闭 mysql 连接
func CloseByName(name string) (err error) {
	rwl.Lock()
	defer rwl.Unlock()

	db, ok := dbs[name]
	if !ok {
		return
	}

	err = db.Close()
	if err != nil {
		return
	}

	delete(dbs, name)

	return
}

// Close 关闭所有 mysql 连接
// Warning: 调用Close()之后，就不能再使用连接或者创建同名连接，因为创建连接池的时候，需要注册驱动
// https://pkg.go.dev/database/sql#Register
// 标准库维护了一个注册表，如果同名会panic，但是没有提供销毁/删除方法
// 谨慎调用!!! 谨慎调用!!! 谨慎调用!!!
func Close() (err error) {
	for name := range dbs {
		err = CloseByName(name)
		if err != nil {
			return
		}
	}
	return
}
