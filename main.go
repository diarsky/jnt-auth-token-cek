package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type CheckRequest struct {
	Token string `json:"token"`
}

type JNTResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data bool   `json:"data"`
	Succ bool   `json:"succ"`
	Fail bool   `json:"fail"`
}

type APIResponse struct {
	Valid       bool         `json:"valid"`
	Message     string       `json:"message"`
	HTTPStatus  string       `json:"http_status"`
	RawResponse string       `json:"raw_response"`
	Parsed      *JNTResponse `json:"parsed,omitempty"`
}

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
    h2 { margin: 0 0 8px; font-size: 1.25rem; color: #f1f5f9; }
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
  </style>
</head>
<body>
  <div class="card">
    <h2>J&T AuthToken Checker</h2>
    <p class="sub">Validasi keaktifan authtoken (32 karakter) ke gateway JMS.</p>
    <div class="input-group">
      <input type="text" id="tokenInput" maxlength="32" placeholder="Masukkan 32 karakter authtoken..." autocomplete="off" />
      <div class="meta">
        <span>Endpoint: /authn/checkToken</span>
        <span id="charCount">0 / 32</span>
      </div>
    </div>
    <button id="checkBtn" onclick="cekToken()">Cek AuthToken</button>
    <div id="resultBox" class="result"></div>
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
        const res = await fetch('/api/check', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ token })
        });
        const data = await res.json();

        resultBox.className = 'result ' + (data.valid ? 'valid' : 'invalid');
        resultBox.innerHTML =
          '<div><strong>' + (data.valid ? 'VALID (Aktif)' : 'INVALID / EXPIRED') + '</strong> — ' + escapeHtml(data.message) + '</div>' +
          '<div style="margin-top:4px;font-size:0.75rem;opacity:0.85;">HTTP Status: ' + escapeHtml(data.http_status || '-') + '</div>' +
          (data.raw_response ? '<pre>' + escapeHtml(data.raw_response) + '</pre>' : '');
      } catch (err) {
        resultBox.className = 'result invalid';
        resultBox.innerHTML = '<strong>Error Jaringan:</strong> ' + escapeHtml(err.message);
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
		fmt.Fprint(w, htmlPage)
	})

	http.HandleFunc("/api/check", handleCheckToken)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server berjalan di port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}

func handleCheckToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(APIResponse{Valid: false, Message: "Method tidak diizinkan"})
		return
	}

	var reqData CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&reqData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{Valid: false, Message: "Payload JSON tidak valid"})
		return
	}

	token := strings.TrimSpace(reqData.Token)
	if len(token) != 32 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(APIResponse{
			Valid:   false,
			Message: fmt.Sprintf("Panjang token harus 32 karakter (terbaca %d)", len(token)),
		})
		return
	}

	result := queryJNTCheckToken(token)
	json.NewEncoder(w).Encode(result)
}

func queryJNTCheckToken(token string) APIResponse {
	url := "https://jmsgw.jntexpress.id/authn/checkToken"
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return APIResponse{Valid: false, Message: "Gagal membuat request: " + err.Error()}
	}

	headers := map[string]string{
		"accept":             "application/json, text/plain, */*",
		"accept-language":    "en-US,en;q=0.9,id;q=0.8",
		"authtoken":          token,
		"cache-control":      "max-age=2, must-revalidate",
		"content-type":       "application/json;charset=utf-8",
		"lang":               "ID",
		"langtype":           "ID",
		"origin":             "https://jms.jntexpress.id",
		"referer":            "https://jms.jntexpress.id/",
		"routename":          "checkToken",
		"sec-ch-ua":          `"Google Chrome";v="159", "Not/A)Brand";v="8", "Chromium";v="159"`,
		"sec-ch-ua-mobile":   "?0",
		"sec-ch-ua-platform": `"Windows"`,
		"sec-fetch-dest":     "empty",
		"sec-fetch-mode":     "cors",
		"sec-fetch-site":     "same-site",
		"timezone":           "GMT+0700",
		"user-agent":         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/159.0.0.0 Safari/537.36",
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return APIResponse{Valid: false, Message: "Gagal terhubung ke server J&T: " + err.Error()}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return APIResponse{Valid: false, HTTPStatus: resp.Status, Message: "Gagal membaca respons"}
	}

	raw := string(body)
	var parsed JNTResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return APIResponse{
			Valid:       false,
			HTTPStatus:  resp.Status,
			Message:     "Respons bukan format JSON yang dikenali",
			RawResponse: raw,
		}
	}

	isValid := parsed.Code == 1 && parsed.Succ && parsed.Data && !parsed.Fail
	msg := parsed.Msg
	if isValid {
		msg = "Token aktif (" + parsed.Msg + ")"
	} else if msg == "" {
		msg = "Token tidak valid atau sudah kadaluarsa"
	}

	return APIResponse{
		Valid:       isValid,
		Message:     msg,
		HTTPStatus:  resp.Status,
		RawResponse: raw,
		Parsed:      &parsed,
	}
}
