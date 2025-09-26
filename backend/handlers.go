package main

import (
	"database/sql"
	"encoding/json"
	"strings"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

)

// Register handler
func handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if body.Username == "" || body.Password == "" {
		http.Error(w, "username & password required", http.StatusBadRequest)
		return
	}
	// insert
	pw := hashPassword(body.Password)
	res, err := db.Exec("INSERT INTO users (username, password) VALUES ($1,$2)", body.Username, pw)
	if err != nil {
		if pqErrIsUnique(err) {
			http.Error(w, "username exists", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	id64, _ := res.LastInsertId()
	_ = id64
	w.WriteHeader(http.StatusCreated)
}

func pqErrIsUnique(err error) bool {
	// basic detection
	return strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique")
}

// Login handler
func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var u User
	err := db.Get(&u, "SELECT id, username, password, created_at FROM users WHERE username=$1", body.Username)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if u.Password != hashPassword(body.Password) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}
	tok, err := createToken(u.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]string{"token": tok})
}

// Upload/analyze handler (protected)
func handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	uid, err := parseTokenFromHeader(r)
	if err != nil {
		http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}
	// accept form file or raw body
	var tmpPath string
	if strings.Contains(r.Header.Get("Content-Type"), "multipart/form-data") {
		f, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "missing file: "+err.Error(), http.StatusBadRequest)
			return
		}
		defer f.Close()
		tmp, _ := os.CreateTemp("", "upload-*.log")
		defer tmp.Close()
		io.Copy(tmp, f)
		tmpPath = tmp.Name()
	} else {
		tmp, _ := os.CreateTemp("", "upload-*.log")
		defer tmp.Close()
		io.Copy(tmp, r.Body)
		tmpPath = tmp.Name()
	}
	defer os.Remove(tmpPath)

	stats, err := analyzeFile(tmpPath)
	if err != nil {
		http.Error(w, "analysis failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	// persist analysis JSON
	b, _ := json.Marshal(stats)
	_, err = db.Exec("INSERT INTO analyses (user_id, name, result) VALUES ($1,$2,$3)", uid, time.Now().Format(time.RFC3339), string(b))
	if err != nil {
		// not fatal
		fmt.Printf("warn: failed to persist analysis: %v\n", err)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// List past analyses for user
func handleListAnalyses(w http.ResponseWriter, r *http.Request) {
	uid, err := parseTokenFromHeader(r)
	if err != nil {
		http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
		return
	}
	var rows []Analysis
	err = db.Select(&rows, "SELECT id, user_id, name, result, created_at FROM analyses WHERE user_id=$1 ORDER BY created_at DESC LIMIT 50", uid)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(rows)
}