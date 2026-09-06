package handlers

import (
    //"database/sql"
    "encoding/json"
    "net/http"
    "strconv"

    "todo-api/database"
    "todo-api/models"

    "github.com/gorilla/mux"
)

// 全TODO取得
func GetTodos(w http.ResponseWriter, r *http.Request) {
    rows, err := database.DB.Query("SELECT id, title, done, created_at FROM todos ORDER BY id")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var todos []models.Todo
    for rows.Next() {
        var todo models.Todo
        err := rows.Scan(&todo.ID, &todo.Title, &todo.Done, &todo.CreatedAt)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        todos = append(todos, todo)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(todos)
}

// TODO登録
func CreateTodo(w http.ResponseWriter, r *http.Request) {
    var req models.CreateTodoRequest
    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    if req.Title == "" {
        http.Error(w, "Title is required", http.StatusBadRequest)
        return
    }

    var todo models.Todo
    err = database.DB.QueryRow(
        "INSERT INTO todos (title) VALUES ($1) RETURNING id, title, done, created_at",
        req.Title,
    ).Scan(&todo.ID, &todo.Title, &todo.Done, &todo.CreatedAt)

    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(todo)
}

// TODO削除
func DeleteTodo(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id, err := strconv.Atoi(vars["id"])
    if err != nil {
        http.Error(w, "Invalid ID", http.StatusBadRequest)
        return
    }

    result, err := database.DB.Exec("DELETE FROM todos WHERE id = $1", id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if rowsAffected == 0 {
        http.Error(w, "Todo not found", http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusNoContent)
}