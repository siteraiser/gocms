package db

import (
	"database/sql"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
)

type MySqlDB struct {
	UserName string
	Password string
	Host     string
	Port     int
	DbName   string
}

var MyDb *sql.DB

func InitDB(C MySqlDB) *sql.DB {
	// Initialize the database connection
	var err error
	dataSourceName := C.UserName + ":" + C.Password + "@tcp(" + C.Host + ":" + strconv.Itoa(C.Port) + ")/" + C.DbName
	MyDb, err = sql.Open("mysql", dataSourceName)

	if err != nil {
		panic(err)
	}

	// Test the database connection
	if err := MyDb.Ping(); err != nil {
		panic(err)
	}

	//	createTables()
	//	insertSamplePage()
	return MyDb
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS pages (
			id smallint(8) unsigned NOT NULL auto_increment,
			link varchar(2000) NULL,
			content text(100000) NULL,
			PRIMARY KEY (id)
		) ENGINE=InnoDB;`,
	}
	for _, q := range queries {
		_, err := MyDb.Exec(q)
		if err != nil {
			panic(err.Error())
		}
	}
}

func insertSamplePage() {
	result, err := MyDb.Exec(
		"REPLACE INTO pages (id,link,content) VALUES(?,?,?)",
		1,
		"cms-page",
		"Hello World! <div><img src='/assets/media/images/pic.png'></div><a href='/'>home</a>",
	)
	if err != nil {
		panic(err)
	}

	lastid, err := result.LastInsertId()
	if err != nil || lastid < 1 {
		panic(err)
	}
}
