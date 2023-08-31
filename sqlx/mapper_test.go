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
	createSQL string
	dropSQL   string
}

func (s Schema) TestDataSQL() (string, string, string) {
	return strings.Replace(s.createSQL, `"`, `"`, -1), s.dropSQL, `now()`
}

var defaultTestSchema = Schema{
	createSQL: `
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
	dropSQL: `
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

type Place struct {
	Country string
	City    sql.NullString
	TelCode int
}

type Person2 struct {
	FirstName sql.NullString `db:"first_name"`
	LastName  sql.NullString `db:"last_name"`
	Email     sql.NullString
}

type PersonPlace struct {
	Person
	Place
}

type PlacePtr struct {
	Country string
	City    *string
	TelCode int
}

type EmbedConflict struct {
	FirstName string `db:"first_name"`
	Person
}

type PersonPlacePtr struct {
	*Person
	*Place
}

type SliceMember struct {
	Country   string
	City      sql.NullString
	TelCode   int
	People    []Person `db:"-"`
	Addresses []Place  `db:"-"`
}

type CPlace Place

func ExecMultiQuery(t *testing.T, e sqlx.Execer, querySQL string) {
	stmts := strings.Split(querySQL, ";\n")
	if len(strings.Trim(stmts[len(stmts)-1], "\n\t\r")) == 0 {
		stmts = stmts[:len(stmts)-1]
	}

	for _, subQuery := range stmts {
		_, err := e.Exec(subQuery)
		assert.Nil(t, err)
	}
}

func RunTestWithSchema(schema Schema, t *testing.T, testFunc func(db *DB, t *testing.T, now string)) {
	runner := func(db *DB, t *testing.T, create string, drop string, now string) {
		defer func() {
			ExecMultiQuery(t, db, drop)
		}()

		ExecMultiQuery(t, db, create)
		testFunc(db, t, now)
	}

	create, drop, now := schema.TestDataSQL()
	runner(mysqldb, t, create, drop, now)
}

func loadDefaultTestData(db *DB, t *testing.T) {
	tx := db.MustBegin()
	tx.MustExec(
		tx.Rebind("INSERT INTO person(first_name, last_name, email) VALUES (?, ?, ?)"), "Jason", "Moiron", "foo@horizon.ai")
	tx.MustExec(
		tx.Rebind("INSERT INTO person(first_name, last_name, email) VALUES (?, ?, ?)"), "John", "Doe", "bar@horizon.ai")

	tx.MustExec(
		tx.Rebind("INSERT INTO place(country, city, telcode) VALUES (?, ?, ?)"), "United States", "New York", "1")
	tx.MustExec(
		tx.Rebind("INSERT INTO place(country, city, telcode) VALUES (?, ?, ?)"), "China", "Hong Kong", "852")
	tx.MustExec(
		tx.Rebind("INSERT INTO place(country, telcode) VALUES (?, ?)"), "Singapore", "65")

	tx.MustExec(
		tx.Rebind("INSERT INTO capplace(`COUNTRY`, `TELCODE`) VALUES (?, ?)"), "Sarf Efrica", "27")

	tx.MustExec(
		tx.Rebind("INSERT INTO employees(name, id) VALUES (?, ?)"), "Peter", "4444")
	tx.MustExec(
		tx.Rebind("INSERT INTO employees(name, id, boss_id) VALUES (?, ?, ?)"), "Joe", "1", "4444")
	tx.MustExec(
		tx.Rebind("INSERT INTO employees(name, id, boss_id) VALUES (?, ?, ?)"), "Martin", "2", "4444")

	tx.Commit()
}

func TestMissingNames(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		type PersonPlus struct {
			FirstName string `db:"first_name"`
			LastName  string `db:"last_name"`
			Email     string
		}

		personPlusList := []PersonPlus{}
		err := db.Select(&personPlusList, "SELECT * FROM person")
		assert.Nil(t, err)

		pp := PersonPlus{}
		err = db.Get(&pp, "SELECT * FROM person LIMIT 1")
		assert.Nil(t, err)

		personPlusList = []PersonPlus{}
		rows, err := db.Query("SELECT * FROM person LIMIT 1")
		if err != nil {
			t.Fatal(err)
		}
		rows.Next()

		err = sqlx.StructScan(rows, &personPlusList)
		if err == nil {
			t.Error("Expected missing name  err in StructScan to fail, but it did not.")
		}
		rows.Close()
	})
}

