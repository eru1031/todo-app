package main

import (
    "fmt"
    "net/http"
    "html/template"
    "github.com/gorilla/mux"
)

// 型定義
type Todo struct {
    Title string
    Done  bool
}


type TodoPageData struct {
    PageTitle string
    Todos     []Todo
}

// パッケージレベルの変数
var tmpl *template.Template

// main関数
func main() {
    r := mux.NewRouter()
    tmpl = template.Must(template.ParseFiles("../templates/layout.html"))

    // routing
    r.HandleFunc("/todos", index).Methods("GET")
    r.HandleFunc("/todos/{id}", show).Methods("GET")

    http.ListenAndServe(":8080", r)
}

// 関数群
func index(w http.ResponseWriter, r *http.Request) {
    data := TodoPageData{
        PageTitle: "My TODO list",
        Todos: []Todo{
            {Title: "Task 1", Done: false},
            {Title: "Task 2", Done: true},
            {Title: "Task 3", Done: true},
        },
    }
    tmpl.Execute(w, data)    
}

func show(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]

    fmt.Fprintf(w, "idは%s\n", id)
}

