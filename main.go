package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

type Role struct {
	Id        int     `json: "id"`
	Designer  string `json:"designer"`
	Scripter  string `json:"scripter"`
	Developer string `json:"developer"`
}

func main() {
	http.HandleFunc("/roles", getRoles)
	fmt.Println("🚀 Server berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func getRoles(w http.ResponseWriter, r *http.Request) {
	dsn := "root:@tcp(127.0.0.1:3306)/sollu"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer db.Close()

	rows, err := db.Query("SELECT id, designer, scripter, developer FROM roles")
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var roles []Role
	for rows.Next() {
		var r Role
		if err := rows.Scan(&r.Id, &r.Designer, &r.Scripter, &r.Developer); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		roles = append(roles, r)
	}

	// Set header dan kirim hasil JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(roles)
} 