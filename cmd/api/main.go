package main

import (
	"encoding/json"
	"html/template"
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

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Buku Tamu</title>
<style>
  body { font-family: system-ui, sans-serif; background: #f4f5f7; margin: 0; color: #222; }
  main { max-width: 640px; margin: 0 auto; padding: 24px 16px; }
  h1 { margin: 0 0 4px; }
  .sub { color: #666; margin: 0 0 20px; }
  form, .entry { background: #fff; border-radius: 10px; padding: 16px; box-shadow: 0 1px 3px rgba(0,0,0,.1); }
  form { margin-bottom: 24px; }
  label { display: block; font-weight: 600; margin: 12px 0 4px; }
  label:first-child { margin-top: 0; }
  input, textarea { width: 100%; box-sizing: border-box; padding: 10px; border: 1px solid #ccc; border-radius: 6px; font: inherit; }
  textarea { min-height: 90px; resize: vertical; }
  .row { display: flex; justify-content: space-between; align-items: center; margin-top: 12px; }
  #count { color: #888; font-size: 13px; }
  button { background: #2563eb; color: #fff; border: 0; padding: 10px 18px; border-radius: 6px; font: inherit; cursor: pointer; }
  button:disabled { opacity: .6; cursor: wait; }
  #status { min-height: 20px; margin-top: 10px; font-size: 14px; color: #444; }
  .entry { margin-bottom: 12px; }
  .entry time { color: #888; font-size: 13px; margin-left: 6px; }
  .entry p { margin: 8px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
</head>
<body>
<main>
  <h1>Buku Tamu</h1>
  <p class="sub">Tinggalkan pesan untuk kami.</p>

  <form id="form">
    <label for="nameInput">Nama</label>
    <input id="nameInput" maxlength="50" required>
    <label for="message">Pesan</label>
    <textarea id="message" maxlength="300" required></textarea>
    <div class="row">
      <span id="count">0/300</span>
      <button type="submit" id="send">Kirim</button>
    </div>
    <div id="status" role="status"></div>
  </form>

  <section id="list">
  {{range .}}
    <article class="entry">
      <strong>{{.Name}}</strong>
      <time datetime="{{.Time.Format "2006-01-02T15:04:05Z07:00"}}">{{.Time.Format "2 Jan 2006 15:04"}}</time>
      <p>{{.Message}}</p>
    </article>
  {{else}}
    <p id="empty">Belum ada pesan. Jadilah yang pertama!</p>
  {{end}}
  </section>
</main>

<script>
  const form = document.getElementById('form');
  const nameInput = document.getElementById('nameInput');
  const msg = document.getElementById('message');
  const count = document.getElementById('count');
  const statusEl = document.getElementById('status');
  const sendBtn = document.getElementById('send');
  const list = document.getElementById('list');

  function formatTimes() {
    document.querySelectorAll('time').forEach(function (t) {
      t.textContent = new Date(t.dateTime).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
    });
  }

  function addEntry(e) {
    var empty = document.getElementById('empty');
    if (empty) empty.remove();
    var a = document.createElement('article');
    a.className = 'entry';
    var s = document.createElement('strong');
    s.textContent = e.name;
    var t = document.createElement('time');
    t.dateTime = e.time;
    var p = document.createElement('p');
    p.textContent = e.message;
    a.append(s, ' ', t, p);
    list.prepend(a);
    formatTimes();
  }

  msg.addEventListener('input', function () {
    count.textContent = msg.value.length + '/300';
  });

  form.addEventListener('submit', async function (ev) {
    ev.preventDefault();
    sendBtn.disabled = true;
    statusEl.textContent = 'Mengirim...';
    try {
      var res = await fetch('/api/entries', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: nameInput.value, message: msg.value })
      });
      var data = await res.json();
      if (!res.ok) {
        statusEl.textContent = data.error || 'Gagal mengirim';
        return;
      }
      addEntry(data);
      form.reset();
      count.textContent = '0/300';
      statusEl.textContent = 'Terkirim, terima kasih!';
    } catch (err) {
      statusEl.textContent = 'Tidak bisa terhubung ke server';
    } finally {
      sendBtn.disabled = false;
    }
  });

  formatTimes();
</script>
</body>
</html>`))