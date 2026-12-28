package main

import (
    "log"
    "net/http"

    "task-api/handlers/api_chat_thread"
    "task-api/handlers/api_chat_post"
    "task-api/handlers/api_chat"
    "task-api/handlers/api_task_item"
    "task-api/handlers/api_project"
    "task-api/handlers/api_update"
    "task-api/handlers/api_user_auth"
    "task-api/db"
    "github.com/gorilla/mux"
)

func main() {
    // データベース初期化
    db.InitDB()
    defer db.DB.Close()

    // ルーター設定
    r := mux.NewRouter()

    // APIエンドポイント
    r.HandleFunc("/api/update", api_update.Invoke).Methods("POST")
    r.HandleFunc("/api/register", api_user_auth.Add).Methods("POST")
    r.HandleFunc("/api/login", api_user_auth.Login).Methods("POST")
    r.HandleFunc("/api/project_list", api_project.List).Methods("POST")
    r.HandleFunc("/api/task_item_list", api_task_item.List).Methods("POST")
    r.HandleFunc("/api/chat_list", api_chat.List).Methods("POST")
    r.HandleFunc("/api/chat_post_list", api_chat_post.List).Methods("POST")
    r.HandleFunc("/api/chat_thread_list", api_chat_thread.List).Methods("POST")

    log.Println("Server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
