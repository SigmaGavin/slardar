package sqlx

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"gitlab.hobot.cc/aidi/slardar/env"
	"gitlab.hobot.cc/aidi/slardar/log"
	"gitlab.hobot.cc/aidi/slardar/nacos"

	"github.com/jmoiron/sqlx"
	"github.com/jmoiron/sqlx/reflectx"
	"github.com/stretchr/testify/assert"
)

var mysqldb *DB

func init() {
	Connect()
}

func Connect() {
	// 模拟设置环境变量
	os.Setenv("APP_NAME", "test_app")
	os.Setenv("AITC_MODE", "dev")
	// TODO 设置环境变量
	env.Init()
	log.Init()

	// 非yaml格式可以conf对象为空，通过Get()方式获取配置
	nacos.Init("test", "DEFAULT_GROUP", "a.toml", "config", nil)
	ctx := context.TODO()
	mysqldb = Get(ctx, "test")
}

type Schema struct {
	create string
	drop   string
}

func (s Schema) MySQL() (string, string, string) {
	return strings.Replace(s.create, `"`, `"`, -1), s.drop, `now()`
}

var defaultSchema = Schema{
	create: `
CREATE TABLE person (
	first_name text,
	last_name text,
	email text,
	added_at timestamp default now()
);
CREATE TABLE place (
	country text,
	city text NULL,
	telcode integer
);
CREATE TABLE capplace (
	COUNTRY text,
	CITY    text NULL,
	TELCODE integer
);
CREATE TABLE nullperson (
    first_name text NULL,
    last_name text NULL,
    email text NULL
);
CREATE TABLE employees (
	name text,
	id integer,
	boss_id integer
);

`,
	drop: `
drop table person;
drop table place;
drop table capplace;
drop table nullperson;
drop table employees;
`,
}

type Person struct {
	FirstName string `db:"first_name"`
	LastName  string `db:"last_name"`
	Email     string
	AddedAt   time.Time `db:"added_at"`
}

type Person2 struct {
	FirstName sql.NullString `db:"first_name"`
	LastName  sql.NullString `db:"last_name"`
	Email     sql.NullString
}

type Place struct {
	Country string
	City    sql.NullString
	TelCode int
}

type PlacePtr struct {
	Country string
	City    *string
	TelCode int
}

type PersonPlace struct {
	Person
	Place
}

type PersonPlacePtr struct {
	*Person
	*Place
}

type EmbedConflict struct {
	FirstName string `db:"first_name"`
	Person
}

type SliceMember struct {
	Country   string
	City      sql.NullString
	TelCode   int
	People    []Person `db:"-"`
	Addresses []Place  `db:"-"`
}

type CPlace Place

func MultiExec(t *testing.T, e sqlx.Execer, query string) {
	stmts := strings.Split(query, ";\n")
	if len(strings.Trim(stmts[len(stmts)-1], "\n\t\r")) == 0 {
		stmts = stmts[:len(stmts)-1]
	}

	for _, s := range stmts {
		_, err := e.Exec(s)
		assert.Nil(t, err)
	}
}

func RunWithSchema(schema Schema, t *testing.T, test func(db *DB, t *testing.T, now string)) {
	runner := func(db *DB, t *testing.T, create string, drop string, now string) {
		defer func() {
			MultiExec(t, db, drop)
		}()

		MultiExec(t, db, create)
		test(db, t, now)
	}

	create, drop, now := schema.MySQL()
	runner(mysqldb, t, create, drop, now)
}

func loadDefaultFixture(db *DB, t *testing.T) {
	tx := db.MustBegin()
	tx.MustExec(tx.Rebind("INSERT INTO person(first_name, last_name, email) VALUES (?, ?, ?)"), "Jason", "Moiron", "foo@horizon.ai")
	tx.MustExec(tx.Rebind("INSERT INTO person(first_name, last_name, email) VALUES (?, ?, ?)"), "John", "Doe", "bar@horizon.ai")

	tx.MustExec(tx.Rebind("INSERT INTO place(country, city, telcode) VALUES (?, ?, ?)"), "United States", "New York", "1")
	tx.MustExec(tx.Rebind("INSERT INTO place(country, city, telcode) VALUES (?, ?, ?)"), "China", "Hong Kong", "852")
	tx.MustExec(tx.Rebind("INSERT INTO place(country, telcode) VALUES (?, ?)"), "Singapore", "65")

	tx.MustExec(tx.Rebind("INSERT INTO capplace(`COUNTRY`, `TELCODE`) VALUES (?, ?)"), "Sarf Efrica", "27")

	tx.MustExec(tx.Rebind("INSERT INTO employees(name, id) VALUES (?, ?)"), "Peter", "4444")
	tx.MustExec(tx.Rebind("INSERT INTO employees(name, id, boss_id) VALUES (?, ?, ?)"), "Joe", "1", "4444")
	tx.MustExec(tx.Rebind("INSERT INTO employees(name, id, boss_id) VALUES (?, ?, ?)"), "Martin", "2", "4444")

	tx.Commit()
}

