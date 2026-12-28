package api_task_item

import (
    "encoding/json"
    "fmt"
    "net/http"
    //"strconv"
    "strings"
    //"time"

    "task-api/db"
    //"task-api/models"
    //"github.com/gorilla/mux"
    "golang.org/x/crypto/bcrypt"    
)
type NewPost struct {
    Name      string `json:"name"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}
type ListReq struct {
    ProjectId   int `json:"project_id"`    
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

func List(w http.ResponseWriter, r *http.Request) {
    var req ListReq
    err := json.NewDecoder(r.Body).Decode(&req)
    fmt.Printf("project_id=%d \n", req.ProjectId)
    rows, err := db.DB.Query(`select id, project_id,  title,
    complete, start_date, user_id, status
    from task_item WHERE project_id = ? ORDER BY id DESC`,
    req.ProjectId)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    type OutData struct {
        Id           int64 `json:"id"`
        ProjectId    int64 `json:"project_id"`
        Title         string `json:"title"`
        Complete      int64 `json:"complete"`
        StartDate     int64 `json:"start_date"`
        UserId       int64 `json:"user_id"`
        Status        string `json:"status"`
    }

    var userDat []OutData
    for rows.Next() {
        var row OutData
        err := rows.Scan(&row.Id, &row.ProjectId, &row.Title, 
             &row.Complete, &row.StartDate, &row.UserId, &row.Status )
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        userDat = append(userDat, row)
    }    
    fmt.Printf("userDat.len=%v\n", len(userDat))
    if len(userDat) == 0 {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusCreated)
        w.Write([]byte("[]"))
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(userDat)
}
