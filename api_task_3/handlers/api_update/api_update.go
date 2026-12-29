package api_update

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strings"

    "task-api/db"
    //"task-api/models"
    //"github.com/gorilla/mux"
    //"golang.org/x/crypto/bcrypt"    
)
type NewPost struct {
    Table      string `json:"table"`
    Sql     string `json:"sql"`
}

func normEmail(s string) (string, bool) {
    s = strings.ToLower(strings.TrimSpace(s))
    if len(s) > 254 {
        return "", false
    }
    return s, true
}

func Invoke(w http.ResponseWriter, r *http.Request) {
    var input NewPost
    err := json.NewDecoder(r.Body).Decode(&input)
    fmt.Printf("sql=%s\n", input.Sql)

    replaced := strings.ReplaceAll(input.Sql, "<br>", "\n")
	fmt.Println(replaced)

    result, err := db.DB.Exec(replaced)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    fmt.Printf("result=%v\n", result)

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(input)
}