func TestMissingNames(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		type PersonPlus struct {
			FirstName string `db:"first_name"`
			LastName  string `db:"last_name"`
			Email     string
		}

		// first_name text,
		// last_name  text,
		// email      text,
		// added_at   timestamp default now()

		pps := []PersonPlus{}
		err := db.Select(&pps, "SELECT * FROM person")
		if err == nil {
			t.Error("Expected missing name from Select to fail, but it did not.")
		}

		pp := PersonPlus{}
		err = db.Get(&pp, "SELECT * FROM person LIMIT 1")
		if err == nil {
			t.Error("Expected missing name Get to fail, but it did not.")
		}

		pps = []PersonPlus{}
		rows, err := db.Query("SELECT * FROM person LIMIT 1")
		if err != nil {
			t.Fatal(err)
		}
		rows.Next()

		err = sqlx.StructScan(rows, &pps)
		if err == nil {
			t.Error("Expected missing name in StructScan to fail, but it did not.")
		}
		rows.Close()

		// 这里的safe是针对MySQL查询出来的列在结构体中不存在的情况
		// try various things with unsafe set
		db = &DB{db.Unsafe()}
		pps = []PersonPlus{}
		err = db.Select(&pps, "SELECT * FROM person")
		assert.Nil(t, err)

		pp = PersonPlus{}
		err = db.Get(&pp, "SELECT * FROM person LIMIT 1")
		assert.Nil(t, err)

		pps = []PersonPlus{}
		rowsx, err := db.Queryx("SELECT * FROM person LIMIT 1")
		assert.Nil(t, err)

		rowsx.Next()
		err = sqlx.StructScan(rowsx, &pps)
		assert.Nil(t, err)
		rowsx.Close()

		nstmt, err := db.PrepareNamed(`SELECT * FROM person WHERE first_name != :name`)
		assert.Nil(t, err)

		pps = []PersonPlus{}
		err = nstmt.Select(&pps, map[string]interface{}{"name": "Jason"})
		assert.Nil(t, err)
		assert.Equal(t, len(pps), 1)
	})
}

func TestEmbeddedStructs(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type Loop1 struct{ Person }
	type Loop2 struct{ Loop1 }
	type Loop3 struct{ Loop2 }

	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		// Warning: 在连接数据库的时候，因为做了时间的自动转换，需要在dsn中指定自动解析时间参数 ?parseTime=true
		per := []Person{}
		err := db.Select(&per, "SELECT * FROM person")
		assert.Nil(t, err)
		fmt.Println(per[0].AddedAt.Format(time.RFC3339))

		peopleAndPlaces := []PersonPlace{}
		err = db.Select(
			&peopleAndPlaces,
			`SELECT person.*, place.* FROM
             person natural join place`)
		if err != nil {
			t.Fatal(err)
		}

		for _, pp := range peopleAndPlaces {
			assert.NotEqual(t, len(pp.Person.FirstName), 0)
			assert.NotEqual(t, len(pp.Place.Country), 0)
		}

		rows, err := db.Queryx(`SELECT person.*, place.* FROM person natural join place`)
		assert.Nil(t, err)

		perp := PersonPlace{}
		rows.Next()
		err = rows.StructScan(&perp)
		assert.Nil(t, err)

		assert.NotEqual(t, len(perp.Person.FirstName), 0)
		assert.NotEqual(t, len(perp.Place.Country), 0)
		rows.Close()

		peopleAndPlacesPtrs := []PersonPlacePtr{}
		err = db.Select(&peopleAndPlacesPtrs, `SELECT person.*, place.* FROM person natural join place`)
		assert.Nil(t, err)

		for _, pp := range peopleAndPlacesPtrs {
			assert.NotEqual(t, len(pp.Person.FirstName), 0)
			assert.NotEqual(t, len(pp.Place.Country), 0)
		}

		l3s := []Loop3{}
		err = db.Select(&l3s, `SELECT * FROM person`)
		assert.Nil(t, err)

		for _, l3 := range l3s {
			assert.NotEqual(t, len(l3.Loop2.Loop1.Person.FirstName), 0)
		}

		ec := []EmbedConflict{}
		err = db.Select(&ec, `SELECT * FROM person`)
		assert.Nil(t, err)
	})
}

