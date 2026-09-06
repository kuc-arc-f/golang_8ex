package main

import (
    "log"
    "net/http"
    "os"

    "todo-api/database"
    "todo-api/handlers"

    "github.com/gorilla/mux"
    "github.com/joho/godotenv"
)

func main() {
    // 環境変数読み込み
    err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found")
    }

    // データベース初期化
    database.InitDB()
    defer database.DB.Close()

    // ルーター設定
    r := mux.NewRouter()

    // APIエンドポイント
    r.HandleFunc("/todos", handlers.GetTodos).Methods("GET")
    r.HandleFunc("/todos", handlers.CreateTodo).Methods("POST")
    r.HandleFunc("/todos/{id}", handlers.DeleteTodo).Methods("DELETE")

    // ポート設定
    port := os.Getenv("SERVER_PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Server starting on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}