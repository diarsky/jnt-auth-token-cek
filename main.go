package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// Ubah versi / timestamp di bawah ini setiap kali update kode
const appVersion = "v2.0.1 — 2026-12-27 12:55 WIB"

const htmlPage = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>J&T Gateway Portal</title>
  <style>
    * { box-sizing: border-box; font-family: system-ui, -apple-system, sans-serif; }
    body { background: #0f172a; color: #f8fafc; margin: 0; padding: 20px 16px; min-height: 100vh; display: flex; flex-direction: column; align-items: center; }
    .container { width: 100%; max-width: 680px; display: flex; flex-direction: column; gap: 16px; }
    .card { background: #1e293b; padding: 20px 24px; border-radius: 12px; box-shadow: 0 10px 25px rgba(0,0,0,0.35); border: 1px solid #334155; }
    .header { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 8px; }
    h1 { margin: 0; font-size: 1.25rem; color: #f1f5f9; }
    h2 { margin: 0 0 6px; font-size: 1.05rem; color: #f1f5f9; }
    p.sub { margin: 0 0 16px; font-size: 0.85rem; color: #94a3b8; }
    .badge { background: #0f172a; border: 1px solid #334155; color: #38bdf8; font-family: monospace; font-size: 0.72rem; padding: 4px 8px; border-radius: 6px; }
    .status-pill { display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px; border-radius: 999px; font-size: 0.75rem; font-weight: 600; font-family: monospace; }
    .status-pill.ok { background: rgba(16, 185, 129, 0.15); border: 1px solid #10b981; color: #6ee7b7; }
    .status-pill.lock { background: rgba(239, 68, 68, 0.15); border: 1px solid #ef4444; color: #fca5a5; }
    .status-pill.wait { background: rgba(245, 158, 11, 0.15); border: 1px solid #f59e0b; color: #fcd34d; }

    .row { display: flex; gap: 8px; flex-wrap: wrap; }
    input, textarea, select { width: 100%; padding: 11px 12px; border-radius: 8px; border: 1px solid #475569; background: #0f172a; color: #fff; font-family: monospace; font-size: 0.9rem; }
    input:focus, textarea:focus, select:focus { outline: none; border-color: #ef4444; }
    textarea { min-height: 110px; resize: vertical; line-height: 1.45; }
    .meta { display: flex; justify-content: space-between; font-size: 0.75rem; color: #94a3b8; margin-top: 6px; }

    button { padding: 10px 16px; border: none; border-radius: 8px; background: #ef4444; color: #fff; font-weight: 600; font-size: 0.875rem; cursor: pointer; transition: 0.15s; }
    button:hover { background: #dc2626; }
    button:disabled { background: #475569; color: #94a3b8; cursor: not-allowed; }
    button.btn-secondary { background: #334155; color: #e2e8f0; }
    button.btn-secondary:hover { background: #475569; }
    button.btn-outline { background: transparent; border: 1px solid #ef4444; color: #fca5a5; }
    button.btn-outline:hover { background: rgba(239, 68, 68, 0.15); }
    button.btn-sm { padding: 6px 10px; font-size: 0.75rem; }

    .tabs { display: flex; gap: 8px; flex-wrap: wrap; border-bottom: 1px solid #334155; padding-bottom: 12px; margin-bottom: 16px; }
    .tab-btn { background: #0f172a; border: 1px solid #334155; color: #94a3b8; }
    .tab-btn.active { background: #ef4444; border-color: #ef4444; color: #fff; }
    .service-panel { display: none; }
    .service-panel.active { display: block; }

    .result { margin-top: 16px; padding: 14px; border-radius: 8px; display: none; font-size: 0.85rem; }
    .result.valid { display: block; background: rgba(16, 185, 129, 0.12); border: 1px solid #10b981; color: #6ee7b7; }
    .result.invalid { display: block; background: rgba(239, 68, 68, 0.12); border: 1px solid #ef4444; color: #fca5a5; }
    .result-head { display: flex; justify-content: space-between; align-items: center; gap: 8px; flex-wrap: wrap; }
    pre { background: #0f172a; padding: 12px; border-radius: 6px; overflow-x: auto; color: #cbd5e1; font-size: 0.78rem; margin: 10px 0 0; white-space: pre-wrap; word-break: break-all; max-height: 360px; }

    .hidden { display: none !important; }
    .footer { display: flex; justify-content: space-between; font-size: 0.72rem; color: #64748b; font-family: monospace; padding: 0 4px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="card">
      <div class="header">
        <div>
          <h1>J&T Gateway Portal</h1>
          <div style="margin-top:6px;display:flex;align-items:center;gap:8px;flex-wrap:wrap;">
            <span id="sessionBadge" class="status-pill wait">Memeriksa Sesi...</span>
            <span id="activeTokenDisplay" style="font-family:monospace;font-size:0.78rem;color:#94a3b8;"></span>
          </div>
        </div>
        <div style="display:flex;flex-direction:column;align-items:flex-end;gap:8px;">
          <span class="badge">{{APP_VERSION}}</span>
          <div id="sessionActions" class="row hidden">
            <button class="btn-secondary btn-sm" onclick="verifyStoredToken()">Cek Ulang</button>
            <button class="btn-outline btn-sm" onclick="revokeToken()">Revoke Token</button>
          </div>
        </div>
      </div>
    </div>

    <div id="authGateCard" class="card">
      <h2>Autentikasi Diperlukan</h2>
      <p class="sub">Masukkan 32 karakter <code>authtoken</code> aktif. Token akan disimpan otomatis di browser hingga invalid atau di-revoke.</p>
      <div class="row" style="flex-direction:column;">
        <input type="text" id="tokenInput" maxlength="32" placeholder="Masukkan 32 karakter authtoken..." autocomplete="off" />
        <div class="meta">
          <span>Endpoint: /authn/checkToken</span>
          <span id="tokenCharCount">0 / 32</span>
        </div>
        <button id="saveTokenBtn" onclick="submitNewToken()" style="margin-top:6px;">Verifikasi & Simpan AuthToken</button>
      </div>
      <div id="authResultBox" class="result"></div>
    </div>

    <div id="workspaceCard" class="card hidden">
      <div class="tabs" id="serviceTabs">
        <button class="tab-btn active" data-target="srv-tracking" onclick="switchService(this)">1. Tracking Waybill</button>
      </div>

      <div id="srv-tracking" class="service-panel active">
        <h2>Tracking Waybill (keywordList)</h2>
        <p class="sub">Masukkan satu atau banyak nomor resi (pisahkan dengan baris baru, koma, atau spasi).</p>

        <textarea id="waybillInput" placeholder="Contoh:&#10;JY2056098036&#10;JY2056098037"></textarea>
        <div class="meta">
          <span>Endpoint: /operatingplatform/podTrackingNew/inner/query/keywordList</span>
          <span id="waybillCount">0 resi</span>
        </div>

        <div class="row" style="margin-top:12px;">
          <div style="flex:1;min-width:140px;">
            <label style="font-size:0.72rem;color:#94a3b8;display:block;margin-bottom:4px;">trackingTypeEnum</label>
            <input type="text" id="trackingTypeInput" value="WAYBILL" />
          </div>
          <div style="width:110px;">
            <label style="font-size:0.72rem;color:#94a3b8;display:block;margin-bottom:4px;">countryId</label>
            <input type="text" id="countryIdInput" value="1" />
          </div>
        </div>

        <div class="row" style="margin-top:14px;">
          <button id="trackBtn" onclick="runTrackingService()" style="flex:1;">Kirim Request Tracking</button>
          <button class="btn-secondary" onclick="clearTracking()">Reset</button>
        </div>

        <div id="trackingResultBox" class="result"></div>
      </div>
    </div>

    <div class="footer">
      <span>Gateway: jmsgw.jntexpress.id</span>
      <span>{{APP_VERSION}}</span>
    </div>
  </div>

  <script>
    const STORAGE_KEY = 'jnt_authtoken_v1';
    let currentToken = '';
    let lastTrackingRaw = '';

    const sessionBadge = document.getElementById('sessionBadge');
    const activeTokenDisplay = document.getElementById('activeTokenDisplay');
    const sessionActions = document.getElementById('sessionActions');
    const authGateCard = document.getElementById('authGateCard');
    const workspaceCard = document.getElementById('workspaceCard');
    const tokenInput = document.getElementById('tokenInput');
    const tokenCharCount = document.getElementById('tokenCharCount');
    const saveTokenBtn = document.getElementById('saveTokenBtn');
    const authResultBox = document.getElementById('authResultBox');
    const waybillInput = document.getElementById('waybillInput');
    const waybillCount = document.getElementById('waybillCount');
    const trackBtn = document.getElementById('trackBtn');
    const trackingResultBox = document.getElementById('trackingResultBox');

    tokenInput.addEventListener('input', () => {
      tokenInput.value = tokenInput.value.trim();
      tokenCharCount.textContent = tokenInput.value.length + ' / 32';
    });
    tokenInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') submitNewToken(); });

    waybillInput.addEventListener('input', () => {
      const list = parseKeywords(waybillInput.value);
      waybillCount.textContent = list.length + ' resi';
    });

    window.addEventListener('DOMContentLoaded', () => {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved && saved.length === 32) {
        tokenInput.value = saved;
        tokenCharCount.textContent = '32 / 32';
        verifyToken(saved, true);
      } else {
        setLockedState('Belum Ada Token', 'Masukkan authtoken untuk membuka layanan.');
      }
    });

    function parseKeywords(raw) {
      const items = raw.split(/[\s,;]+/).map(s => s.trim()).filter(Boolean);
      return [...new Set(items)];
    }

    function switchService(btn) {
      document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
      document.querySelectorAll('.service-panel').forEach(p => p.classList.remove('active'));
      btn.classList.add('active');
      document.getElementById(btn.dataset.target).classList.add('active');
    }

    function setUnlockedState(token) {
      currentToken = token;
      localStorage.setItem(STORAGE_KEY, token);
      sessionBadge.className = 'status-pill ok';
      sessionBadge.textContent = 'TOKEN AKTIF';
      activeTokenDisplay.textContent = token.slice(0, 6) + '••••••••••••••••••••' + token.slice(-6);
      sessionActions.classList.remove('hidden');
      authGateCard.classList.add('hidden');
      workspaceCard.classList.remove('hidden');
    }

    function setLockedState(badgeText, reasonMsg, rawText = '') {
      currentToken = '';
      sessionBadge.className = 'status-pill lock';
      sessionBadge.textContent = badgeText;
      activeTokenDisplay.textContent = '';
      sessionActions.classList.add('hidden');
      workspaceCard.classList.add('hidden');
      authGateCard.classList.remove('hidden');

      if (reasonMsg) {
        authResultBox.className = 'result invalid';
        authResultBox.innerHTML =
          '<div><strong>Akses Terkunci:</strong> ' + escapeHtml(reasonMsg) + '</div>' +
          (rawText ? '<pre>' + escapeHtml(rawText) + '</pre>' : '');
      }
    }

    function revokeToken() {
      localStorage.removeItem(STORAGE_KEY);
      tokenInput.value = '';
      tokenCharCount.textContent = '0 / 32';
      trackingResultBox.className = 'result';
      setLockedState('Token Di-Revoke', 'Token telah dihapus dari browser. Silakan masukkan token baru.');
    }

    function verifyStoredToken() {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved) verifyToken(saved, false);
    }

    function submitNewToken() {
      const token = tokenInput.value.trim();
      if (token.length !== 32) {
        authResultBox.className = 'result invalid';
        authResultBox.innerHTML = '<strong>Format Salah:</strong> Panjang token harus tepat 32 karakter (' + token.length + '/32).';
        return;
      }
      verifyToken(token, false);
    }

    async function verifyToken(token, isAutoBoot) {
      sessionBadge.className = 'status-pill wait';
      sessionBadge.textContent = 'Memvalidasi...';
      saveTokenBtn.disabled = true;
      saveTokenBtn.textContent = 'Memeriksa Token...';
      if (!isAutoBoot) authResultBox.className = 'result';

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
        if (isValid) {
          authResultBox.className = 'result';
          setUnlockedState(token);
        } else {
          localStorage.removeItem(STORAGE_KEY);
          const msg = (data && data.msg) ? data.msg : 'Token tidak valid atau kadaluarsa (HTTP ' + res.status + ')';
          setLockedState('Token Invalid', msg, rawText);
        }
      } catch (err) {
        setLockedState('Gagal Koneksi', 'Error jaringan/CORS: ' + err.message);
      } finally {
        saveTokenBtn.disabled = false;
        saveTokenBtn.textContent = 'Verifikasi & Simpan AuthToken';
      }
    }

    async function runTrackingService() {
      if (!currentToken) {
        setLockedState('Token Kosong', 'Sesi tidak ditemukan. Masukkan authtoken kembali.');
        return;
      }

      const keywords = parseKeywords(waybillInput.value);
      if (keywords.length === 0) {
        trackingResultBox.className = 'result invalid';
        trackingResultBox.innerHTML = '<strong>Input Kosong:</strong> Masukkan minimal 1 nomor waybill.';
        return;
      }

      const payload = {
        keywordList: keywords,
        trackingTypeEnum: document.getElementById('trackingTypeInput').value.trim() || 'WAYBILL',
        countryId: document.getElementById('countryIdInput').value.trim() || '1'
      };

      trackBtn.disabled = true;
      trackBtn.textContent = 'Mengambil Data Tracking...';
      trackingResultBox.className = 'result';

      try {
        const res = await fetch('https://jmsgw.jntexpress.id/operatingplatform/podTrackingNew/inner/query/keywordList', {
          method: 'POST',
          headers: {
            'accept': 'application/json, text/plain, */*',
            'content-type': 'application/json;charset=UTF-8',
            'authtoken': currentToken,
            'lang': 'ID',
            'langtype': 'ID',
            'routename': 'trackingExpress',
            'routernamelist': '%E6%93%8D%E4%BD%9C%E5%B9%B3%E5%8F%B0%3E%E5%BF%AB%E4%BB%B6%E6%9F%A5%E8%AF%A2%3E%E5%BF%AB%E4%BB%B6%E8%B7%9F%E8%B8%AA(New)',
            'timezone': 'GMT+0700'
          },
          body: JSON.stringify(payload)
        });

        const rawText = await res.text();
        let data = null;
        try {
          data = JSON.parse(rawText);
          lastTrackingRaw = JSON.stringify(data, null, 2);
        } catch (_) {
          lastTrackingRaw = rawText;
        }

        const isSuccess = data && (data.code === 1 || data.succ === true);
        trackingResultBox.className = 'result ' + (isSuccess ? 'valid' : 'invalid');
        trackingResultBox.innerHTML =
          '<div class="result-head">' +
            '<div><strong>' + (isSuccess ? 'BERHASIL' : 'GAGAL / PERINGATAN') + '</strong> — ' +
            escapeHtml((data && data.msg) ? data.msg : 'HTTP ' + res.status) +
            ' (' + keywords.length + ' resi)</div>' +
            '<div class="row">' +
              '<button class="btn-secondary btn-sm" onclick="copyTrackingJson()">Copy JSON</button>' +
              '<button class="btn-secondary btn-sm" onclick="downloadTrackingJson()">Download .json</button>' +
            '</div>' +
          '</div>' +
          '<pre>' + escapeHtml(lastTrackingRaw) + '</pre>';
      } catch (err) {
        trackingResultBox.className = 'result invalid';
        trackingResultBox.innerHTML = '<strong>Error Request:</strong> ' + escapeHtml(err.message);
      } finally {
        trackBtn.disabled = false;
        trackBtn.textContent = 'Kirim Request Tracking';
      }
    }

    function clearTracking() {
      waybillInput.value = '';
      waybillCount.textContent = '0 resi';
      trackingResultBox.className = 'result';
      lastTrackingRaw = '';
    }

    function copyTrackingJson() {
      if (!lastTrackingRaw) return;
      navigator.clipboard.writeText(lastTrackingRaw);
      alert('JSON berhasil disalin ke clipboard.');
    }

    function downloadTrackingJson() {
      if (!lastTrackingRaw) return;
      const blob = new Blob([lastTrackingRaw], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'tracking-' + new Date().toISOString().slice(0,19).replace(/[:T]/g,'-') + '.json';
      a.click();
      URL.revokeObjectURL(url);
    }

    function escapeHtml(str) {
      return String(str || '').replace(/[&<>"']/g, m => ({ '&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;' }[m]));
    }
  </script>
</body>
</html>`

func main() {
	renderedHTML := strings.ReplaceAll(htmlPage, "{{APP_VERSION}}", appVersion)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
		fmt.Fprint(w, renderedHTML)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server berjalan di port %s [%s]...\n", port, appVersion)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}