func TestJoinQuery(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type Employee struct {
		Name   string
		ID     int64
		BossID sql.NullInt64 `db:"boss_id"`
	}
	type Boss Employee

	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		var employees []struct {
			Employee
			Boss `db:"boss"`
		}

		err := db.Select(&employees, `SELECT employees.*, boss.id "boss.id", boss.name "boss.name" 
				FROM employees JOIN employees AS boss ON employees.boss_id = boss.id`)
		assert.Nil(t, err)

		for _, em := range employees {
			assert.NotEqual(t, em.Employee.Name, 0)
			assert.Equal(t, em.Employee.BossID.Int64, em.Boss.ID)
		}
	})
}

func TestJoinQueryNamedPointerStructs(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type Employee struct {
		Name   string
		ID     int64
		BossID sql.NullInt64 `db:"boss_id"`
	}
	type Boss Employee

	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		var employees []struct {
			Emp1  *Employee `db:"emp1"`
			Emp2  *Employee `db:"emp2"`
			*Boss `db:"boss"`
		}

		err := db.Select(&employees, `SELECT emp.name "emp1.name", emp.id "emp1.id", emp.boss_id "emp1.boss_id",
				emp.name "emp2.name", emp.id "emp2.id", emp.boss_id "emp2.boss_id", 
       			boss.id "boss.id", boss.name "boss.name" 
				FROM employees AS emp JOIN employees AS boss ON emp.boss_id = boss.id`)
		assert.Nil(t, err)

		for _, em := range employees {
			assert.NotEqual(t, em.Emp1.Name, 0)
			assert.NotEqual(t, em.Emp2.Name, 0)

			assert.Equal(t, em.Emp1.BossID.Int64, em.Boss.ID)
			assert.Equal(t, em.Emp2.BossID.Int64, em.Boss.ID)
		}
	})
}

func TestSelectSliceMapTime(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		rows, err := db.Queryx("SELECT * FROM person")
		assert.Nil(t, err)

		for rows.Next() {
			_, err = rows.SliceScan()
			assert.Nil(t, err)
		}

		rows, err = db.Queryx("SELECT * FROM person")
		assert.Nil(t, err)

		for rows.Next() {
			m := map[string]interface{}{}
			err = rows.MapScan(m)
			assert.Nil(t, err)
		}
	})
}

func TestNilReceiver(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		var p *Person
		err := db.Get(p, "SELECT * FROM person LIMIT 1")
		assert.NotNil(t, err)

		var pp *[]Person
		err = db.Select(pp, "SELECT * FROM person")
		assert.NotNil(t, err)
	})
}