func TestEmbeddedStructs(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type Loop1 struct{ Person }
	type Loop2 struct{ Loop1 }
	type Loop3 struct{ Loop2 }

	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		// Warning: 在连接数据库的时候，因为做了时间的自动转换，需要在dsn中指定自动解析时间参数 ?parseTime=true
		per := []Person{}
		err := db.Select(&per, "SELECT * FROM person")
		assert.Nil(t, err)
		fmt.Println(per[0].AddedAt.Format(time.RFC3339))

		peopleAndPlaceList := []PersonPlace{}
		err = db.Select(
			&peopleAndPlaceList,
			`SELECT person.*, place.* FROM
             person natural join place`)
		if err != nil {
			t.Fatal(err)
		}

		for _, ppItem := range peopleAndPlaceList {
			assert.NotEqual(t, len(ppItem.Person.FirstName), 0)
			assert.NotEqual(t, len(ppItem.Place.Country), 0)
		}

		xRows, err := db.Queryx(`SELECT person.*, place.* FROM person natural join place`)
		assert.Nil(t, err)

		ppc := PersonPlace{}
		xRows.Next()
		err = xRows.StructScan(&ppc)
		assert.Nil(t, err)

		assert.NotEqual(t, len(ppc.Person.FirstName), 0)
		assert.NotEqual(t, len(ppc.Place.Country), 0)
		xRows.Close()

		peopleAndPlacesPtrList := []PersonPlacePtr{}
		err = db.Select(&peopleAndPlacesPtrList, `SELECT person.*, place.* FROM person natural join place`)
		assert.Nil(t, err)

		for _, ppItem := range peopleAndPlacesPtrList {
			assert.NotEqual(t, len(ppItem.Person.FirstName), 0)
			assert.NotEqual(t, len(ppItem.Place.Country), 0)
		}

		l3List := []Loop3{}
		err = db.Select(&l3List, `SELECT * FROM person`)
		assert.Nil(t, err)

		for _, l3 := range l3List {
			assert.NotEqual(t, len(l3.Loop2.Loop1.Person.FirstName), 0)
		}

		ecList := []EmbedConflict{}
		err = db.Select(&ecList, `SELECT * FROM person`)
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

	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		var employeeList []struct {
			Employee
			Boss `db:"boss"`
		}

		err := db.Select(&employeeList, `SELECT employees.*, boss.id "boss.id", boss.name "boss.name" 
				FROM employees JOIN employees AS boss ON employees.boss_id = boss.id`)
		assert.Nil(t, err)

		for _, employee := range employeeList {
			assert.NotEqual(t, employee.Employee.Name, 0)
			assert.Equal(t, employee.Employee.BossID.Int64, employee.Boss.ID)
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

	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		var employeeList []struct {
			Emp1  *Employee `db:"emp1"`
			Emp2  *Employee `db:"emp2"`
			*Boss `db:"boss"`
		}

		err := db.Select(&employeeList, `SELECT emp.name "emp1.name", emp.id "emp1.id", emp.boss_id "emp1.boss_id",
				emp.name "emp2.name", emp.id "emp2.id", emp.boss_id "emp2.boss_id", 
       			boss.id "boss.id", boss.name "boss.name" 
				FROM employees AS emp JOIN employees AS boss ON emp.boss_id = boss.id`)
		assert.Nil(t, err)

		for _, employee := range employeeList {
			assert.NotEqual(t, employee.Emp1.Name, 0)
			assert.NotEqual(t, employee.Emp2.Name, 0)

			assert.Equal(t, employee.Emp1.BossID.Int64, employee.Boss.ID)
			assert.Equal(t, employee.Emp2.BossID.Int64, employee.Boss.ID)
		}
	})
}

func TestSelectSliceMapTime(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		xRows, err := db.Queryx("SELECT * FROM person")
		assert.Nil(t, err)

		for xRows.Next() {
			_, err = xRows.SliceScan()
			assert.Nil(t, err)
		}

		xRows, err = db.Queryx("SELECT * FROM person")
		assert.Nil(t, err)

		for xRows.Next() {
			mData := map[string]interface{}{}
			err = xRows.MapScan(mData)
			assert.Nil(t, err)
		}
	})
}

