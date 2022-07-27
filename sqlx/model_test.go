package sqlx

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/assert"
)

// MustExec 建表/删表
func MustExec(t *testing.T, db sqlx.Execer, prepare string) {
	_, err := db.Exec(prepare)
	assert.Nil(t, err)
}

// TestRawQueryX query 相关case
// 查询case: [单行查询，多行查询]
// 没有设置model时，使用类似原生driver函数，适用场景：连表查询
func TestRawQueryX(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}

	ctx := context.TODO()
	db := Get(ctx, "test")
	MustExec(t, db, `CREATE TABLE t_user(
		id    int NOT NULL AUTO_INCREMENT,
		name  varchar(255) NOT NULL DEFAULT '',
		sex   tinyint      NOT NULL DEFAULT 0,
		addr  varchar(255) NOT NULL DEFAULT '',
		ctime datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		mtime datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
		PRIMARY KEY (id) 
	) ;`)

	// 类似标准库sql包单行查询方式
	t.Run("query_one", func(t *testing.T) {
		MustExec(t, db, `insert into t_user(name, sex, addr, ctime, mtime) values('foo', 1, 'horizon', '2020-01-01 12:00:00', '2020-01-01 12:00:00')`)
		defer MustExec(t, db, `delete from t_user;`)

		var id int
		var name string
		var sex int
		var addr string
		var ctime time.Time
		var mtime time.Time
		err := db.QueryRowxContext(ctx, "select * from t_user").Scan(&id, &name, &sex, &addr, &ctime, &mtime)
		assert.Nil(t, err)
		assert.Equal(t, name, "foo")
		assert.Equal(t, sex, 1)
		assert.Equal(t, addr, "horizon")
		assert.Equal(t, ctime, mtime)
		assert.True(t, ctime.Equal(time.Date(2020, 1, 1, 12, 0, 0, 0, time.Local)))

		// 乱序解析失败
		err = db.QueryRowxContext(ctx, "select * from t_user").Scan(&id, &sex, &name, &addr, &ctime, &mtime)
		assert.NotNil(t, err)

		err = db.QueryRowxContext(ctx, "select id, name from t_user").Scan(&id, &name)
		assert.Nil(t, err)
		assert.Equal(t, name, "foo")
	})

	// 类似标准库sql包多行查询方式
	t.Run("query_all", func(t *testing.T) {
		MustExec(t, db, `insert into t_user(name, sex, addr) values('foo', 1, 'horizon'), ('bar', 0, 'abc')`)
		defer MustExec(t, db, `delete from t_user;`)

		rows, err := db.QueryxContext(ctx, "select * from t_user")
		assert.Nil(t, err)

		for rows.Next() {
			var id, sex int
			var name, addr string
			var ctime, mtime time.Time
			err = rows.Scan(&id, &name, &sex, &addr, &ctime, &mtime)
			assert.Nil(t, err)

			assert.True(t, name == "foo" || name == "bar")
			assert.True(t, addr == "horizon" || addr == "abc")
			assert.False(t, ctime.IsZero())
		}

		// The error returned by Query is any error that might have happened while preparing or executing on the server.
		// This can include grabbing a bad connection from the pool, although database/sql will retry 10 times to attempt to find or create
		// a working connection. Generally, the error will be due to bad SQL syntax, type mismatches, or incorrect field and table names.
		err = rows.Err()
		assert.Nil(t, err)

		defer rows.Close()
	})

	// 模糊查询
	t.Run("query_like", func(t *testing.T) {
		MustExec(t, db, `insert into t_user(name, sex, addr) values('foo', 1, 'horizon')`)
		defer MustExec(t, db, `delete from t_user;`)

		rows, err := db.QueryxContext(ctx, "select id from t_user where addr like ?", fmt.Sprintf("%%%s%%", "ri"))
		assert.Nil(t, err)

		for rows.Next() {
			var id int
			err = rows.Scan(&id)
			assert.Nil(t, err)
			assert.True(t, id > 0)
		}

		assert.Nil(t, rows.Err())
		rows.Close()
	})

	// order limit
	t.Run("query_order", func(t *testing.T) {
		MustExec(t, db, `insert into t_user(name, sex, addr) values('foo', 1, 'horizon'), ('bar', 0, 'abc')`)
		defer MustExec(t, db, `delete from t_user;`)

		var name string
		var sex int
		var addr string
		// order by ${field}
		// ${field} 不能使用? 否则sql driver不解析
		err := db.QueryRowxContext(ctx, "select name, sex, addr from t_user order by id desc limit ?", 1).Scan(&name, &sex, &addr)
		assert.Nil(t, err)
		assert.Equal(t, name, "bar")
		assert.Equal(t, sex, 0)
		assert.Equal(t, addr, "abc")

		// 注意：这里的sql解析是正常的，但是排序不生效!!!
		err = db.QueryRowxContext(ctx, "select name, sex, addr from t_user order by ? desc limit ?", "id", 1).Scan(&name, &sex, &addr)
		assert.Nil(t, err)
		assert.Equal(t, name, "foo")
		assert.Equal(t, sex, 1)
		assert.Equal(t, addr, "horizon")
	})

	t.Run("count", func(t *testing.T) {
		MustExec(t, db, `insert into t_user(name, sex, addr) values('foo', 1, 'horizon'), ('bar', 0, 'abc')`)
		defer MustExec(t, db, `delete from t_user;`)

		var count int
		err := db.QueryRowxContext(ctx, "select count(*) from t_user").Scan(&count)
		assert.Nil(t, err)
		assert.Equal(t, count, 2)

		// 这里直接删除，没有使用占位符
		MustExec(t, db, `delete from t_user where name = 'foo'`)

		err = db.QueryRowxContext(ctx, "select count(*) from t_user").Scan(&count)
		assert.Nil(t, err)
		assert.Equal(t, count, 1)
	})

	MustExec(t, db, "drop table t_user;")
	err := Close()
	assert.Nil(t, err)
}