func TestNamedQuery(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		create: `
				CREATE TABLE place(id integer PRIMARY KEY, name text NULL);
				CREATE TABLE person(first_name text NULL, last_name text NULL, email text NULL);
				CREATE TABLE placeperson(first_name text NULL, last_name text NULL, email text NULL, place_id integer NULL);
				CREATE TABLE jsperson(FIRST text NULL, last_name text NULL, EMAIL text NULL);
				`,
		drop: `
				drop table person;
				drop table jsperson;
				drop table place;
				drop table placeperson;
			`,
	}

	RunWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type Person struct {
			FirstName sql.NullString `db:"first_name"`
			LastName  sql.NullString `db:"last_name"`
			Email     sql.NullString
		}

		p := Person{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "doe", Valid: true},
			Email:     sql.NullString{String: "ben@doe.com", Valid: true},
		}

		q1 := `INSERT INTO person (first_name, last_name, email) VALUES (:first_name, :last_name, :email)`
		_, err := db.NamedExec(q1, p)
		assert.Nil(t, err)

		p2 := &Person{}
		rows, err := db.NamedQuery("SELECT * FROM person WHERE first_name=:first_name", p)
		assert.Nil(t, err)
		for rows.Next() {
			err = rows.StructScan(p2)
			assert.Nil(t, err)

			assert.Equal(t, p2.FirstName.String, "ben")
			assert.Equal(t, p2.LastName.String, "doe")
		}

		old := *db.Mapper

		type JSONPerson struct {
			FirstName sql.NullString `json:"FIRST"`
			LastName  sql.NullString `json:"last_name"`
			Email     sql.NullString
		}

		jp := JSONPerson{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "smith", Valid: true},
			Email:     sql.NullString{String: "ben@smith.com", Valid: true},
		}

		db.Mapper = reflectx.NewMapperFunc("json", strings.ToUpper)

		pdb := func(s string, db *DB) string {
			if db.DriverName() == "mysql" {
				return strings.Replace(s, `"`, "`", -1)
			}
			return s
		}

		q1 = `INSERT INTO jsperson(FIRST, last_name, EMAIL) VALUES (:FIRST, :last_name, :EMAIL)`
		_, err = db.NamedExec(pdb(q1, db), jp)
		assert.Nil(t, err)

		check := func(t *testing.T, rows *sqlx.Rows) {
			jp = JSONPerson{}

			for rows.Next() {
				err = rows.StructScan(&jp)
				assert.Nil(t, err)
				assert.Equal(t, jp.FirstName.String, "ben")
				assert.Equal(t, jp.LastName.String, "smith")
				assert.Equal(t, jp.Email.String, "ben@smith.com")
			}
		}

		ns, err := db.PrepareNamed(pdb(`SELECT * FROM jsperson WHERE FIRST=:FIRST AND last_name=:last_name AND EMAIL=:EMAIL`, db))
		assert.Nil(t, err)
		rows, err = ns.Queryx(jp)
		assert.Nil(t, err)
		check(t, rows)

		rows, err = db.NamedQuery(pdb(`SELECT * FROM jsperson WHERE FIRST=:FIRST AND last_name=:last_name AND EMAIL=:EMAIL`, db), jp)
		assert.Nil(t, err)
		check(t, rows)

		db.Mapper = &old

		type Place struct {
			ID   int            `db:"id"`
			Name sql.NullString `db:"name"`
		}

		type PlacePerson struct {
			FirstName sql.NullString `db:"first_name"`
			LastName  sql.NullString `db:"last_name"`
			Email     sql.NullString
			Place     Place `db:"place"`
		}

		pl := Place{Name: sql.NullString{String: "myplace", Valid: true}}
		pp := PlacePerson{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "doe", Valid: true},
			Email:     sql.NullString{String: "ben@doe.com", Valid: true},
		}

		q2 := `INSERT INTO place(id, name) VALUES (1, :name)`
		_, err = db.NamedQuery(q2, pl)
		assert.Nil(t, err)

		id := 1
		pp.Place.ID = id
		q3 := `INSERT INTO placeperson (first_name, last_name, email, place_id) VALUES (:first_name, :last_name, :email, :place.id)`
		_, err = db.NamedExec(q3, pp)
		assert.Nil(t, err)

		pp2 := &PlacePerson{}
		rows, err = db.NamedQuery(`SELECT first_name, last_name, email, place.id AS "place.id", place.name AS "place.name"
					FROM placeperson INNER JOIN place ON place.id = placeperson.place_id WHERE place.id=:place.id`, pp)
		assert.Nil(t, err)

		for rows.Next() {
			err = rows.StructScan(pp2)
			assert.Nil(t, err)

			assert.Equal(t, pp2.FirstName.String, "ben")
			assert.Equal(t, pp2.LastName.String, "doe")
			assert.Equal(t, pp2.Place.Name.String, "myplace")
			assert.Equal(t, pp2.Place.ID, pp.Place.ID)
		}
	})
}

func TestNilInserts(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		create: `CREATE TABLE tt (id integer, value text NULL DEFAULT NULL);`,
		drop:   "drop table tt;",
	}

	RunWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type TT struct {
			ID    int
			Value *string
		}

		var v, v2 TT
		r := db.Rebind

		db.MustExec(r(`INSERT INTO tt(id) VALUES (1)`))
		db.Get(&v, r(`SELECT * FROM tt`))

		assert.Equal(t, v.ID, 1)
		assert.Nil(t, v.Value)

		v.ID = 2
		db.NamedExec(`INSERT INTO tt(id, value ) VALUES (:id, :value)`, v)
		db.Get(&v2, r(`SELECT * FROM tt WHERE id=2`))

		assert.Equal(t, v.ID, v2.ID)
		assert.Nil(t, v2.Value)
	})
}

