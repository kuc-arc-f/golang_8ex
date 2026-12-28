package api_user_auth

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "strings"
    "time"

    "task-api/db"
    "task-api/models"
    "github.com/gorilla/mux"
    "golang.org/x/crypto/bcrypt"    
)
type NewPost struct {
    Name      string `json:"name"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}
type LoginPost struct {
    Email     string `json:"email"`
    Password  string `json:"password"`
}

func normEmail(s string) (string, bool) {
    s = strings.ToLower(strings.TrimSpace(s))
    if len(s) > 254 {
        return "", false
    }
    return s, true
}

func Add(w http.ResponseWriter, r *http.Request) {
    var user NewPost
    err := json.NewDecoder(r.Body).Decode(&user)
    fmt.Printf("Name=%s\n", user.Name)
    fmt.Printf("Password=%s\n", user.Password)
    email, ok := normEmail(user.Email)
    if !ok {
        http.Error(w, "error, email or password", http.StatusBadRequest)
        return
    }
    fmt.Printf("email=%s\n" ,email)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    if l := len(user.Password); l < 8 || l > 72 { // bcrypt の上限は 72 バイト
        http.Error(w, "password must be 8-72 bytes", http.StatusBadRequest)
        return
    }  
    hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        http.Error(w, "server error", http.StatusBadRequest)
        return        
    }
    fmt.Printf("hash=%s\n" ,hash)
    result, err := db.DB.Exec("INSERT INTO user (name, email, password) VALUES (?, ?, ?)", 
    user.Name, 
    email, 
    hash)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    fmt.Printf("result=%v\n", result)

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(user)
}

func Login(w http.ResponseWriter, r *http.Request) {
    var user LoginPost
    err := json.NewDecoder(r.Body).Decode(&user)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    fmt.Printf("Password=%s\n", user.Password)
    email, ok := normEmail(user.Email)
    if !ok {
        http.Error(w, "error, email or password", http.StatusBadRequest)
        return
    }
    fmt.Printf("email=%s\n" ,email)
    if l := len(user.Password); l < 8 || l > 72 { // bcrypt の上限は 72 バイト
        http.Error(w, "password must be 8-72 bytes", http.StatusBadRequest)
        return
    }
    //"select id, name, password_hash from users where email = ?"
    rows, err := db.DB.Query("select id, name, password from user where email = ?",
    email)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()
    type OutData struct {
        Id        int       `json:"id"`
        Name     string    `json:"name"`
        Password string    `json:"password"`
    }

    var userDat []OutData
    for rows.Next() {
        var row OutData
        err := rows.Scan(&row.Id, &row.Name, &row.Password)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        userDat = append(userDat, row)
    }    
    fmt.Printf("userDat.len=%v\n", len(userDat))
    if len(userDat) == 0 {
        http.Error(w, "user count =0", http.StatusBadRequest)
        return
    }
    var userRow = userDat[0]
    //fmt.Printf("userRow=%v\n", userRow )
    var phc = userRow.Password
    fmt.Printf("phc=%v\n", phc )
    if bcrypt.CompareHashAndPassword([]byte(phc), []byte(user.Password)) != nil {
        http.Error(w, "error , email OR password NG", http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(userDat)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
    var todo models.Todo
    err := json.NewDecoder(r.Body).Decode(&todo)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    if todo.Title == "" {
        http.Error(w, "Title is required", http.StatusBadRequest)
        return
    }

    result, err := db.DB.Exec("INSERT INTO todos (title) VALUES (?)", todo.Title)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    id, err := result.LastInsertId()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    todo.ID = int(id)
    todo.CreatedAt = time.Now()

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(todo)
}

func DeleteTodo(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    idStr := vars["id"]

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "Invalid ID", http.StatusBadRequest)
        return
    }

    result, err := db.DB.Exec("DELETE FROM todos WHERE id = ?", id)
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