// TestRawExecX exec 相关case
// 类似原生driver: [update, delete, insert]，使用场景：update的时候只更新部分字段
func TestRawExecX(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	ctx := context.TODO()
	db := Get(ctx, "test")
	MustExec(t, db, `CREATE TABLE t_user(
		id    int NOT NULL AUTO_INCREMENT,
		name  varchar(255) NOT NULL DEFAULT '',
		sex   tinyint      NOT NULL DEFAULT 0,
		addr  varchar(255) NOT NULL DEFAULT '',
		ctime datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		mtime datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
		PRIMARY KEY (id) 
	) ;`)

	// 手动insert
	t.Run("exec_insert", func(t *testing.T) {
		result, err := db.ExecContext(ctx, "insert into t_user(name, sex, addr) values(?, ?, ?)", "foo", 1, "horizon")
		assert.Nil(t, err)

		id, err := result.LastInsertId()
		assert.Nil(t, err)

		var name string
		err = db.QueryRowxContext(ctx, "select name from t_user where id = ?", id).Scan(&name)
		assert.Nil(t, err)
		assert.Equal(t, name, "foo")

		result, err = db.ExecContext(ctx, "delete from t_user where id = ?", id)
		assert.Nil(t, err)
		line, err := result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, line, int64(1))
	})

	// 手动delete，使用model删除时，删除条件是根据id(pk)判断的，如果需要根据其他条件删除则不好处理
	t.Run("exec_delete", func(t *testing.T) {})

	t.Run("exec_update", func(t *testing.T) {})

	MustExec(t, db, "drop table t_user;")
	err := Close()
	assert.Nil(t, err)
}

type JobInfo struct {
	ID       int64     `db:"id"`
	Name     string    `db:"name"`
	Username string    `db:"username"`
	Priority int       `db:"priority"`
	Status   int       `db:"status"`
	CTime    time.Time `db:"ctime"`
	MTime    time.Time `db:"mtime"`
}

func (j JobInfo) TableName() string { return "t_job_info" }