func TestScanError(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		create: `CREATE TABLE kv (k text, v integer);`,
		drop:   `drop table kv;`,
	}

	RunWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type WrongTypes struct {
			K int
			V string
		}

		_, err := db.Exec(db.Rebind("INSERT INTO kv (k, v) VALUES (?, ?)"), "hi", 1)
		assert.Nil(t, err)

		rows, err := db.Queryx("SELECT * FROM kv")
		assert.Nil(t, err)

		for rows.Next() {
			var wt WrongTypes
			err := rows.StructScan(&wt)
			assert.NotNil(t, err)
		}
	})
}

func TestMultiInsert(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		q := db.Rebind(`INSERT INTO employees (name, id) VALUES (?, ?), (?, ?)`)
		db.MustExec(q, "name1", 400, "name2", 500)
	})
}

func TestUsage(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		slicemembers := []SliceMember{}
		err := db.Select(&slicemembers, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		people := []Person{}
		err = db.Select(&people, "SELECT * FROM person ORDER BY first_name ASC")
		assert.Nil(t, err)

		jason, john := people[0], people[1]
		assert.Equal(t, jason.FirstName, "Jason")
		assert.Equal(t, jason.LastName, "Moiron")
		assert.Equal(t, jason.Email, "foo@horizon.ai")

		assert.Equal(t, john.FirstName, "John")
		assert.Equal(t, john.LastName, "Doe")
		assert.Equal(t, john.Email, "bar@horizon.ai")

		jason = Person{}
		err = db.Get(&jason, db.Rebind("SELECT * FROM person WHERE first_name=?"), "Jason")
		assert.Nil(t, err)
		assert.Equal(t, jason.FirstName, "Jason")

		err = db.Get(&jason, db.Rebind("SELECT * FROM person WHERE first_name=?"), "Foobar")
		assert.Equal(t, err, sql.ErrNoRows)

		stmt1, err := db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)

		jason = Person{}
		row := stmt1.QueryRowx("DoesNotExist")
		row.Scan(&jason)
		row = stmt1.QueryRowx("DoesNotExist")
		row.Scan(&jason)

		err = stmt1.Get(&jason, "DoesNotExist User")
		assert.NotNil(t, err)

		err = stmt1.Get(&jason, "DoesNotExist User 2")
		assert.NotNil(t, err)

		stmt2, err := db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)

		jason = Person{}
		tx, err := db.Beginx()
		assert.Nil(t, err)
		tstmt2 := tx.Stmtx(stmt2)
		row2 := tstmt2.QueryRowx("Jason")
		err = row2.StructScan(&jason)
		assert.Nil(t, err)
		tx.Commit()

		places := []*Place{}
		err = db.Select(&places, "SELECT telcode FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		usa, singsing, honkers := places[0], places[1], places[2]
		assert.Equal(t, usa.TelCode, 1)
		assert.Equal(t, honkers.TelCode, 852)
		assert.Equal(t, singsing.TelCode, 65)

		placesptr := []PlacePtr{}
		err = db.Select(&placesptr, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		places2 := []Place{}
		err = db.Select(&places2, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		usa, singsing, honkers = &places2[0], &places2[1], &places2[2]
		p := Place{}
		err = db.Select(&p, "SELECT * FROM place ORDER BY telcode ASC")
		assert.NotNil(t, err)

		pl := []Place{}
		err = db.Select(pl, "SELECT * FROM place ORDER BY telcode ASC")
		assert.NotNil(t, err)

		assert.Equal(t, usa.TelCode, 1)
		assert.Equal(t, honkers.TelCode, 852)
		assert.Equal(t, singsing.TelCode, 65)

		stmt, err := db.Preparex(db.Rebind("SELECT country, telcode FROM place WHERE telcode > ? ORDER BY telcode ASC"))
		assert.Nil(t, err)

		places = []*Place{}
		err = stmt.Select(&places, 10)
		assert.Nil(t, err)
		assert.Equal(t, len(places), 2)

		singsing, honkers = places[0], places[1]
		assert.Equal(t, singsing.TelCode, 65)
		assert.Equal(t, honkers.TelCode, 852)

		rows, err := db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		place := Place{}
		for rows.Next() {
			err = rows.StructScan(&place)
			assert.Nil(t, err)
		}

		rows, err = db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		m := map[string]interface{}{}
		for rows.Next() {
			err = rows.MapScan(m)
			assert.Nil(t, err)

			_, ok := m["country"]
			assert.True(t, ok)
		}

		rows, err = db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		for rows.Next() {
			s, err := rows.SliceScan()
			assert.Nil(t, err)
			assert.Equal(t, len(s), 3)
		}

		_, err = db.NamedExec("INSERT INTO person (first_name, last_name, email) VALUES (:first, :last, :email)", map[string]interface{}{
			"first": "Bin",
			"last":  "Smuth",
			"email": "bensmith@allblacks.nz",
		})
		assert.Nil(t, err)

		rows, err = db.NamedQuery("SELECT * FROM person WHERE first_name=:first", map[string]interface{}{"first": "Bin"})
		assert.Nil(t, err)
		ben := &Person{}
		for rows.Next() {
			err = rows.StructScan(ben)
			assert.Nil(t, err)

			assert.Equal(t, ben.FirstName, "Bin")
			assert.Equal(t, ben.LastName, "Smuth")
		}

		ben.FirstName = "Ben"
		ben.LastName = "Smith"
		ben.Email = "binsmuth@allblacks.nz"
		_, err = db.NamedExec("INSERT INTO person (first_name, last_name, email) VALUES (:first_name, :last_name, :email)", ben)
		assert.Nil(t, err)

		rows, err = db.NamedQuery("SELECT * FROM person WHERE first_name=:first_name", ben)
		assert.Nil(t, err)
		for rows.Next() {
			err = rows.StructScan(ben)
			assert.Nil(t, err)

			assert.Equal(t, ben.FirstName, "Ben")
			assert.Equal(t, ben.LastName, "Smith")
		}

		person := &Person{}
		err = db.Get(person, "SELECT * FROM person WHERE first_name=$1", "does-not-exist")
		assert.NotNil(t, err)

		stmt, err = db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)
		rows, err = stmt.Queryx("Ben")
		assert.Nil(t, err)
		for rows.Next() {
			err = rows.StructScan(ben)
			assert.Nil(t, err)

			assert.Equal(t, ben.FirstName, "Ben")
			assert.Equal(t, ben.LastName, "Smith")
		}

		john = Person{}
		stmt, err = db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)
		err = stmt.Get(&john, "John")
		assert.Nil(t, err)

		db.MapperFunc(strings.ToUpper)
		rsa := CPlace{}
		err = db.Get(&rsa, "SELECT * FROM capplace;")
		assert.Nil(t, err)
		db.MapperFunc(strings.ToLower)

		dbCopy := sqlx.NewDb(db.DB.DB, db.DriverName())
		dbCopy.MapperFunc(strings.ToUpper)
		err = dbCopy.Get(&rsa, "SELECT * FROM capplace;")
		assert.Nil(t, err)

		err = db.Get(&rsa, "SELECT * FROM cappplace;")
		assert.NotNil(t, err)

		rows, err = db.Queryx("SELECT email FROM person ORDER BY email ASC;")
		assert.Nil(t, err)
		// ignore scan

		var count int
		err = db.Get(&count, "SELECT count(*) FROM person;")
		assert.Nil(t, err)

		var addedAt time.Time
		err = db.Get(&addedAt, "SELECT added_at FROM person LIMIT 1;")
		assert.Nil(t, err)

		var addedAts []time.Time
		err = db.Select(&addedAts, "SELECT added_at FROM person;")
		assert.Nil(t, err)

		var pcount *int
		err = db.Get(&pcount, "SELECT count(*) FROM person;")
		assert.Nil(t, err)
		assert.Equal(t, *pcount, count)

		sdest := []string{}
		err = db.Select(&sdest, "SELECT first_name FROM person ORDER BY first_name ASC;")
		assert.Nil(t, err)

		expected := []string{"Ben", "Bin", "Jason", "John"}
		for i, got := range sdest {
			assert.Equal(t, got, expected[i])
		}

		var nsdest []sql.NullString
		err = db.Select(&nsdest, "SELECT city FROM place ORDER BY city ASC")
		assert.Nil(t, err)
		assert.Equal(t, nsdest[0].String, "")
		assert.Equal(t, nsdest[1].String, "Hong Kong")
		assert.Equal(t, nsdest[2].String, "New York")
	})
}

