package database

import (
    "database/sql"
    "fmt"
    "log"
    "os"

    _ "github.com/lib/pq"
    "github.com/joho/godotenv"
)

var DB *sql.DB

func InitDB() {
    // .envファイルを読み込む
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }

    // データベース接続情報
    host := os.Getenv("DB_HOST")
    port := os.Getenv("DB_PORT")
    user := os.Getenv("DB_USER")
    password := os.Getenv("DB_PASSWORD")
    dbname := os.Getenv("DB_NAME")

    // 接続文字列
    connStr := fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, dbname,
    )

    // データベース接続
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    // 接続確認
    err = DB.Ping()
    if err != nil {
        log.Fatal("Failed to ping database:", err)
    }

    // テーブル作成
    createTable()

    log.Println("Database connected successfully")
}

func createTable() {
    query := `
    CREATE TABLE IF NOT EXISTS todos (
        id          SERIAL PRIMARY KEY,
        title       TEXT NOT NULL,
        done        BOOLEAN NOT NULL DEFAULT FALSE,
        created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
    );`

    _, err := DB.Exec(query)
    if err != nil {
        log.Fatal("Failed to create table:", err)
    }
}