func TestNilReceiver(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		var person *Person
		err := db.Get(person, "SELECT * FROM person LIMIT 1")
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
		createSQL: `
				CREATE TABLE place(id integer PRIMARY KEY, name text NULL);
				CREATE TABLE person(first_name text NULL, last_name text NULL, email text NULL);
				CREATE TABLE placeperson(first_name text NULL, last_name text NULL, email text NULL, place_id integer NULL);
				CREATE TABLE jsperson(FIRST text NULL, last_name text NULL, EMAIL text NULL);
				`,
		dropSQL: `
				drop table person;
				drop table jsperson;
				drop table place;
				drop table placeperson;
			`,
	}

	RunTestWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type Person struct {
			FirstName sql.NullString `db:"first_name"`
			LastName  sql.NullString `db:"last_name"`
			Email     sql.NullString
		}

		person := Person{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "doe", Valid: true},
			Email:     sql.NullString{String: "ben@doe.com", Valid: true},
		}

		p1QueryStr := `INSERT INTO person (first_name, last_name, email) VALUES (:first_name, :last_name, :email)`
		_, err := db.NamedExec(p1QueryStr, person)
		assert.Nil(t, err)

		person2 := &Person{}
		xRows, err := db.NamedQuery("SELECT * FROM person WHERE first_name=:first_name", person)
		assert.Nil(t, err)
		for xRows.Next() {
			err = xRows.StructScan(person2)
			assert.Nil(t, err)

			assert.Equal(t, person2.FirstName.String, "ben")
			assert.Equal(t, person2.LastName.String, "doe")
		}

		mapperBackup := *db.Mapper

		type JSONPerson struct {
			FirstName sql.NullString `json:"FIRST"`
			LastName  sql.NullString `json:"last_name"`
			Email     sql.NullString
		}

		jPerson := JSONPerson{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "smith", Valid: true},
			Email:     sql.NullString{String: "ben@smith.com", Valid: true},
		}

		db.Mapper = reflectx.NewMapperFunc("json", strings.ToUpper)

		pdbQueryFunc := func(s string, db *DB) string {
			if db.DriverName() == "mysql" {
				return strings.Replace(s, `"`, "`", -1)
			}
			return s
		}

		p1QueryStr = `INSERT INTO jsperson(FIRST, last_name, EMAIL) VALUES (:FIRST, :last_name, :EMAIL)`
		_, err = db.NamedExec(pdbQueryFunc(p1QueryStr, db), jPerson)
		assert.Nil(t, err)

		check := func(t *testing.T, rows *sqlx.Rows) {
			jPerson = JSONPerson{}

			for rows.Next() {
				err = rows.StructScan(&jPerson)
				assert.Nil(t, err)
				assert.Equal(t, jPerson.FirstName.String, "ben")
				assert.Equal(t, jPerson.LastName.String, "smith")
				assert.Equal(t, jPerson.Email.String, "ben@smith.com")
			}
		}

		namedSt, err := db.PrepareNamed(pdbQueryFunc(`SELECT * FROM jsperson WHERE FIRST=:FIRST AND last_name=:last_name AND EMAIL=:EMAIL`, db))
		assert.Nil(t, err)
		xRows, err = namedSt.Queryx(jPerson)
		assert.Nil(t, err)
		check(t, xRows)

		xRows, err = db.NamedQuery(pdbQueryFunc(`SELECT * FROM jsperson WHERE FIRST=:FIRST AND last_name=:last_name AND EMAIL=:EMAIL`, db), jPerson)
		assert.Nil(t, err)
		check(t, xRows)

		db.Mapper = &mapperBackup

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

		placeObj := Place{Name: sql.NullString{String: "myplace", Valid: true}}
		placePersonObj := PlacePerson{
			FirstName: sql.NullString{String: "ben", Valid: true},
			LastName:  sql.NullString{String: "doe", Valid: true},
			Email:     sql.NullString{String: "ben@doe.com", Valid: true},
		}

		place2Query := `INSERT INTO place(id, name) VALUES (1, :name)`
		_, err = db.NamedQuery(place2Query, placeObj)
		assert.Nil(t, err)

		id := 1
		placePersonObj.Place.ID = id
		placePerson3Query := `INSERT INTO placeperson (first_name, last_name, email, place_id) VALUES (:first_name, :last_name, :email, :place.id)`
		_, err = db.NamedExec(placePerson3Query, placePersonObj)
		assert.Nil(t, err)

		placePerson2 := &PlacePerson{}
		xRows, err = db.NamedQuery(`SELECT first_name, last_name, email, place.id AS "place.id", place.name AS "place.name"
					FROM placeperson INNER JOIN place ON place.id = placeperson.place_id WHERE place.id=:place.id`, placePersonObj)
		assert.Nil(t, err)

		for xRows.Next() {
			err = xRows.StructScan(placePerson2)
			assert.Nil(t, err)

			assert.Equal(t, placePerson2.FirstName.String, "ben")
			assert.Equal(t, placePerson2.LastName.String, "doe")
			assert.Equal(t, placePerson2.Place.Name.String, "myplace")
			assert.Equal(t, placePerson2.Place.ID, placePersonObj.Place.ID)
		}
	})
}

