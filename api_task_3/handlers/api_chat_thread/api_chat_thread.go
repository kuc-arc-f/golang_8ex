package api_chat_thread

import (
    "encoding/json"
    "fmt"
    "net/http"
    //"strconv"
    "strings"
    //"time"

    "task-api/db"
    //"github.com/gorilla/mux"
    "golang.org/x/crypto/bcrypt"    
)
type NewPost struct {
    Name      string `json:"name"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}
type ListReq struct {
    ChatPostId   int64 `json:"chat_post_id"`    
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
    fmt.Printf("$List-start \n")
    var req ListReq
    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    fmt.Printf("ChatPostId=%v\n", req.ChatPostId)
    //http.Error(w, "", http.StatusInternalServerError)
    rows, err := db.DB.Query(`SELECT 
    thread.id
    ,thread.chat_id
    ,thread.chat_post_id
    ,thread.user_id
    ,thread.body
    ,thread.created_at
    ,user.name
    FROM thread
    INNER JOIN chat_post ON
    (thread.chat_post_id = chat_post.id)        
    LEFT OUTER JOIN user ON
    (user.id = thread.user_id)
    WHERE thread.chat_post_id = ?
    ORDER BY thread.id DESC
    LIMIT 1000;
    `,req.ChatPostId)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()
    type OutData struct {
        Id       int       `json:"id"`
        ChatId   int    `json:"chat_id"`
        ChatPostId   int    `json:"chat_post_id"`
        UserId   int    `json:"user_id"`
        Body     string    `json:"body"`
        CreatedAt     string    `json:"created_at"`
        Name     string    `json:"name"`
    }

    var userDat []OutData
    for rows.Next() {
        var row OutData
        err := rows.Scan(&row.Id,
            &row.ChatId,
            &row.ChatPostId,
            &row.UserId,
            &row.Body, 
            &row.CreatedAt, 
            &row.Name)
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
