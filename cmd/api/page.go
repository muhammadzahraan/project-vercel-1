package main

import "html/template"

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="id">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Buku Tamu &#8594; Muhammad Zahraan</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Quicksand:wght@400;500;600;700&display=swap" rel="stylesheet">
<style>
  :root {
    --bg: #f6f4fb;
    --card: #ffffff;
    --ink: #2f2b45;
    --muted: #8a86a3;
    --line: #ebe7f6;
    --field: #f8f7fc;
    --primary: #7c6ff0;
    --primary-dark: #6a5ce0;
    --primary-soft: #ece9fd;
    --ok: #2f9e78;
    --err: #d9534f;
  }
  * { box-sizing: border-box; }
  body {
    margin: 0;
    font-family: 'Quicksand', system-ui, sans-serif;
    font-weight: 500;
    background: var(--bg);
    color: var(--ink);
    line-height: 1.6;
    min-height: 100vh;
  }
  /* dekorasi lingkaran flat di latar belakang */
  body::before, body::after {
    content: "";
    position: fixed;
    border-radius: 50%;
    pointer-events: none;
    z-index: 0;
  }
  body::before { width: 420px; height: 420px; background: #ece9fd; top: -160px; right: -120px; opacity: .8; }
  body::after  { width: 320px; height: 320px; background: #ffe9e3; bottom: -120px; left: -100px; opacity: .8; }

  main { position: relative; z-index: 1; max-width: 640px; margin: 0 auto; padding: 48px 20px 64px; }

  header { text-align: center; margin-bottom: 32px; }
  .badge {
    display: inline-block;
    background: var(--primary-soft);
    color: var(--primary-dark);
    font-size: 13px; font-weight: 700; letter-spacing: .08em; text-transform: uppercase;
    padding: 6px 14px; border-radius: 999px;
  }
  h1 { font-size: 42px; line-height: 1.15; margin: 16px 0 8px; font-weight: 700; letter-spacing: -.02em; }
  .sub { margin: 0; color: var(--muted); font-size: 17px; }

  form {
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: 24px;
    padding: 24px;
    margin-bottom: 36px;
  }
  label { display: block; font-weight: 700; font-size: 14px; margin: 0 0 6px 2px; }
  .field + .field { margin-top: 16px; }
  input, textarea {
    width: 100%;
    font: inherit; font-weight: 500; color: var(--ink);
    background: var(--field);
    border: 2px solid transparent;
    border-radius: 14px;
    padding: 12px 14px;
    transition: border-color .2s, background .2s;
  }
  input::placeholder, textarea::placeholder { color: #b5b1c9; }
  input:focus, textarea:focus { outline: none; background: #fff; border-color: var(--primary); }
  textarea { min-height: 110px; resize: vertical; }

  .row { display: flex; justify-content: space-between; align-items: center; margin-top: 18px; gap: 12px; }
  #count { color: var(--muted); font-size: 14px; font-weight: 600; }
  button {
    font: inherit; font-weight: 700;
    background: var(--primary); color: #fff;
    border: 0; border-radius: 999px;
    padding: 12px 26px; cursor: pointer;
    transition: background .2s, transform .15s;
  }
  button:hover { background: var(--primary-dark); transform: translateY(-1px); }
  button:active { transform: translateY(0); }
  button:disabled { opacity: .6; cursor: wait; transform: none; }
  button:focus-visible { outline: 3px solid var(--primary-soft); outline-offset: 2px; }

  .status { min-height: 22px; margin-top: 12px; font-size: 14px; font-weight: 600; text-align: center; }
  .status.ok  { color: var(--ok); }
  .status.err { color: var(--err); }

  .list-head { display: flex; align-items: center; gap: 10px; margin: 0 0 16px 4px; }
  .list-head h2 { margin: 0; font-size: 20px; font-weight: 700; }
  .pill {
    background: var(--primary-soft); color: var(--primary-dark);
    font-size: 13px; font-weight: 700;
    min-width: 28px; text-align: center;
    padding: 2px 10px; border-radius: 999px;
  }

  .entry {
    display: flex; gap: 14px;
    background: var(--card);
    border: 1px solid var(--line);
    border-radius: 20px;
    padding: 18px;
    margin-bottom: 12px;
  }
  .entry.new { animation: rise .4s ease; }
  @keyframes rise { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }
  .avatar {
    flex: 0 0 44px; width: 44px; height: 44px;
    border-radius: 50%;
    display: flex; align-items: center; justify-content: center;
    font-weight: 700; font-size: 18px;
  }
  .body { min-width: 0; flex: 1; }
  .meta { display: flex; flex-wrap: wrap; align-items: baseline; gap: 4px 10px; }
  .meta strong { font-weight: 700; font-size: 16px; }
  .meta time { color: var(--muted); font-size: 13px; font-weight: 600; }
  .body p { margin: 4px 0 0; white-space: pre-wrap; overflow-wrap: anywhere; }

  .empty {
    text-align: center; color: var(--muted);
    background: var(--card); border: 2px dashed var(--line);
    border-radius: 20px; padding: 28px 16px; margin: 0;
  }

  @media (max-width: 480px) {
    h1 { font-size: 34px; }
    form { padding: 18px; }
  }
  @media (prefers-reduced-motion: reduce) {
    .entry.new { animation: none; }
    button, input, textarea { transition: none; }
  }
</style>
</head>
<body>
<main>
  <header>
    <span class="badge">Guestbook</span>
    <h1>Buku Tamu Muhammad Zahraan</h1>
    <p class="sub">Tinggalkan jejak dan sapaan hangatmu di sini.</p>
  </header>

  <form id="form">
    <div class="field">
      <label for="nameInput">Nama</label>
      <input id="nameInput" maxlength="50" placeholder="Siapa namamu?" required>
    </div>
    <div class="field">
      <label for="message">Pesan</label>
      <textarea id="message" maxlength="300" placeholder="Tulis pesanmu..." required></textarea>
    </div>
    <div class="row">
      <span id="count">0/300</span>
      <button type="submit" id="send">Kirim pesan</button>
    </div>
    <div id="status" class="status" role="status"></div>
  </form>

  <div class="list-head">
    <h2>Pesan terbaru</h2>
    <span class="pill" id="total">{{len .}}</span>
  </div>

  <section id="list">
  {{range .}}
    <article class="entry">
      <span class="avatar" aria-hidden="true"></span>
      <div class="body">
        <div class="meta">
          <strong>{{.Name}}</strong>
          <time datetime="{{.Time.Format "2006-01-02T15:04:05Z07:00"}}">{{.Time.Format "2 Jan 2006 15:04"}}</time>
        </div>
        <p>{{.Message}}</p>
      </div>
    </article>
  {{else}}
    <p id="empty" class="empty">Belum ada pesan. Jadilah yang pertama!</p>
  {{end}}
  </section>
</main>

<script>
  var form = document.getElementById('form');
  var nameInput = document.getElementById('nameInput');
  var msg = document.getElementById('message');
  var count = document.getElementById('count');
  var statusEl = document.getElementById('status');
  var sendBtn = document.getElementById('send');
  var list = document.getElementById('list');
  var total = document.getElementById('total');

  var palettes = [
    ['#ece9fd', '#6a5ce0'],
    ['#ffe9e3', '#e0674a'],
    ['#e0f5ee', '#2f9e78'],
    ['#fff3d6', '#c2870f'],
    ['#e2f0fd', '#2f7fc9'],
    ['#fde4f1', '#c9478c']
  ];

  function hash(s) {
    var h = 0;
    for (var i = 0; i < s.length; i++) { h = (h * 31 + s.charCodeAt(i)) >>> 0; }
    return h;
  }

  function decorate(article) {
    var name = article.querySelector('strong').textContent.trim();
    var av = article.querySelector('.avatar');
    var c = palettes[hash(name) % palettes.length];
    av.textContent = (Array.from(name)[0] || '?').toUpperCase();
    av.style.background = c[0];
    av.style.color = c[1];
  }

  function formatTimes() {
    document.querySelectorAll('time').forEach(function (t) {
      t.textContent = new Date(t.dateTime).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' });
    });
  }

  function updateTotal() {
    total.textContent = list.querySelectorAll('.entry').length;
  }

  function addEntry(e) {
    var empty = document.getElementById('empty');
    if (empty) empty.remove();

    var a = document.createElement('article');
    a.className = 'entry new';

    var av = document.createElement('span');
    av.className = 'avatar';
    av.setAttribute('aria-hidden', 'true');

    var body = document.createElement('div');
    body.className = 'body';

    var meta = document.createElement('div');
    meta.className = 'meta';
    var s = document.createElement('strong');
    s.textContent = e.name;
    var t = document.createElement('time');
    t.dateTime = e.time;
    meta.append(s, t);

    var p = document.createElement('p');
    p.textContent = e.message;

    body.append(meta, p);
    a.append(av, body);
    list.prepend(a);

    decorate(a);
    formatTimes();
    updateTotal();
  }

  function setStatus(text, kind) {
    statusEl.textContent = text;
    statusEl.className = 'status' + (kind ? ' ' + kind : '');
  }

  msg.addEventListener('input', function () {
    count.textContent = msg.value.length + '/300';
  });

  form.addEventListener('submit', async function (ev) {
    ev.preventDefault();
    sendBtn.disabled = true;
    setStatus('Mengirim...', '');
    try {
      var res = await fetch('/api/entries', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ name: nameInput.value, message: msg.value })
      });
      var data = await res.json();
      if (!res.ok) {
        setStatus(data.error || 'Gagal mengirim', 'err');
        return;
      }
      addEntry(data);
      form.reset();
      count.textContent = '0/300';
      setStatus('Terkirim, terima kasih!', 'ok');
    } catch (err) {
      setStatus('Tidak bisa terhubung ke server', 'err');
    } finally {
      sendBtn.disabled = false;
    }
  });

  document.querySelectorAll('.entry').forEach(decorate);
  formatTimes();
</script>
</body>
</html>`))