func (j JobInfo) KeyName() string { return "id" }

// TestModel orm 相关case
func TestModel(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	ctx := context.TODO()
	db := Get(ctx, "test")
	MustExec(t, db, `CREATE TABLE t_job_info(
		id       int          NOT NULL AUTO_INCREMENT,
		name     varchar(255) NOT NULL DEFAULT '',
		username varchar(255) NOT NULL DEFAULT '',
		priority int          NOT NULL DEFAULT 0,
		status   int          NOT NULL DEFAULT 0,
		ctime    datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
		mtime    datetime(6)  NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
		PRIMARY KEY (id) 
	) ;`)
	defer MustExec(t, db, "drop table t_job_info;")

	t.Run("sqlx_curd", func(t *testing.T) {
		job := JobInfo{
			Name:     "train-01-02",
			Username: "foo",
			Priority: 10,
			Status:   0,
			CTime:    time.Now(),
			MTime:    time.Now(),
		}
		// insert
		result, err := db.InsertContext(ctx, job)
		assert.Nil(t, err)

		id, err := result.LastInsertId()
		assert.Nil(t, err)
		job.ID = id

		var expect JobInfo
		err = db.GetContext(ctx, &expect, "select * from t_job_info where id=?", job.ID)
		assert.Nil(t, err)

		assert.Equal(t, expect.Name, job.Name)
		assert.Equal(t, expect.Username, job.Username)
		assert.Equal(t, expect.Priority, job.Priority)
		assert.Equal(t, expect.Status, job.Status)
		// assert.True(t, expect.CTime.Equal(job.CTime))
		// assert.True(t, expect.MTime.Equal(job.MTime))

		// delete的model必须指定主键id
		del := JobInfo{Name: job.Name}
		result, err = db.DeleteContext(ctx, del)
		assert.Nil(t, err)
		delRow, err := result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, delRow, int64(0))

		// 其他没有赋值的字段也会被更新
		update := JobInfo{
			ID:       job.ID,
			Name:     "new-name",
			Username: "new-username",
			CTime:    time.Date(2022, 1, 1, 12, 0, 0, 0, time.Local),
			MTime:    time.Date(2022, 1, 1, 12, 0, 0, 0, time.Local),
		}
		result, err = db.UpdateContext(ctx, update)
		assert.Nil(t, err)

		err = db.GetContext(ctx, &expect, "select * from t_job_info where id=?", update.ID)
		assert.Nil(t, err)
		assert.Equal(t, expect.Name, update.Name)
		assert.Equal(t, expect.Username, update.Username)
		assert.Equal(t, expect.Priority, 0) // 这个字段会被更新成默认值
		assert.Equal(t, expect.Status, 0)   // 这个字段会被更新成默认值
		assert.True(t, expect.CTime.Equal(update.CTime))

		// 删除
		del.ID = job.ID
		result, err = db.DeleteContext(ctx, del)
		assert.Nil(t, err)

		var total int
		err = db.GetContext(ctx, &total, "select count(*) from t_job_info")
		assert.Nil(t, err)
		assert.Equal(t, total, 0)
	})

	t.Run("sqlx_query", func(t *testing.T) {
		now := time.Now()

		job := JobInfo{Name: "train", Username: "bar", CTime: now, MTime: now}
		result, err := db.InsertContext(ctx, job)
		assert.Nil(t, err)
		job.ID, _ = result.LastInsertId()

		job2 := JobInfo{Name: "filter", Username: "foo", CTime: now, MTime: now}
		result, err = db.InsertContext(ctx, job2)
		assert.Nil(t, err)
		job2.ID, _ = result.LastInsertId()

		// 批量查询: SelectContext()
		var list []JobInfo
		err = db.SelectContext(ctx, &list, "select * from t_job_info order by id desc")
		assert.Equal(t, len(list), 2)

		assert.Equal(t, list[0].Name, job2.Name)
		// assert.True(t, list[0].CTime.Equal(job2.CTime))
		assert.Equal(t, list[1].Username, job.Username)
		// assert.True(t, list[1].MTime.Equal(job.MTime))

		// 单行查询: GetContext
		var expect JobInfo
		err = db.GetContext(ctx, &expect, "select * from t_job_info where username=?", "foo")
		assert.Nil(t, err)
		assert.Equal(t, expect.ID, job2.ID)
		assert.Equal(t, expect.Name, job2.Name)
		assert.Equal(t, expect.Username, job2.Username)
		// assert.True(t, expect.CTime.Equal(job2.CTime))

		// 查询部分数据
		var fields []JobInfo
		err = db.SelectContext(ctx, &fields, "select id, name from t_job_info order by id desc")
		assert.Nil(t, err)
		assert.Equal(t, fields[0].Name, job2.Name)
		assert.Equal(t, fields[0].Username, "")  // 未查询字段，默认值
		assert.Equal(t, fields[0].Priority, 0)   // 未查询字段，默认值
		assert.True(t, fields[0].CTime.IsZero()) // 未查询字段，默认值
		assert.Equal(t, fields[1].Name, job.Name)
		assert.Equal(t, fields[1].Username, "")  // 未查询字段，默认值
		assert.Equal(t, fields[1].Priority, 0)   // 未查询字段，默认值
		assert.True(t, fields[1].CTime.IsZero()) // 未查询字段，默认值

		_, err = db.DeleteContext(ctx, job)
		assert.Nil(t, err)
		_, err = db.DeleteContext(ctx, job2)
		assert.Nil(t, err)
	})

	t.Run("sqlx_update", func(t *testing.T) {
		now := time.Now()
		job := JobInfo{Name: "train", Username: "foo", CTime: now, MTime: now}
		result, err := db.InsertContext(ctx, job)
		assert.Nil(t, err)
		job.ID, _ = result.LastInsertId()

		// update
		// 未指定主键，修改不生效
		unactive := JobInfo{Username: "bar"}
		result, err = db.UpdateContext(ctx, unactive)
		assert.Nil(t, err)
		rows, err := result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, rows, int64(0))

		// 指定主键，全量更新
		offset := now.Add(10 * time.Minute)
		// Warning: 注意这里的默认值也会被更新上去
		// 这里跟gorm的行为不一样
		m := JobInfo{ID: job.ID, CTime: offset, MTime: offset}
		result, _ = db.UpdateContext(ctx, m)
		rows, _ = result.RowsAffected()
		assert.Equal(t, rows, int64(1))

		var expect JobInfo
		err = db.GetContext(ctx, &expect, "select * from t_job_info where id=?", job.ID)
		assert.Equal(t, expect.Name, "")
		assert.Equal(t, expect.Username, "")
		// assert.True(t, expect.CTime.Equal(offset))
		// assert.True(t, expect.MTime.Equal(offset))

		result, err = db.DeleteContext(ctx, job)
		assert.Nil(t, err)
		rows, err = result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, rows, int64(1))

		// 验证删除成功
		var empty JobInfo
		err = db.GetContext(ctx, &empty, "select * from t_job_info where id=?", job.ID)
		assert.True(t, IsNoRowErr(err))
	})

	t.Run("sqlx_exec", func(t *testing.T) {
		now := time.Now()
		job := JobInfo{Name: "eval", Username: "foo", CTime: now, MTime: now}
		result, err := db.InsertContext(ctx, job)
		assert.Nil(t, err)
		job.ID, err = result.LastInsertId()
		assert.Nil(t, err)

		// 手动update
		job.Name = "train"
		result, err = db.ExecContext(ctx, "update t_job_info set name=? where username=?", job.Name, job.Username)
		assert.Nil(t, err)
		rows, err := result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, rows, int64(1))

		// 手动delete
		result, err = db.ExecContext(ctx, "delete from t_job_info where username=?", job.Username)
		assert.Nil(t, err)
		rows, err = result.RowsAffected()
		assert.Nil(t, err)
		assert.Equal(t, rows, int64(1))

		var empty JobInfo
		err = db.GetContext(ctx, &empty, "select * from t_job_info where id=?", job.ID)
		assert.True(t, IsNoRowErr(err))
	})
}

