package db

import (
	"database/sql"

	_ "github.com/lib/pq"

	"log"
)

var DB *sql.DB

func Connect() {
	dsn := "host=localhost port=5432 user=postgres password=Anni14Uk07 dbname=geothermal_db sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("Database connected successfully!")
}
