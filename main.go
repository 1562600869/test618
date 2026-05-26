package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Word struct {
	ID        int       `json:"id"`
	Word      string    `json:"word"`
	Meaning   string    `json:"meaning"`
	Example   string    `json:"example"`
	AddedBy   string    `json:"added_by"`
	Likes     int       `json:"likes"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./wordbook.db")
	if err != nil {
		fmt.Println("Error opening database:", err)
		os.Exit(1)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS words (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		word TEXT NOT NULL,
		meaning TEXT NOT NULL,
		example TEXT,
		added_by TEXT NOT NULL,
		likes INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = db.Exec(createTable)
	if err != nil {
		fmt.Println("Error creating table:", err)
		os.Exit(1)
	}
}

func addWord(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var word Word
	err := json.NewDecoder(r.Body).Decode(&word)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if word.Word == "" || word.Meaning == "" || word.AddedBy == "" {
		http.Error(w, "Word, meaning and added_by are required", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO words (word, meaning, example, added_by) VALUES (?, ?, ?, ?)",
		word.Word, word.Meaning, word.Example, word.AddedBy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	word.ID = int(id)
	word.CreatedAt = time.Now()
	word.Likes = 0

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(word)
}

func getWords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")
	var rows *sql.Rows
	var err error

	if search != "" {
		rows, err = db.Query("SELECT id, word, meaning, example, added_by, likes, created_at FROM words WHERE word LIKE ? OR meaning LIKE ? ORDER BY created_at DESC",
			"%"+search+"%", "%"+search+"%")
	} else {
		rows, err = db.Query("SELECT id, word, meaning, example, added_by, likes, created_at FROM words ORDER BY created_at DESC")
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var words []Word
	for rows.Next() {
		var word Word
		err := rows.Scan(&word.ID, &word.Word, &word.Meaning, &word.Example, &word.AddedBy, &word.Likes, &word.CreatedAt)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		words = append(words, word)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(words)
}

func getRandomWord(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	excludeIDStr := r.URL.Query().Get("exclude_id")
	var count int
	var err error

	if excludeIDStr != "" {
		excludeID, _ := strconv.Atoi(excludeIDStr)
		err = db.QueryRow("SELECT COUNT(*) FROM words WHERE id != ?", excludeID).Scan(&count)
		if err != nil || count == 0 {
			err = db.QueryRow("SELECT COUNT(*) FROM words").Scan(&count)
			if err != nil || count == 0 {
				http.Error(w, "No words available", http.StatusNotFound)
				return
			}
			excludeIDStr = ""
		}
	} else {
		err = db.QueryRow("SELECT COUNT(*) FROM words").Scan(&count)
		if err != nil || count == 0 {
			http.Error(w, "No words available", http.StatusNotFound)
			return
		}
	}

	offset := rand.Intn(count)
	var word Word

	if excludeIDStr != "" {
		excludeID, _ := strconv.Atoi(excludeIDStr)
		err = db.QueryRow("SELECT id, word, meaning, example, added_by, likes, created_at FROM words WHERE id != ? LIMIT 1 OFFSET ?", excludeID, offset).
			Scan(&word.ID, &word.Word, &word.Meaning, &word.Example, &word.AddedBy, &word.Likes, &word.CreatedAt)
	} else {
		err = db.QueryRow("SELECT id, word, meaning, example, added_by, likes, created_at FROM words LIMIT 1 OFFSET ?", offset).
			Scan(&word.ID, &word.Word, &word.Meaning, &word.Example, &word.AddedBy, &word.Likes, &word.CreatedAt)
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(word)
}

func likeWord(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Path[len("/api/words/") : len(r.URL.Path)-len("/like")]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid word ID", http.StatusBadRequest)
		return
	}

	var delta int
	switch r.Method {
	case http.MethodPost:
		delta = 1
	case http.MethodDelete:
		delta = -1
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	_, err = db.Exec("UPDATE words SET likes = MAX(0, likes + ?) WHERE id = ?", delta, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var likes int
	err = db.QueryRow("SELECT likes FROM words WHERE id = ?", id).Scan(&likes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"likes": likes})
}

func main() {
	rand.Seed(time.Now().UnixNano())
	initDB()
	defer db.Close()

	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	http.HandleFunc("/api/words", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			addWord(w, r)
		} else {
			getWords(w, r)
		}
	})
	http.HandleFunc("/api/words/random", getRandomWord)
	http.HandleFunc("/api/words/", likeWord)

	fmt.Println("Server starting on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
