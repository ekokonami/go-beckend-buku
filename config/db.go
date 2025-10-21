package config

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func ConnectDB() {
	var err error
	// Format: user:@tcp(host:port)/dbname
	dsn := "root:@tcp(127.0.0.1:3306)/buku?charset=utf8mb4&parseTime=True&loc=Local"
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		panic("❌ Gagal koneksi ke database: " + err.Error())
	}

	err = DB.Ping()
	if err != nil {
		panic("❌ Database tidak bisa diakses: " + err.Error())
	}

	fmt.Println("✅ Koneksi database berhasil!")
}