type user struct {
	ID   int64  `db:"id"`
	Name string `db:"name"`
	Age  int    `db:"age"`
}

func (u user) TableName() string {
	return "t_test_tx"
}

func (u user) KeyName() string {
	return "id"
}

func TestTxRollback(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	ctx := context.TODO()
	db := Get(ctx, "test")
	MustExec(t, db, `CREATE TABLE t_test_tx(
		id    int          NOT NULL AUTO_INCREMENT,
		name  varchar(255) NOT NULL DEFAULT '',
		age   int          NOT NULL DEFAULT 0,
		PRIMARY KEY (id) 
	) ;`)
	defer MustExec(t, db, "drop table t_test_tx;")

	// 测试回滚
	t.Run("sqlx_transaction_rollback", func(t *testing.T) {
		tx, err := db.Beginx()
		if err != nil {
			t.Fatal(err)
		}

		// 事务1
		u := user{Name: "foo", Age: 100}
		result, err := tx.InsertContext(ctx, u)
		assert.Nil(t, err)
		u.ID, err = result.LastInsertId()
		assert.Nil(t, err)

		// 事务2
		err = func(ctx context.Context, conn *Tx) (err error) {
			u2 := user{Name: "bar", Age: 999}
			_, err = conn.InsertContext(ctx, u2)
			assert.Nil(t, err)
			return nil
		}(ctx, tx)

		// 回滚，向上抛 err
		err = tx.Rollback()
		assert.Nil(t, err)

		// rollback
		var empty user
		err = db.GetContext(ctx, &empty, "select * from t_test_tx where name = ?", "foo")
		assert.True(t, IsNoRowErr(err))

		err = db.GetContext(ctx, &empty, "select * from t_test_tx where name = ?", "bar")
		assert.True(t, IsNoRowErr(err))
	})
}

