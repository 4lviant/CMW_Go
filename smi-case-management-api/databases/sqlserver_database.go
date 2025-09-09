package databases

import (
	"database/sql"
	"log"
	"os"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
)

func NewSqlServer() (*sql.DB, error) {

	log.Println("sql server connection string: " + os.Getenv("SQL_SERVER_CONNECTION_STRING"))

	db, err := sql.Open("mssql", os.Getenv("SQL_SERVER_CONNECTION_STRING"))
	if err != nil {
		return db, err
	}

	// defer db.Close()

	err = db.Ping()
	if err != nil {
		return db, err
	}

	db.SetMaxIdleConns(5)
	db.SetMaxOpenConns(20)
	db.SetConnMaxLifetime(60 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	return db, nil
}
