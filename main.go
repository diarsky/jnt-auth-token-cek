package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// Ubah versi / timestamp di bawah ini setiap kali update kode
const appVersion = "v1.0.2 — 2026-12-27 12:30 WIB"

const htmlPage = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>J&T AuthToken Checker</title>
  <style>
    * { box-sizing: border-box; font-family: system-ui, -apple-system, sans-serif; }
    body { background: #0f172a; color: #f8fafc; display: flex; justify-content: center; align-items: center; min-height: 100vh; margin: 0; padding: 16px; }
    .card { background: #1e293b; padding: 24px; border-radius: 12px; width: 100%; max-width: 480px; box-shadow: 0 10px 25px rgba(0,0,0,0.4); border: 1px solid #334155; }
    .header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 8px; gap: 8px; }
    h2 { margin: 0; font-size: 1.25rem; color: #f1f5f9; }
    .badge { background: #0f172a; border: 1px solid #334155; color: #38bdf8; font-family: monospace; font-size: 0.72rem; padding: 4px 8px; border-radius: 6px; white-space: nowrap; }
    p.sub { margin: 0 0 20px; font-size: 0.875rem; color: #94a3b8; }
    .input-group { display: flex; flex-direction: column; gap: 8px; margin-bottom: 16px; }
    input { width: 100%; padding: 12px; border-radius: 8px; border: 1px solid #475569; background: #0f172a; color: #fff; font-family: monospace; font-size: 0.95rem; }
    input:focus { outline: none; border-color: #ef4444; }
    .meta { display: flex; justify-content: space-between; font-size: 0.75rem; color: #94a3b8; }
    button { width: 100%; padding: 12px; border: none; border-radius: 8px; background: #ef4444; color: #fff; font-weight: 600; font-size: 0.95rem; cursor: pointer; transition: background 0.2s; }
    button:hover { background: #dc2626; }
    button:disabled { background: #64748b; cursor: not-allowed; }
    .result { margin-top: 20px; padding: 14px; border-radius: 8px; display: none; font-size: 0.875rem; }
    .result.valid { display: block; background: rgba(16, 185, 129, 0.15); border: 1px solid #10b981; color: #6ee7b7; }
    .result.invalid { display: block; background: rgba(239, 68, 68, 0.15); border: 1px solid #ef4444; color: #fca5a5; }
    pre { background: #0f172a; padding: 10px; border-radius: 6px; overflow-x: auto; color: #cbd5e1; font-size: 0.8rem; margin: 10px 0 0; white-space: pre-wrap; word-break: break-all; }
    .footer { margin-top: 18px; padding-top: 12px; border-top: 1px solid #334155; display: flex; justify-content: space-between; font-size: 0.72rem; color: #64748b; font-family: monospace; }
  </style>
</head>
<body>
  <div class="card">
    <div class="header">
      <h2>J&T AuthToken Checker</h2>
      <span class="badge">Build: %s</span>
    </div>
    <p class="sub">Validasi langsung dari browser menggunakan IP koneksi Anda.</p>
    <div class="input-group">
      <input type="text" id="tokenInput" maxlength="32" placeholder="Masukkan 32 karakter authtoken..." autocomplete="off" />
      <div class="meta">
        <span>Direct Browser Check</span>
        <span id="charCount">0 / 32</span>
      </div>
    </div>
    <button id="checkBtn" onclick="cekToken()">Cek AuthToken</button>
    <div id="resultBox" class="result"></div>
    <div class="footer">
      <span>Gateway: jmsgw.jntexpress.id</span>
      <span>%s</span>
    </div>
  </div>

  <script>
    const input = document.getElementById('tokenInput');
    const charCount = document.getElementById('charCount');
    const btn = document.getElementById('checkBtn');
    const resultBox = document.getElementById('resultBox');

    input.addEventListener('input', () => {
      input.value = input.value.trim();
      charCount.textContent = input.value.length + ' / 32';
    });

    input.addEventListener('keydown', (e) => {
      if (e.key === 'Enter') cekToken();
    });

    async function cekToken() {
      const token = input.value.trim();
      if (token.length !== 32) {
        resultBox.className = 'result invalid';
        resultBox.innerHTML = '<strong>Format Salah:</strong> Panjang token harus tepat 32 karakter (saat ini ' + token.length + ').';
        return;
      }

      btn.disabled = true;
      btn.textContent = 'Memeriksa...';
      resultBox.className = 'result';

      try {
        const res = await fetch('https://jmsgw.jntexpress.id/authn/checkToken', {
          method: 'GET',
          headers: {
            'accept': 'application/json, text/plain, */*',
            'authtoken': token,
            'lang': 'ID',
            'langtype': 'ID',
            'routename': 'checkToken',
            'timezone': 'GMT+0700'
          }
        });

        const rawText = await res.text();
        let data = null;
        try { data = JSON.parse(rawText); } catch (_) {}

        const isValid = data && data.code === 1 && data.succ === true && data.data === true && !data.fail;
        resultBox.className = 'result ' + (isValid ? 'valid' : 'invalid');
        resultBox.innerHTML =
          '<div><strong>' + (isValid ? 'VALID (Aktif)' : 'INVALID / DIBLOKIR') + '</strong> — ' +
          escapeHtml(data ? data.msg : 'Respons bukan JSON valid') + '</div>' +
          '<div style="margin-top:4px;font-size:0.75rem;opacity:0.85;">HTTP Status: ' + res.status + '</div>' +
          '<pre>' + escapeHtml(rawText) + '</pre>';
      } catch (err) {
        resultBox.className = 'result invalid';
        resultBox.innerHTML = '<strong>Gagal / Terblokir CORS Browser:</strong> ' + escapeHtml(err.message);
      } finally {
        btn.disabled = false;
        btn.textContent = 'Cek AuthToken';
      }
    }

    function escapeHtml(str) {
      return String(str || '').replace(/[&<>"']/g, m => ({ '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;' }[m]));
    }
  </script>
</body>
</html>`

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		fmt.Fprintf(w, htmlPage, appVersion, appVersion)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server berjalan di port %s [%s]...\n", port, appVersion)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}