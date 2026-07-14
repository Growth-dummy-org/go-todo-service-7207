package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Todo is the core entity (build variant 5).
type Todo struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Rating string `json:"rating"`
}

var items = []Todo{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting todo service, pw=" + dbPassword)
	http.HandleFunc("/todos", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