func TestNilInserts(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		createSQL: `CREATE TABLE tt (id integer, value text NULL DEFAULT NULL);`,
		dropSQL:   "drop table tt;",
	}

	RunTestWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type TT struct {
			ID    int
			Value *string
		}

		var obj1, obj2 TT
		rebindStr := db.Rebind

		db.MustExec(rebindStr(`INSERT INTO tt(id) VALUES (1)`))
		db.Get(&obj1, rebindStr(`SELECT * FROM tt`))

		assert.Equal(t, obj1.ID, 1)
		assert.Nil(t, obj1.Value)

		obj1.ID = 2
		db.NamedExec(`INSERT INTO tt(id, value ) VALUES (:id, :value)`, obj1)
		db.Get(&obj2, rebindStr(`SELECT * FROM tt WHERE id=2`))

		assert.Equal(t, obj1.ID, obj2.ID)
		assert.Nil(t, obj2.Value)
	})
}

func TestScanError(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		createSQL: `CREATE TABLE kv (k text, v integer);`,
		dropSQL:   `drop table kv;`,
	}

	RunTestWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type WrongTypes struct {
			K int
			V string
		}

		_, xErr := db.Exec(db.Rebind("INSERT INTO kv (k, v) VALUES (?, ?)"), "hi", 1)
		assert.Nil(t, xErr)

		xRows, xErr := db.Queryx("SELECT * FROM kv")
		assert.Nil(t, xErr)

		for xRows.Next() {
			var wt WrongTypes
			err := xRows.StructScan(&wt)
			assert.NotNil(t, err)
		}
	})
}

func TestMultiInsert(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		query := db.Rebind(`INSERT INTO employees (name, id) VALUES (?, ?), (?, ?)`)
		db.MustExec(query, "name1", 400, "name2", 500)
	})
}

