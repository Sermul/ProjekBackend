package database

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	connStr := "host=localhost user=postgres password=12345678 dbname=alumni_db_crud port=5432 sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		panic(err)
	}
	if err = db.Ping(); err != nil {
		panic(fmt.Sprintf("DB tidak bisa diping: %v", err))
	}
	fmt.Println("Koneksi ke database alumni_db_crud berhasil ✅")
	DB = db
}