type Product struct {
	ProductID int
}

// TestRebind sqlx rebind test
func TestRebind(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	q1 := `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	q2 := `INSERT INTO foo(a, b, c) VALUES(?, ?, "foo"), ("Hi", ?, ?)`

	s1 := sqlx.Rebind(sqlx.DOLLAR, q1)
	s2 := sqlx.Rebind(sqlx.DOLLAR, q2)

	if s1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)` {
		t.Errorf("q1 failed")
	}

	if s2 != `INSERT INTO foo(a, b, c) VALUES($1, $2, "foo"), ("Hi", $3, $4)` {
		t.Errorf("q2 failed")
	}

	s1 = sqlx.Rebind(sqlx.AT, q1)
	s2 = sqlx.Rebind(sqlx.AT, q2)

	if s1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10)` {
		t.Errorf("q1 failed")
	}

	if s2 != `INSERT INTO foo(a, b, c) VALUES(@p1, @p2, "foo"), ("Hi", @p3, @p4)` {
		t.Errorf("q2 failed")
	}

	s1 = sqlx.Rebind(sqlx.NAMED, q1)
	s2 = sqlx.Rebind(sqlx.NAMED, q2)

	if s1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(:arg1, :arg2, :arg3, :arg4, :arg5, :arg6, :arg7, :arg8, :arg9, :arg10)` {
		t.Errorf("q1 failed")
	}

	if s2 != `INSERT INTO foo(a, b, c) VALUES(:arg1, :arg2, "foo"), ("Hi", :arg3, :arg4)` {
		t.Errorf("q2 failed")
	}
}

