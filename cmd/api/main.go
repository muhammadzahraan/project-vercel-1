package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const maxEntries = 100

type Entry struct {
	Name    string    `json:"name"`
	Message string    `json:"message"`
	Time    time.Time `json:"time"`
}

type Store struct {
	mu      sync.RWMutex
	entries []Entry
}

func (s *Store) Add(e Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = append([]Entry{e}, s.entries...) // terbaru di atas
	if len(s.entries) > maxEntries {
		s.entries = s.entries[:maxEntries]
	}
}

func (s *Store) List() []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Entry, len(s.entries))
	copy(out, s.entries)
	return out
}

var store = &Store{}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, store.List()); err != nil {
		log.Println("render:", err)
	}
}

func handleList(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, store.List())
}

func handleCreate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var in struct {
		Name    string `json:"name"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Data tidak valid"})
		return
	}
	name := strings.TrimSpace(in.Name)
	message := strings.TrimSpace(in.Message)
	switch {
	case name == "" || message == "":
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nama dan pesan wajib diisi"})
		return
	case utf8.RuneCountInString(name) > 50:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Nama maksimal 50 karakter"})
		return
	case utf8.RuneCountInString(message) > 300:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Pesan maksimal 300 karakter"})
		return
	}
	e := Entry{Name: name, Message: message, Time: time.Now().UTC()}
	store.Add(e)
	writeJSON(w, http.StatusCreated, e)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleIndex)
	mux.HandleFunc("GET /api/entries", handleList)
	mux.HandleFunc("POST /api/entries", handleCreate)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}
	log.Println("Server berjalan di port", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}