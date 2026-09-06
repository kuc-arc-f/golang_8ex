package main

import (
	"log"
	"net/http"

	"todo-api/db"
	"todo-api/handlers"

	"github.com/gorilla/mux"
)

func main() {
	// データベース初期化
	db.InitDB()
	defer db.DB.Close()

	// ルーター設定
	r := mux.NewRouter()

	// APIエンドポイント
	r.HandleFunc("/todos", handlers.GetTodos).Methods("GET")
	r.HandleFunc("/todos", handlers.CreateTodo).Methods("POST")
	r.HandleFunc("/todos/{id}", handlers.DeleteTodo).Methods("DELETE")

	// CORS設定（開発用）
	r.Use(corsMiddleware)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// CORSミドルウェア
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}