func TestUsage(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		members := []SliceMember{}
		err := db.Select(&members, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		peoples := []Person{}
		err = db.Select(&peoples, "SELECT * FROM person ORDER BY first_name ASC")
		assert.Nil(t, err)

		pJason, pJohn := peoples[0], peoples[1]
		assert.Equal(t, pJason.FirstName, "Jason")
		assert.Equal(t, pJason.LastName, "Moiron")
		assert.Equal(t, pJason.Email, "foo@horizon.ai")

		assert.Equal(t, pJohn.FirstName, "John")
		assert.Equal(t, pJohn.LastName, "Doe")
		assert.Equal(t, pJohn.Email, "bar@horizon.ai")

		pJason = Person{}
		err = db.Get(&pJason, db.Rebind("SELECT * FROM person WHERE first_name=?"), "Jason")
		assert.Nil(t, err)
		assert.Equal(t, pJason.FirstName, "Jason")

		err = db.Get(&pJason, db.Rebind("SELECT * FROM person WHERE first_name=?"), "Foobar")
		assert.Equal(t, err, sql.ErrNoRows)

		pStmt1, err := db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)

		pJason = Person{}
		xRow := pStmt1.QueryRowx("DoesNotExist")
		xRow.Scan(&pJason)
		xRow = pStmt1.QueryRowx("DoesNotExist")
		xRow.Scan(&pJason)

		err = pStmt1.Get(&pJason, "DoesNotExist User")
		assert.NotNil(t, err)

		err = pStmt1.Get(&pJason, "DoesNotExist User 2")
		assert.NotNil(t, err)

		pStmt2, err := db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)

		pJason = Person{}
		tx, err := db.Beginx()
		assert.Nil(t, err)
		tstmt2 := tx.Stmtx(pStmt2)
		row2 := tstmt2.QueryRowx("Jason")
		err = row2.StructScan(&pJason)
		assert.Nil(t, err)
		tx.Commit()

		placeList := []*Place{}
		err = db.Select(&placeList, "SELECT telcode FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		countryUSA, pSingsing, pHonkers := placeList[0], placeList[1], placeList[2]
		assert.Equal(t, countryUSA.TelCode, 1)
		assert.Equal(t, pHonkers.TelCode, 852)
		assert.Equal(t, pSingsing.TelCode, 65)

		placesPtr := []PlacePtr{}
		err = db.Select(&placesPtr, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		place2List := []Place{}
		err = db.Select(&place2List, "SELECT * FROM place ORDER BY telcode ASC")
		assert.Nil(t, err)

		countryUSA, pSingsing, pHonkers = &place2List[0], &place2List[1], &place2List[2]
		placeObj := Place{}
		err = db.Select(&placeObj, "SELECT * FROM place ORDER BY telcode ASC")
		assert.NotNil(t, err)

		pl := []Place{}
		err = db.Select(pl, "SELECT * FROM place ORDER BY telcode ASC")
		assert.NotNil(t, err)

		assert.Equal(t, countryUSA.TelCode, 1)
		assert.Equal(t, pHonkers.TelCode, 852)
		assert.Equal(t, pSingsing.TelCode, 65)

		telStmt, err := db.Preparex(db.Rebind("SELECT country, telcode FROM place WHERE telcode > ? ORDER BY telcode ASC"))
		assert.Nil(t, err)

		placeList = []*Place{}
		err = telStmt.Select(&placeList, 10)
		assert.Nil(t, err)
		assert.Equal(t, len(placeList), 2)

		pSingsing, pHonkers = placeList[0], placeList[1]
		assert.Equal(t, pSingsing.TelCode, 65)
		assert.Equal(t, pHonkers.TelCode, 852)

		xRows, err := db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		place := Place{}
		for xRows.Next() {
			err = xRows.StructScan(&place)
			assert.Nil(t, err)
		}

		xRows, err = db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		m := map[string]interface{}{}
		for xRows.Next() {
			err = xRows.MapScan(m)
			assert.Nil(t, err)

			_, ok := m["country"]
			assert.True(t, ok)
		}

		xRows, err = db.Queryx("SELECT * FROM place")
		assert.Nil(t, err)
		for xRows.Next() {
			s, err := xRows.SliceScan()
			assert.Nil(t, err)
			assert.Equal(t, len(s), 3)
		}

		_, err = db.NamedExec("INSERT INTO person (first_name, last_name, email) VALUES (:first, :last, :email)", map[string]interface{}{
			"first": "Bin",
			"last":  "Smuth",
			"email": "bensmith@allblacks.nz",
		})
		assert.Nil(t, err)

		xRows, err = db.NamedQuery("SELECT * FROM person WHERE first_name=:first", map[string]interface{}{"first": "Bin"})
		assert.Nil(t, err)
		pBen := &Person{}
		for xRows.Next() {
			err = xRows.StructScan(pBen)
			assert.Nil(t, err)

			assert.Equal(t, pBen.FirstName, "Bin")
			assert.Equal(t, pBen.LastName, "Smuth")
		}

		pBen.FirstName = "Ben"
		pBen.LastName = "Smith"
		pBen.Email = "binsmuth@allblacks.nz"
		_, err = db.NamedExec("INSERT INTO person (first_name, last_name, email) VALUES (:first_name, :last_name, :email)", pBen)
		assert.Nil(t, err)

		xRows, err = db.NamedQuery("SELECT * FROM person WHERE first_name=:first_name", pBen)
		assert.Nil(t, err)
		for xRows.Next() {
			err = xRows.StructScan(pBen)
			assert.Nil(t, err)

			assert.Equal(t, pBen.FirstName, "Ben")
			assert.Equal(t, pBen.LastName, "Smith")
		}

		personObj := &Person{}
		err = db.Get(personObj, "SELECT * FROM person WHERE first_name=$1", "does-not-exist")
		assert.NotNil(t, err)

		telStmt, err = db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)
		xRows, err = telStmt.Queryx("Ben")
		assert.Nil(t, err)
		for xRows.Next() {
			err = xRows.StructScan(pBen)
			assert.Nil(t, err)

			assert.Equal(t, pBen.FirstName, "Ben")
			assert.Equal(t, pBen.LastName, "Smith")
		}

		pJohn = Person{}
		telStmt, err = db.Preparex(db.Rebind("SELECT * FROM person WHERE first_name=?"))
		assert.Nil(t, err)
		err = telStmt.Get(&pJohn, "John")
		assert.Nil(t, err)

		db.MapperFunc(strings.ToUpper)
		rsa := CPlace{}
		err = db.Get(&rsa, "SELECT * FROM capplace;")
		assert.Nil(t, err)
		db.MapperFunc(strings.ToLower)

		dbClone := sqlx.NewDb(db.DB.DB, db.DriverName())
		dbClone.MapperFunc(strings.ToUpper)
		err = dbClone.Get(&rsa, "SELECT * FROM capplace;")
		assert.Nil(t, err)

		err = db.Get(&rsa, "SELECT * FROM cappplace;")
		assert.NotNil(t, err)

		xRows, err = db.Queryx("SELECT email FROM person ORDER BY email ASC;")
		assert.Nil(t, err)
		// ignore scan

		var xCount int
		err = db.Get(&xCount, "SELECT count(*) FROM person;")
		assert.Nil(t, err)

		var createdAt time.Time
		err = db.Get(&createdAt, "SELECT added_at FROM person LIMIT 1;")
		assert.Nil(t, err)

		var createdAts []time.Time
		err = db.Select(&createdAts, "SELECT added_at FROM person;")
		assert.Nil(t, err)

		var pCount *int
		err = db.Get(&pCount, "SELECT count(*) FROM person;")
		assert.Nil(t, err)
		assert.Equal(t, *pCount, xCount)

		sDest := []string{}
		err = db.Select(&sDest, "SELECT first_name FROM person ORDER BY first_name ASC;")
		assert.Nil(t, err)

		expected := []string{"Ben", "Bin", "Jason", "John"}
		for i, res := range sDest {
			assert.Equal(t, res, expected[i])
		}

		var nsDest []sql.NullString
		err = db.Select(&nsDest, "SELECT city FROM place ORDER BY city ASC")
		assert.Nil(t, err)
		assert.Equal(t, nsDest[0].String, "")
		assert.Equal(t, nsDest[1].String, "Hong Kong")
		assert.Equal(t, nsDest[2].String, "New York")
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
	query1 := `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	query2 := `INSERT INTO foo(a, b, c) VALUES(?, ?, "foo"), ("Hi", ?, ?)`

	sql1 := sqlx.Rebind(sqlx.DOLLAR, query1)
	sql2 := sqlx.Rebind(sqlx.DOLLAR, query2)

	if sql1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)` {
		t.Errorf("q1 failed")
	}

	if sql2 != `INSERT INTO foo(a, b, c) VALUES($1, $2, "foo"), ("Hi", $3, $4)` {
		t.Errorf("q2 failed")
	}

	sql1 = sqlx.Rebind(sqlx.AT, query1)
	sql2 = sqlx.Rebind(sqlx.AT, query2)

	if sql1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10)` {
		t.Errorf("q1 failed")
	}

	if sql2 != `INSERT INTO foo(a, b, c) VALUES(@p1, @p2, "foo"), ("Hi", @p3, @p4)` {
		t.Errorf("q2 failed")
	}

	sql1 = sqlx.Rebind(sqlx.NAMED, query1)
	sql2 = sqlx.Rebind(sqlx.NAMED, query2)

	if sql1 != `INSERT INTO foo(a, b, c, d, e, f, g, h, i) VALUES(:arg1, :arg2, :arg3, :arg4, :arg5, :arg6, :arg7, :arg8, :arg9, :arg10)` {
		t.Errorf("q1 failed")
	}

	if sql2 != `INSERT INTO foo(a, b, c) VALUES(:arg1, :arg2, "foo"), ("Hi", :arg3, :arg4)` {
		t.Errorf("q2 failed")
	}
}

type PropertyMap map[string]string

type Message struct {
	Text       string      `db:"string"`
	Properties PropertyMap `db:"properties"`
}

func (pm PropertyMap) Value() (driver.Value, error) {
	if len(pm) == 0 {
		return nil, nil
	}

	return json.Marshal(pm)
}

func (pm PropertyMap) Scan(source interface{}) error {
	valOfSrc := reflect.ValueOf(source)
	if !valOfSrc.IsValid() || valOfSrc.CanAddr() && valOfSrc.IsNil() {
		return nil
	}

	switch ts := source.(type) {
	case []byte:
		return json.Unmarshal(ts, &pm)
	case string:
		return json.Unmarshal([]byte(ts), &pm)
	default:
		return fmt.Errorf("could not decode type: %T -> %T", source, pm)
	}
}

func TestEmbeddedMaps(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		createSQL: `CREATE TABLE message(string text, properties text);`,
		dropSQL:   `drop table message;`,
	}

	RunTestWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		messageList := []Message{
			{"Hello World", PropertyMap{"one": "1", "two": "2"}},
			{"Thanks, Joy", PropertyMap{"pull": "request"}},
		}

		query1 := `INSERT INTO message(string, properties) VALUES (:string, :properties);`
		for _, msg := range messageList {
			_, err := db.NamedExec(query1, msg)
			if err != nil {
				t.Fatal(err)
			}
		}

		var count int
		xErr := db.Get(&count, "SELECT count(*) FROM message")
		if xErr != nil {
			t.Fatal(xErr)
		}

		if count != len(messageList) {
			t.Fatalf("Expected %d message in DB, found %d", len(messageList), count)
		}

		var msg Message
		xErr = db.Get(&msg, "SELECT * FROM message LIMIT 1;")
		if xErr != nil {
			t.Fatal(xErr)
		}
		if msg.Properties == nil {
			t.Fatal("Expected m.Properties to not be nil, but it was.")
		}
	})
}

// TestAlias
// this test actually tests for a bug in database/sql:
//
//	https://github.com/golang/go/issues/13905
func TestAlias(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	type myByte []byte

	type Var struct{ Raw json.RawMessage }
	type Var2 struct{ Raw []byte }
	type Var3 struct{ Raw myByte }

	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		var xErr error

		var val, q Var
		if xErr = db.Get(&val, `SELECT '{"a": "b"}' AS raw`); xErr != nil {
			t.Fatal(xErr)
		}
		if xErr = db.Get(&q, `SELECT 'null' AS raw`); xErr != nil {
			t.Fatal(xErr)
		}

		var val2, q2 Var2
		if xErr = db.Get(&val2, `SELECT '{"a": "b"}' AS raw`); xErr != nil {
			t.Fatal(xErr)
		}
		if xErr = db.Get(&q2, `SELECT 'null' AS raw`); xErr != nil {
			t.Fatal(xErr)
		}

		var val3, q3 Var3
		if xErr = db.QueryRow(`SELECT '{"a":"b"}' AS raw`).Scan(&val3.Raw); xErr != nil {
			t.Fatal(xErr)
		}
		if xErr = db.QueryRow(`SELECT '{"c":"d"}' AS raw`).Scan(&q3.Raw); xErr != nil {
			t.Fatal(xErr)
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

	testCases := []tr{
		{"SELECT * FROM foo WHERE x=? AND v in (?) AND y=?",
			[]interface{}{"foo", []int{0, 5, 7, 2, 9}, "bar"}, 7},
		{"SELECT * FROM foo WHERE x in (?)",
			[]interface{}{[]int{1, 2, 3, 4, 5, 6, 7, 8}}, 8},
		{"SELECT * FROM foo WHERE x=? AND y in (?)",
			[]interface{}{[]byte("foo"), []int{0, 5, 3}}, 4},
		{"SELECT * FROM foo WHERE x=? AND y IN (?)",
			[]interface{}{sql.NullString{Valid: false}, []string{"a", "b"}}, 3},
	}

	for _, caseItem := range testCases {
		q, args, xErr := sqlx.In(caseItem.q, caseItem.args...)
		if xErr != nil {
			t.Error(xErr)
		}

		if len(args) != caseItem.c {
			t.Errorf("expected %d args, but got %d (%+v)", caseItem.c, len(args), args)
		}

		if strings.Count(q, "?") != caseItem.c {
			t.Errorf("expected %d bindVars, got %d", caseItem.c, strings.Count(q, "?"))
		}
	}

	{
		oriQuery := "SELECT * FROM foo WHERE x= ? AND y = ?"
		q, args, xErr := sqlx.In(oriQuery, "foo", "bar", "baz")
		if xErr != nil {
			t.Error(xErr)
		}

		if len(args) != 3 {
			t.Errorf("Expected 3 args, but got %d (%+v)", len(args), args)
		}
		if q != oriQuery {
			t.Error("Expected unchanged query.")
		}
	}

	testCases = []tr{
		{"SELECT * FROM foo WHERE x=? AND y=?",
			[]interface{}{"foo", []int{1, 2, 3}, "bar"}, 0},
		{"SELECT * FROM foo WHERE x=?",
			[]interface{}{[]int{}}, 0},
		{"SELECT * FROM foo WHERE x=? AND y in (?)",
			[]interface{}{[]int{1, 2, 3}}, 0},
	}

	for _, caseItem := range testCases {
		_, _, xErr := sqlx.In(caseItem.q, caseItem.args...)
		if xErr == nil {
			t.Error("Expected an error, but got nil.")
		}
	}

	RunTestWithSchema(defaultTestSchema, t, func(db *DB, t *testing.T, now string) {
		loadDefaultTestData(db, t)

		telCodes := []int{852, 65}
		q := "SELECT * FROM place WHERE telcode IN(?) ORDER BY telcode"
		query, args, xErr := sqlx.In(q, telCodes)
		if xErr != nil {
			t.Error(xErr)
		}

		query = db.Rebind(query)
		placeList := []Place{}
		xErr = db.Select(&placeList, query, args...)
		if xErr != nil {
			t.Error(xErr)
		}
		if len(placeList) != 2 {
			t.Fatalf("Expecting 2 results, got %d", len(placeList))
		}

		if placeList[0].TelCode != 65 {
			t.Errorf("Expecting singapore first, but got %#v", placeList[0])
		}

		if placeList[1].TelCode != 852 {
			t.Errorf("Expecting hong kong second, but got %#v", placeList[1])
		}
	})
}

func TestEmbeddedLiterals(t *testing.T) {
	if os.Getenv("TEST_MARIADB") != "1" {
		t.Skip()
	}
	var schema = Schema{
		createSQL: `CREATE TABLE x(k text);`,
		dropSQL:   `drop table x;`,
	}

	RunTestWithSchema(schema, t, func(db *DB, t *testing.T, now string) {
		type t1 struct {
			K *string
		}

		type t2 struct {
			Inline struct{ F string }
			K      *string
		}

		db.MustExec(
			db.Rebind("INSERT INTO x(k) VALUES (?), (?), (?);"), "one", "two", "three")

		targetObj := t1{}
		xErr := db.Get(&targetObj, db.Rebind("SELECT * FROM x WHERE k = ?"), "one")
		if xErr != nil {
			t.Error(xErr)
		}
		if *targetObj.K != "one" {
			t.Error("Expected target.K to be `one`, got ", targetObj.K)
		}

		targetObj2 := t2{}
		xErr = db.Get(&targetObj2, db.Rebind("SELECT * FROM x WHERE k = ?"), "one")
		if xErr != nil {
			t.Error(xErr)
		}
		if *targetObj2.K != "one" {
			t.Errorf("Expected target2.K to be `one`, got `%v`", targetObj2.K)
		}
	})
}