func TestTxCommit(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	ctx := context.TODO()
	db := Get(ctx, "test")
	MustExec(t, db, `CREATE TABLE t_test_tx(
		id    int          NOT NULL AUTO_INCREMENT,
		name  varchar(255) NOT NULL DEFAULT '',
		age   int          NOT NULL DEFAULT 0,
		PRIMARY KEY (id) 
	) ;`)
	defer MustExec(t, db, "drop table t_test_tx;")

	// 测试正常提交
	t.Run("sqlx_transaction_commit", func(t *testing.T) {
		tx, err := db.Beginx()
		if err != nil {
			t.Fatal(err)
		}

		defer func() {
			if p := recover(); p != nil {
				// 回滚，继续向上panic
				tx.Rollback()
				panic(p)
			} else if err != nil {
				// 回滚，向上抛 err
				tx.Rollback()
			} else {
				// 提交事务
				err = tx.Commit()
			}
		}()

		// 事务1
		u := user{Name: "foo", Age: 100}
		result, err := tx.InsertContext(ctx, u)
		assert.Nil(t, err)
		u.ID, err = result.LastInsertId()
		assert.Nil(t, err)

		// 事务2
		err = func(ctx context.Context, conn *Tx) (err error) {
			u := user{ID: u.ID, Name: "bar", Age: 999}
			result, err := conn.UpdateContext(ctx, u)
			if err != nil {
				return
			}

			affect, err := result.RowsAffected()
			if err != nil {
				return err
			}

			if affect < 1 {
				err = fmt.Errorf("no affect")
			}

			return
		}(ctx, tx)
		assert.Nil(t, err)

		// 事务n...

		return
	})
}

// TestClose 测试关闭连接
// 📢📢📢: 不要在此case之后调用`Get(ctx, "test")`
func TestClose(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}

	ctx := context.TODO()
	db := Get(ctx, "test")
	err := db.Ping()
	assert.Nil(t, err)

	err = Close()
	assert.Nil(t, err)

	err = db.Ping()
	assert.NotNil(t, err)
}
