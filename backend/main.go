package main

import (
	"database/sql"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"log"
	"net/http"
	"os"
)

func main() {
	cfg := mysql.NewConfig()
	cfg.User = env("DB_USER", "root")
	cfg.Passwd = env("DB_PASS", "")
	cfg.Net = "tcp"
	cfg.Addr = env("DB_HOST", "127.0.0.1") + ":" + env("DB_PORT", "4309")
	cfg.DBName = env("DB_NAME", "tripvora")
	cfg.Params = map[string]string{"charset": "utf8mb4"}
	var e error
	db, e = sql.Open("mysql", cfg.FormatDSN())
	ck(e)
	defer db.Close()
	ck(db.Ping())
	if len(os.Args) > 1 && os.Args[1] == "create-admin" {
		if len(os.Args) < 4 || len(os.Args[2]) < 4 || len(os.Args[3]) < 12 || len(os.Args[3]) > 72 {
			log.Fatal("Usage: go run . create-admin USERNAME PASSWORD [NAME]")
		}
		name := "TripVora Administrator"
		if len(os.Args) > 4 {
			name = os.Args[4]
		}
		if row(db, "SELECT id FROM admins WHERE username=?", os.Args[2]) != nil {
			log.Fatal("Admin username already exists")
		}
		ex(db, "INSERT INTO admins(name,username,password_hash) VALUES(?,?,?)", name, os.Args[2], hash(os.Args[3]))
		fmt.Println("Admin created:", os.Args[2])
		return
	}
	http.HandleFunc("/api", handler)
	addr := "127.0.0.1:" + env("PORT", "8081")
	log.Println("TripVora API listening on", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