type PropertyMap map[string]string

type Message struct {
	Text       string      `db:"string"`
	Properties PropertyMap `db:"properties"`
}

func (p PropertyMap) Value() (driver.Value, error) {
	if len(p) == 0 {
		return nil, nil
	}

	return json.Marshal(p)
}

func (p PropertyMap) Scan(src interface{}) error {
	v := reflect.ValueOf(src)
	if !v.IsValid() || v.CanAddr() && v.IsNil() {
		return nil
	}

	switch ts := src.(type) {
	case []byte:
		return json.Unmarshal(ts, &p)
	case string:
		return json.Unmarshal([]byte(ts), &p)
	default:
		return fmt.Errorf("could not decode type: %T -> %T", src, p)
	}
}

func TestEmbeddedMaps(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		create: `CREATE TABLE message(string text, properties text);`,
		drop:   `drop table message;`,
	}

	RunWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		messages := []Message{
			{"Hello World", PropertyMap{"one": "1", "two": "2"}},
			{"Thanks, Joy", PropertyMap{"pull": "request"}},
		}

		q1 := `INSERT INTO message(string, properties) VALUES (:string, :properties);`
		for _, m := range messages {
			_, err := db.NamedExec(q1, m)
			if err != nil {
				t.Fatal(err)
			}
		}

		var count int
		err := db.Get(&count, "SELECT count(*) FROM message")
		if err != nil {
			t.Fatal(err)
		}

		if count != len(messages) {
			t.Fatalf("Expected %d message in DB, found %d", len(messages), count)
		}

		var m Message
		err = db.Get(&m, "SELECT * FROM message LIMIT 1;")
		if err != nil {
			t.Fatal(err)
		}
		if m.Properties == nil {
			t.Fatal("Expected m.Properties to not be nil, but it was.")
		}
	})
}

// TestAlias
// this test actually tests for a bug in database/sql:
//   https://github.com/golang/go/issues/13905
func TestAlias(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type mybyte []byte

	type Var struct{ Raw json.RawMessage }
	type Var2 struct{ Raw []byte }
	type Var3 struct{ Raw mybyte }

	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		var err error

		var v, q Var
		if err = db.Get(&v, `SELECT '{"a": "b"}' AS raw`); err != nil {
			t.Fatal(err)
		}
		if err = db.Get(&q, `SELECT 'null' AS raw`); err != nil {
			t.Fatal(err)
		}

		var v2, q2 Var2
		if err = db.Get(&v2, `SELECT '{"a": "b"}' AS raw`); err != nil {
			t.Fatal(err)
		}
		if err = db.Get(&q2, `SELECT 'null' AS raw`); err != nil {
			t.Fatal(err)
		}

		var v3, q3 Var3
		if err = db.QueryRow(`SELECT '{"a":"b"}' AS raw`).Scan(&v3.Raw); err != nil {
			t.Fatal(err)
		}
		if err = db.QueryRow(`SELECT '{"c":"d"}' AS raw`).Scan(&q3.Raw); err != nil {
			t.Fatal(err)
		}
	})
}

