
package main

import (
    "database/sql"
    "fmt"
    "os"

    _ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func connectDB() error {
    user := os.Getenv("DB_USER")
    password := os.Getenv("DB_PASSWORD")
    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")
    name := os.Getenv("DB_NAME")

    dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
        user, password, host, port, name)

    var err error
    db, err = sql.Open("mysql", dsn)
    if err != nil {
        return err
    }

    if err = db.Ping(); err != nil {
        db.Close()
        return err
    }

    fmt.Println("MySQL connected successfully!")
    return nil
}