func TestIn(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type tr struct {
		q    string
		args []interface{}
		c    int
	}

	tests := []tr{
		{"SELECT * FROM foo WHERE x=? AND v in (?) AND y=?",
			[]interface{}{"foo", []int{0, 5, 7, 2, 9}, "bar"}, 7},
		{"SELECT * FROM foo WHERE x in (?)",
			[]interface{}{[]int{1, 2, 3, 4, 5, 6, 7, 8}}, 8},
		{"SELECT * FROM foo WHERE x=? AND y in (?)",
			[]interface{}{[]byte("foo"), []int{0, 5, 3}}, 4},
		{"SELECT * FROM foo WHERE x=? AND y IN (?)",
			[]interface{}{sql.NullString{Valid: false}, []string{"a", "b"}}, 3},
	}

	for _, test := range tests {
		q, a, err := sqlx.In(test.q, test.args...)
		if err != nil {
			t.Error(err)
		}

		if len(a) != test.c {
			t.Errorf("expected %d args, but got %d (%+v)", test.c, len(a), a)
		}

		if strings.Count(q, "?") != test.c {
			t.Errorf("expected %d bindVars, got %d", test.c, strings.Count(q, "?"))
		}
	}

	{
		orig := "SELECT * FROM foo WHERE x= ? AND y = ?"
		q, a, err := sqlx.In(orig, "foo", "bar", "baz")
		if err != nil {
			t.Error(err)
		}

		if len(a) != 3 {
			t.Errorf("Expected 3 args, but got %d (%+v)", len(a), a)
		}
		if q != orig {
			t.Error("Expected unchanged query.")
		}
	}

	tests = []tr{
		{"SELECT * FROM foo WHERE x=? AND y=?",
			[]interface{}{"foo", []int{1, 2, 3}, "bar"}, 0},
		{"SELECT * FROM foo WHERE x=?",
			[]interface{}{[]int{}}, 0},
		{"SELECT * FROM foo WHERE x=? AND y in (?)",
			[]interface{}{[]int{1, 2, 3}}, 0},
	}

	for _, test := range tests {
		_, _, err := sqlx.In(test.q, test.args...)
		if err == nil {
			t.Error("Expected an error, but got nil.")
		}
	}

	RunWithSchema(defaultSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultFixture(db, t)

		telcodes := []int{852, 65}
		q := "SELECT * FROM place WHERE telcode IN(?) ORDER BY telcode"
		query, args, err := sqlx.In(q, telcodes)
		if err != nil {
			t.Error(err)
		}

		query = db.Rebind(query)
		places := []Place{}
		err = db.Select(&places, query, args...)
		if err != nil {
			t.Error(err)
		}
		if len(places) != 2 {
			t.Fatalf("Expecting 2 results, got %d", len(places))
		}

		if places[0].TelCode != 65 {
			t.Errorf("Expecting singapore first, but got %#v", places[0])
		}

		if places[1].TelCode != 852 {
			t.Errorf("Expecting hong kong second, but got %#v", places[1])
		}
	})
}

func TestEmbeddedLiterals(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		create: `CREATE TABLE x(k text);`,
		drop:   `drop table x;`,
	}

	RunWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type t1 struct {
			K *string
		}

		type t2 struct {
			Inline struct{ F string }
			K      *string
		}

		db.MustExec(db.Rebind("INSERT INTO x(k) VALUES (?), (?), (?);"), "one", "two", "three")

		target := t1{}
		err := db.Get(&target, db.Rebind("SELECT * FROM x WHERE k = ?"), "one")
		if err != nil {
			t.Error(err)
		}
		if *target.K != "one" {
			t.Error("Expected target.K to be `one`, got ", target.K)
		}

		target2 := t2{}
		err = db.Get(&target2, db.Rebind("SELECT * FROM x WHERE k = ?"), "one")
		if err != nil {
			t.Error(err)
		}
		if *target2.K != "one" {
			t.Errorf("Expected target2.K to be `one`, got `%v`", target2.K)
		}
	})
}

func TestCloseAll(t *testing.T) {
	if err := CloseAll(); err != nil {
		t.Errorf("close all failed err: %s", err)
	}
}
