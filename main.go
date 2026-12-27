package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

// Ubah versi / timestamp di bawah ini setiap kali update kode
const appVersion = "v3.1.2 — 2026-12-27 13:10 WIB"

const htmlPage = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>J&T Gateway Portal</title>
  <style>
    :root {
      --bg-app: #f1f5f9;
      --bg-card: #ffffff;
      --bg-dark: #0f172a;
      --jnt-red: #dc2626;
      --jnt-red-dark: #b91c1c;
      --jnt-red-soft: #fef2f2;
      --text-main: #1e293b;
      --text-muted: #64748b;
      --border: #e2e8f0;
      --blue-link: #2563eb;
      --green-ok: #16a34a;
    }
    * { box-sizing: border-box; font-family: 'Segoe UI', system-ui, -apple-system, sans-serif; }
    body { background: var(--bg-app); color: var(--text-main); margin: 0; min-height: 100vh; display: flex; flex-direction: column; }

    /* Top Navbar */
    .navbar { background: var(--bg-dark); color: #f8fafc; padding: 10px 20px; display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 10px; border-bottom: 3px solid var(--jnt-red); position: sticky; top: 0; z-index: 40; }
    .nav-left { display: flex; align-items: center; gap: 14px; flex-wrap: wrap; }
    .brand { font-weight: 700; font-size: 1.05rem; display: flex; align-items: center; gap: 8px; cursor: pointer; }
    .brand-dot { width: 10px; height: 10px; border-radius: 50%; background: var(--jnt-red); display: inline-block; }
    .nav-menu { display: flex; gap: 6px; flex-wrap: wrap; }
    .nav-item { background: transparent; border: 1px solid transparent; color: #cbd5e1; padding: 6px 12px; border-radius: 6px; font-size: 0.82rem; font-weight: 600; cursor: pointer; transition: 0.15s; }
    .nav-item:hover { background: #1e293b; color: #fff; }
    .nav-item.active { background: var(--jnt-red); color: #fff; }
    .nav-right { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
    .pill { font-family: monospace; font-size: 0.74rem; padding: 4px 10px; border-radius: 999px; font-weight: 600; }
    .pill.ok { background: rgba(22, 163, 74, 0.2); color: #86efac; border: 1px solid #16a34a; }
    .pill.lock { background: rgba(220, 38, 38, 0.2); color: #fca5a5; border: 1px solid #dc2626; }
    .pill.wait { background: rgba(245, 158, 11, 0.2); color: #fcd34d; border: 1px solid #f59e0b; }
    .ver-tag { font-family: monospace; font-size: 0.7rem; color: #94a3b8; background: #1e293b; padding: 4px 8px; border-radius: 4px; }

    /* Buttons */
    button { cursor: pointer; border-radius: 6px; font-weight: 600; font-size: 0.82rem; transition: 0.15s; border: 1px solid transparent; }
    .btn-red { background: var(--jnt-red); color: #fff; padding: 8px 14px; }
    .btn-red:hover { background: var(--jnt-red-dark); }
    .btn-red:disabled { background: #94a3b8; cursor: not-allowed; }
    .btn-light { background: #fff; color: var(--text-main); border-color: #cbd5e1; padding: 7px 12px; }
    .btn-light:hover { background: #f8fafc; border-color: #94a3b8; }
    .btn-dark-sm { background: #1e293b; color: #e2e8f0; border-color: #334155; padding: 5px 10px; font-size: 0.75rem; }
    .btn-dark-sm:hover { background: #334155; }
    .btn-danger-sm { background: transparent; color: #fca5a5; border-color: #ef4444; padding: 5px 10px; font-size: 0.75rem; }
    .btn-danger-sm:hover { background: rgba(239, 68, 68, 0.2); }

    /* Main Container */
    .main-wrap { flex: 1; width: 100%; max-width: 1440px; margin: 0 auto; padding: 16px; }
    .hidden { display: none !important; }

    /* Auth Gate */
    .gate-box { max-width: 480px; margin: 40px auto; background: #fff; padding: 28px; border-radius: 12px; border: 1px solid var(--border); box-shadow: 0 10px 25px rgba(0,0,0,0.06); }
    .gate-box h2 { margin: 0 0 8px; font-size: 1.2rem; }
    .gate-box p { margin: 0 0 16px; font-size: 0.86rem; color: var(--text-muted); }
    .input-full { width: 100%; padding: 11px 12px; border: 1px solid #cbd5e1; border-radius: 8px; font-family: monospace; font-size: 0.92rem; }
    .input-full:focus { outline: none; border-color: var(--jnt-red); }
    .alert-err { margin-top: 14px; padding: 12px; border-radius: 8px; background: #fef2f2; border: 1px solid #fecaca; color: #991b1b; font-size: 0.82rem; }

    /* Portal Home Grid */
    .portal-header { margin-bottom: 18px; }
    .portal-header h2 { margin: 0 0 4px; font-size: 1.25rem; }
    .portal-header p { margin: 0; color: var(--text-muted); font-size: 0.88rem; }
    .portal-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(270px, 1fr)); gap: 16px; }
    .portal-card { background: #fff; border: 1px solid var(--border); border-radius: 10px; padding: 20px; display: flex; flex-direction: column; justify-content: space-between; gap: 14px; transition: 0.15s; box-shadow: 0 2px 6px rgba(0,0,0,0.03); }
    .portal-card:hover { border-color: var(--jnt-red); transform: translateY(-2px); box-shadow: 0 8px 18px rgba(0,0,0,0.06); }
    .portal-card.soon { opacity: 0.65; }
    .portal-card.soon:hover { border-color: var(--border); transform: none; box-shadow: none; }
    .card-tag { display: inline-block; font-size: 0.7rem; font-weight: 700; padding: 3px 8px; border-radius: 4px; background: var(--jnt-red-soft); color: var(--jnt-red); margin-bottom: 8px; }
    .card-tag.gray { background: #f1f5f9; color: #64748b; }
    .portal-card h3 { margin: 0 0 6px; font-size: 1.02rem; }
    .portal-card p { margin: 0; font-size: 0.82rem; color: var(--text-muted); line-height: 1.45; }

    /* JMS Tracking Split Layout */
    .jms-layout { display: grid; grid-template-columns: 270px 1fr; gap: 14px; align-items: start; }
    @media (max-width: 900px) { .jms-layout { grid-template-columns: 1fr; } }

    .jms-sidebar { background: #fff; border: 1px solid var(--border); border-radius: 8px; padding: 14px; display: flex; flex-direction: column; gap: 10px; }
    .side-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
    .awb-textarea { width: 100%; height: 92px; padding: 9px 10px; border: 1px solid #cbd5e1; border-radius: 6px; font-family: monospace; font-size: 0.84rem; resize: vertical; }
    .awb-textarea:focus { outline: none; border-color: var(--jnt-red); }
    .side-hint { font-size: 0.74rem; color: var(--text-muted); line-height: 1.35; }
    .awb-list { display: flex; flex-direction: column; gap: 6px; max-height: 440px; overflow-y: auto; margin-top: 4px; }
    .awb-chip { display: flex; justify-content: space-between; align-items: center; padding: 8px 10px; border-radius: 6px; border: 1px solid var(--border); background: #f8fafc; font-family: monospace; font-size: 0.84rem; font-weight: 600; cursor: pointer; transition: 0.12s; }
    .awb-chip:hover { border-color: var(--jnt-red); }
    .awb-chip.active { background: var(--jnt-red); color: #fff; border-color: var(--jnt-red); }
    .chip-icons { display: flex; gap: 6px; align-items: center; }
    .chip-icon-btn { background: transparent; border: none; color: inherit; padding: 2px 4px; font-size: 0.8rem; opacity: 0.85; }
    .chip-icon-btn:hover { opacity: 1; }

    /* JMS Main Panel */
    .jms-main { background: #fff; border: 1px solid var(--border); border-radius: 8px; overflow: hidden; }
    .jms-topbar { padding: 14px 18px; border-bottom: 1px solid var(--border); display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 10px; }
    .awb-title-group { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
    .awb-title { font-size: 1.05rem; font-weight: 700; color: #0f172a; }
    .status-tag { background: #fee2e2; color: #dc2626; font-size: 0.76rem; font-weight: 700; padding: 3px 10px; border-radius: 4px; }
    .status-tag.delivered { background: #dcfce7; color: #15803d; }

    .jms-tabs { display: flex; gap: 20px; padding: 0 18px; border-bottom: 1px solid var(--border); background: #fcfcfd; overflow-x: auto; }
    .jms-tab { padding: 11px 2px; font-size: 0.84rem; font-weight: 600; color: var(--jnt-red); border-bottom: 2px solid var(--jnt-red); white-space: nowrap; }

    /* Tracking Table & Timeline */
    .table-wrap { width: 100%; overflow-x: auto; max-height: 560px; }
    table.jms-table { width: 100%; border-collapse: collapse; font-size: 0.83rem; }
    table.jms-table th { background: #f8fafc; color: #475569; font-weight: 600; text-align: left; padding: 10px 12px; border-bottom: 1px solid var(--border); position: sticky; top: 0; z-index: 5; white-space: nowrap; }
    table.jms-table td { padding: 10px 12px; border-bottom: 1px solid #f1f5f9; vertical-align: middle; line-height: 1.5; }
    table.jms-table tr:nth-child(even) { background: #fafbfc; }
    table.jms-table tr:hover { background: #f1f5f9; }

    .col-no { width: 46px; color: var(--text-muted); text-align: center; }
    .col-time { width: 148px; font-family: monospace; font-size: 0.79rem; color: #334155; }
    .col-scan { width: 175px; position: relative; padding-left: 26px !important; font-weight: 600; }
    .col-act { width: 64px; text-align: right; white-space: nowrap; }

    .tl-line { position: absolute; left: 12px; top: 0; bottom: 0; width: 1.5px; background: #ef4444; }
    .tl-dot { position: absolute; left: 8.5px; top: 50%; transform: translateY(-50%); width: 8px; height: 8px; border-radius: 50%; background: #ef4444; border: 1.5px solid #fff; box-shadow: 0 0 0 1px #ef4444; }
    .tl-dot.ttd { background: #16a34a; box-shadow: 0 0 0 1px #16a34a; }
    .scan-ttd-text { color: #16a34a; }

    /* Highlighted & Clickable 【...】 Tokens */
    .tok-loc { color: #dc2626; font-weight: 600; }
    .tok-blue { color: #2563eb; font-weight: 600; }
    .tok-clickable {
      cursor: pointer;
      border-bottom: 1.5px dashed currentColor;
      padding: 1px 2px;
      border-radius: 3px;
      transition: background 0.12s;
    }
    .tok-clickable:hover { background: rgba(37, 99, 235, 0.1); }
    .tok-loc.tok-clickable:hover { background: rgba(220, 38, 38, 0.1); }

    .row-icon-btn {
      background: transparent;
      border: 1px solid #e2e8f0;
      color: #475569;
      padding: 3px 6px;
      border-radius: 4px;
      font-size: 0.76rem;
      margin-left: 3px;
    }
    .row-icon-btn:hover { border-color: var(--jnt-red); color: var(--jnt-red); background: #fff; }

    /* Bottom Sub-Tabs */
    .jms-subtabs { display: flex; gap: 18px; padding: 0 18px; border-top: 1px solid var(--border); background: #f8fafc; overflow-x: auto; }
    .jms-subtab { padding: 10px 2px; font-size: 0.8rem; font-weight: 600; color: var(--text-muted); border-top: 2px solid transparent; cursor: pointer; white-space: nowrap; }
    .jms-subtab.active { color: var(--jnt-red); border-top-color: var(--jnt-red); }
    .subtab-body { padding: 14px 18px; font-size: 0.82rem; color: var(--text-muted); background: #fff; border-top: 1px solid #f1f5f9; }

    pre.raw-box { background: #0f172a; color: #cbd5e1; padding: 14px; margin: 0; font-family: monospace; font-size: 0.78rem; overflow-x: auto; max-height: 480px; white-space: pre-wrap; word-break: break-all; }
    .empty-state { padding: 48px 20px; text-align: center; color: var(--text-muted); font-size: 0.88rem; }

    /* Floating Popup Modal */
    .popup-backdrop {
      position: fixed; inset: 0; background: rgba(15, 23, 42, 0.45);
      display: flex; justify-content: center; align-items: center; padding: 16px; z-index: 100;
    }
    .popup-card {
      background: #111827; color: #f8fafc; width: 100%; max-width: 420px;
      border-radius: 10px; border: 1px solid #334155; box-shadow: 0 20px 35px rgba(0,0,0,0.4);
      overflow: hidden; animation: popIn 0.12s ease-out;
    }
    @keyframes popIn { from { transform: scale(0.96); opacity: 0; } to { transform: scale(1); opacity: 1; } }
    .popup-head {
      padding: 12px 16px; background: #1e293b; border-bottom: 1px solid #334155;
      display: flex; justify-content: space-between; align-items: center; gap: 8px;
    }
    .popup-title { font-weight: 700; font-size: 0.9rem; color: #38bdf8; }
    .popup-close { background: transparent; border: none; color: #94a3b8; font-size: 1.1rem; padding: 2px 6px; }
    .popup-close:hover { color: #fff; }
    .popup-body { padding: 14px 16px; font-size: 0.83rem; display: flex; flex-direction: column; gap: 8px; }
    .kv-row { display: flex; justify-content: space-between; gap: 12px; border-bottom: 1px solid #1f2937; padding-bottom: 6px; }
    .kv-row:last-child { border-bottom: none; padding-bottom: 0; }
    .kv-key { color: #94a3b8; font-size: 0.78rem; }
    .kv-val { color: #f8fafc; font-family: monospace; font-weight: 600; text-align: right; word-break: break-all; }
    .popup-foot { padding: 10px 16px; background: #1e293b; display: flex; justify-content: flex-end; gap: 8px; }
  </style>
</head>
<body>
  <!-- TOP NAVBAR -->
  <header class="navbar">
    <div class="nav-left">
      <div class="brand" onclick="navigateTo('portal')">
        <span class="brand-dot"></span>
        <span>J&T Gateway Portal</span>
      </div>
      <nav id="mainNavMenu" class="nav-menu hidden">
        <button class="nav-item active" data-view="portal" onclick="navigateTo('portal')">Beranda Portal</button>
        <button class="nav-item" data-view="tracking" onclick="navigateTo('tracking')">Tracking Waybill</button>
      </nav>
    </div>
    <div class="nav-right">
      <span id="sessionBadge" class="pill wait">Memeriksa Sesi...</span>
      <span id="tokenShort" style="font-family:monospace;font-size:0.75rem;color:#94a3b8;"></span>
      <div id="sessionBtns" class="hidden" style="display:flex;gap:6px;">
        <button class="btn-dark-sm" onclick="verifyStoredToken()">Cek Token</button>
        <button class="btn-danger-sm" onclick="revokeToken()">Revoke</button>
      </div>
      <span class="ver-tag">{{APP_VERSION}}</span>
    </div>
  </header>

  <main class="main-wrap">
    <!-- VIEW 0: AUTH GATE -->
    <section id="view-gate" class="gate-box">
      <h2>Autentikasi Gateway Diperlukan</h2>
      <p>Masukkan 32 karakter <code>authtoken</code> aktif. Token tersimpan otomatis di browser Anda hingga invalid atau di-revoke.</p>
      <input type="text" id="tokenInput" class="input-full" maxlength="32" placeholder="Masukkan 32 karakter authtoken..." autocomplete="off" />
      <div style="display:flex;justify-content:space-between;font-size:0.75rem;color:#64748b;margin:6px 0 14px;">
        <span>Endpoint: /authn/checkToken</span>
        <span id="tokenCount">0 / 32</span>
      </div>
      <button id="saveTokenBtn" class="btn-red" style="width:100%;padding:11px;" onclick="submitNewToken()">Verifikasi & Masuk Portal</button>
      <div id="gateAlert" class="alert-err hidden"></div>
    </section>

    <!-- VIEW 1: PORTAL HOME -->
    <section id="view-portal" class="hidden">
      <div class="portal-header">
        <h2>Pilih Layanan Operasional</h2>
        <p>Sesi <code>authtoken</code> aktif. Pilih modul layanan yang ingin dijalankan:</p>
      </div>
      <div class="portal-grid">
        <div class="portal-card">
          <div>
            <span class="card-tag">AKTIF • POD TRACKING</span>
            <h3>Tracking Waybill (keywordList)</h3>
            <p>Lacak alur scan, waktu upload, dan detail droppoint/sprinter (klik teks bergaris bawah di dalam 【】) untuk satu atau banyak resi.</p>
          </div>
          <button class="btn-red" onclick="navigateTo('tracking')">Buka Tracking Waybill →</button>
        </div>

        <div class="portal-card soon">
          <div>
            <span class="card-tag gray">SLOT LAYANAN 2</span>
            <h3>Detail Order (statusQuery)</h3>
            <p>Siap ditambahkan untuk pengecekan detail order pelanggan dengan konfigurasi payload custom.</p>
          </div>
          <button class="btn-light" disabled>Belum Dikonfigurasi</button>
        </div>

        <div class="portal-card soon">
          <div>
            <span class="card-tag gray">SLOT LAYANAN 3</span>
            <h3>Layanan Custom Berikutnya</h3>
            <p>Tambahkan modul endpoint baru dengan parameter dan tampilan tabel/JSON sesuai kebutuhan.</p>
          </div>
          <button class="btn-light" disabled>Belum Dikonfigurasi</button>
        </div>
      </div>
    </section>

    <!-- VIEW 2: TRACKING WAYBILL (JMS STYLE) -->
    <section id="view-tracking" class="hidden">
      <div class="jms-layout">
        <!-- LEFT SIDEBAR -->
        <aside class="jms-sidebar">
          <div class="side-actions">
            <button class="btn-red" onclick="copyAllAwbs()">Copy Semua</button>
            <button class="btn-light" onclick="clearAllTracking()">Kosongkan</button>
          </div>

          <textarea id="awbInput" class="awb-textarea" placeholder="Masukkan nomor AWB...&#10;Contoh: JY2056098036"></textarea>
          <button id="btnCariTracking" class="btn-red" onclick="fetchTrackingFromInput()">Cari / Lacak Resi</button>
          <div class="side-hint">Maksimal 1000 data. Pisahkan dengan koma, spasi, atau enter. Klik teks bergaris bawah di dalam <strong>【】</strong> untuk popup info.</div>

          <div style="border-top:1px solid var(--border);padding-top:8px;display:flex;justify-content:space-between;font-size:0.76rem;font-weight:600;color:#475569;">
            <span>Daftar AWB (<span id="awbListCount">0</span>)</span>
            <span id="loadingIndicator" style="color:var(--jnt-red);" class="hidden">Memuat...</span>
          </div>

          <div id="awbChipList" class="awb-list"></div>
        </aside>

        <!-- RIGHT MAIN DETAIL -->
        <div class="jms-main">
          <div class="jms-topbar">
            <div class="awb-title-group">
              <span class="awb-title">No AWB: <span id="activeAwbTitle">-</span></span>
              <span id="activeAwbStatus" class="status-tag hidden">-</span>
            </div>
            <div style="display:flex;gap:8px;flex-wrap:wrap;">
              <button class="btn-light" onclick="toggleSortOrder()">Urutan: <span id="sortLabel">Terlama → Terbaru</span></button>
              <button class="btn-light" onclick="toggleRawView()"><span id="rawBtnLabel">Lihat Raw JSON</span></button>
              <button class="btn-light" onclick="downloadCurrentJson()">Download JSON</button>
            </div>
          </div>

          <!-- Top Scan Header -->
          <div class="jms-tabs">
            <div class="jms-tab">Alur Scan (<span id="cntScan">0</span>)</div>
          </div>

          <!-- Table / Raw Container -->
          <div id="trackingTableContainer" class="table-wrap">
            <div class="empty-state">Masukkan nomor AWB di panel kiri lalu klik <strong>Cari / Lacak Resi</strong> untuk menampilkan alur tracking.</div>
          </div>
          <pre id="trackingRawContainer" class="raw-box hidden"></pre>

          <!-- Bottom Information Tabs -->
          <div class="jms-subtabs">
            <div class="jms-subtab active" data-sub="retur" onclick="switchSubTab(this)">Informasi Retur (<span id="cntRetur">0</span>)</div>
            <div class="jms-subtab" data-sub="call" onclick="switchSubTab(this)">Informasi Panggilan / SMS (<span id="cntCall">0</span>)</div>
            <div class="jms-subtab" data-sub="problem" onclick="switchSubTab(this)">Informasi Paket Bermasalah (<span id="cntProblem">0</span>)</div>
            <div class="jms-subtab" data-sub="ticket" onclick="switchSubTab(this)">Informasi Ticketing (<span id="cntTicket">0</span>)</div>
            <div class="jms-subtab" data-sub="flight" onclick="switchSubTab(this)">Informasi Penerbangan (<span id="cntFlight">0</span>)</div>
          </div>
          <div id="subTabContent" class="subtab-body">Tidak ada data pada kategori ini.</div>
        </div>
      </div>
    </section>
  </main>

  <!-- POPUP MODAL -->
  <div id="infoPopup" class="popup-backdrop hidden" onclick="closePopupOnBackdrop(event)">
    <div class="popup-card">
      <div class="popup-head">
        <span id="popupTitle" class="popup-title">Detail Informasi</span>
        <button class="popup-close" onclick="closePopup()">✕</button>
      </div>
      <div id="popupBody" class="popup-body"></div>
      <div class="popup-foot">
        <button id="popupCopyBtn" class="btn-dark-sm" onclick="copyPopupMainValue()">Copy Nilai</button>
        <button class="btn-red" style="padding:5px 12px;font-size:0.75rem;" onclick="closePopup()">Tutup</button>
      </div>
    </div>
  </div>

  <script>
    const STORAGE_KEY = 'jnt_authtoken_v1';
    let currentToken = '';
    let currentView = 'portal';

    // State Tracking
    let trackingStore = {};
    let awbOrder = [];
    let selectedAwb = '';
    let sortAsc = true;
    let showRawJson = false;
    let activeSubTab = 'retur';
    let popupCopyValue = '';

    // DOM Refs
    const sessionBadge = document.getElementById('sessionBadge');
    const tokenShort = document.getElementById('tokenShort');
    const sessionBtns = document.getElementById('sessionBtns');
    const mainNavMenu = document.getElementById('mainNavMenu');
    const viewGate = document.getElementById('view-gate');
    const viewPortal = document.getElementById('view-portal');
    const viewTracking = document.getElementById('view-tracking');
    const tokenInput = document.getElementById('tokenInput');
    const tokenCount = document.getElementById('tokenCount');
    const saveTokenBtn = document.getElementById('saveTokenBtn');
    const gateAlert = document.getElementById('gateAlert');

    tokenInput.addEventListener('input', () => {
      tokenInput.value = tokenInput.value.trim();
      tokenCount.textContent = tokenInput.value.length + ' / 32';
    });
    tokenInput.addEventListener('keydown', (e) => { if (e.key === 'Enter') submitNewToken(); });
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape') closePopup(); });

    window.addEventListener('DOMContentLoaded', () => {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved && saved.length === 32) {
        tokenInput.value = saved;
        tokenCount.textContent = '32 / 32';
        verifyToken(saved, true);
      } else {
        lockPortal('Belum Ada Token', '');
      }
    });

    function navigateTo(view) {
      if (!currentToken) return;
      currentView = view;
      viewGate.classList.add('hidden');
      viewPortal.classList.toggle('hidden', view !== 'portal');
      viewTracking.classList.toggle('hidden', view !== 'tracking');
      document.querySelectorAll('.nav-item').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.view === view);
      });
    }

    function unlockPortal(token) {
      currentToken = token;
      localStorage.setItem(STORAGE_KEY, token);
      sessionBadge.className = 'pill ok';
      sessionBadge.textContent = 'TOKEN AKTIF';
      tokenShort.textContent = token.slice(0, 6) + '...' + token.slice(-4);
      sessionBtns.classList.remove('hidden');
      mainNavMenu.classList.remove('hidden');
      gateAlert.classList.add('hidden');
      navigateTo(currentView || 'portal');
    }

    function lockPortal(statusText, errorMsg) {
      currentToken = '';
      sessionBadge.className = 'pill lock';
      sessionBadge.textContent = statusText;
      tokenShort.textContent = '';
      sessionBtns.classList.add('hidden');
      mainNavMenu.classList.add('hidden');
      viewPortal.classList.add('hidden');
      viewTracking.classList.add('hidden');
      viewGate.classList.remove('hidden');
      if (errorMsg) {
        gateAlert.textContent = errorMsg;
        gateAlert.classList.remove('hidden');
      } else {
        gateAlert.classList.add('hidden');
      }
    }

    function revokeToken() {
      localStorage.removeItem(STORAGE_KEY);
      tokenInput.value = '';
      tokenCount.textContent = '0 / 32';
      lockPortal('Token Di-Revoke', 'Token dihapus dari browser. Masukkan authtoken baru.');
    }

    function verifyStoredToken() {
      const saved = localStorage.getItem(STORAGE_KEY);
      if (saved) verifyToken(saved, false);
    }

    function submitNewToken() {
      const t = tokenInput.value.trim();
      if (t.length !== 32) {
        gateAlert.textContent = 'Panjang token harus tepat 32 karakter (saat ini ' + t.length + ').';
        gateAlert.classList.remove('hidden');
        return;
      }
      verifyToken(t, false);
    }

    async function verifyToken(token, isAuto) {
      sessionBadge.className = 'pill wait';
      sessionBadge.textContent = 'Memvalidasi...';
      saveTokenBtn.disabled = true;
      saveTokenBtn.textContent = 'Memeriksa Token...';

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
        const raw = await res.text();
        let data = null;
        try { data = JSON.parse(raw); } catch (_) {}

        if (data && data.code === 1 && data.succ === true && data.data === true && !data.fail) {
          unlockPortal(token);
        } else {
          localStorage.removeItem(STORAGE_KEY);
          lockPortal('Token Invalid', (data && data.msg) ? data.msg : 'Token tidak valid / kadaluarsa (HTTP ' + res.status + ')');
        }
      } catch (err) {
        lockPortal('Error Koneksi', 'Gagal menghubungi gateway: ' + err.message);
      } finally {
        saveTokenBtn.disabled = false;
        saveTokenBtn.textContent = 'Verifikasi & Masuk Portal';
      }
    }

    // ================= TRACKING LOGIC =================
    function parseAwbs(raw) {
      return [...new Set(raw.split(/[\s,;]+/).map(s => s.trim().toUpperCase()).filter(Boolean))];
    }

    async function fetchTrackingFromInput() {
      const list = parseAwbs(document.getElementById('awbInput').value);
      if (list.length === 0) {
        alert('Masukkan minimal 1 nomor AWB.');
        return;
      }
      await queryWaybills(list);
    }

    async function queryWaybills(keywords) {
      if (!currentToken) return;
      const btn = document.getElementById('btnCariTracking');
      const loader = document.getElementById('loadingIndicator');
      btn.disabled = true;
      loader.classList.remove('hidden');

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
          body: JSON.stringify({
            keywordList: keywords,
            trackingTypeEnum: 'WAYBILL',
            countryId: '1',
            isAllPod: 1
          })
        });

        const rawText = await res.text();
        let json = null;
        try { json = JSON.parse(rawText); } catch (_) {}

        if (!json || (json.code !== 1 && json.succ !== true)) {
          alert('Respons Gateway: ' + ((json && json.msg) ? json.msg : 'HTTP ' + res.status));
          return;
        }

        const records = Array.isArray(json.data) ? json.data : (json.data ? [json.data] : []);
        const foundMap = {};
        records.forEach(item => {
          const awb = (item.waybillNo || item.billCode || item.awb || item.keyword || '').toUpperCase();
          if (awb) foundMap[awb] = item;
        });

        keywords.forEach((kw, idx) => {
          const item = foundMap[kw] || (records.length === keywords.length ? records[idx] : null);
          trackingStore[kw] = normalizeTrackingItem(kw, item, json);
          if (!awbOrder.includes(kw)) awbOrder.push(kw);
        });

        if (!selectedAwb || !awbOrder.includes(selectedAwb) || keywords.length === 1) {
          selectedAwb = keywords[0];
        }

        renderAwbSidebar();
        renderActiveAwbDetail();
      } catch (err) {
        alert('Error jaringan: ' + err.message);
      } finally {
        btn.disabled = false;
        loader.classList.add('hidden');
      }
    }

    function normalizeTrackingItem(awb, item, fullJson) {
      if (!item) {
        return { awb, status: 'Data Tidak Ditemukan', scans: [], retur: [], calls: [], problems: [], tickets: [], flights: [], raw: fullJson };
      }
      const rawScans = item.details || item.trackList || item.scanList || item.waybillTrackingDetail || item.list || [];
      let scans = Array.isArray(rawScans) ? [...rawScans] : [];

      if (scans.length > 1) {
        const firstT = new Date(scans[0].scanTime || 0).getTime();
        const lastT = new Date(scans[scans.length - 1].scanTime || 0).getTime();
        if (firstT > lastT) {
          scans.reverse();
        }
      }

      const latestScan = scans.length > 0 ? scans[scans.length - 1] : null;
      let statusText = item.statusName || item.waybillStatusName ||
        (latestScan ? (latestScan.scanTypeName || latestScan.status || 'Dalam Proses') : 'Tidak Ada Alur');
      if (/ttd|签收/i.test(statusText)) {
        statusText = 'Telah Diterima';
      }

      return {
        awb,
        status: statusText,
        scans,
        retur: Array.isArray(item.returnList) ? item.returnList : [],
        calls: Array.isArray(item.callList) ? item.callList : [],
        problems: Array.isArray(item.problemList) ? item.problemList : [],
        tickets: Array.isArray(item.ticketList) ? item.ticketList : [],
        flights: Array.isArray(item.flightList) ? item.flightList : [],
        raw: item
      };
    }

    function renderAwbSidebar() {
      const container = document.getElementById('awbChipList');
      document.getElementById('awbListCount').textContent = awbOrder.length;
      container.innerHTML = '';

      awbOrder.forEach(awb => {
        const div = document.createElement('div');
        div.className = 'awb-chip' + (awb === selectedAwb ? ' active' : '');
        div.onclick = () => { selectedAwb = awb; renderAwbSidebar(); renderActiveAwbDetail(); };

        div.innerHTML =
          '<span>' + escapeHtml(awb) + '</span>' +
          '<span class="chip-icons">' +
            '<button class="chip-icon-btn" title="Refresh AWB" onclick="event.stopPropagation();queryWaybills([\'' + awb + '\'])">↻</button>' +
            '<button class="chip-icon-btn" title="Copy AWB" onclick="event.stopPropagation();copyText(\'' + awb + '\')">❐</button>' +
            '<button class="chip-icon-btn" title="Hapus" onclick="event.stopPropagation();removeAwb(\'' + awb + '\')">⊗</button>' +
          '</span>';
        container.appendChild(div);
      });
    }

    function renderActiveAwbDetail() {
      const titleEl = document.getElementById('activeAwbTitle');
      const statusEl = document.getElementById('activeAwbStatus');
      const tableWrap = document.getElementById('trackingTableContainer');
      const rawBox = document.getElementById('trackingRawContainer');

      if (!selectedAwb || !trackingStore[selectedAwb]) {
        titleEl.textContent = '-';
        statusEl.classList.add('hidden');
        tableWrap.innerHTML = '<div class="empty-state">Belum ada AWB yang dipilih.</div>';
        rawBox.textContent = '';
        return;
      }

      const rec = trackingStore[selectedAwb];
      titleEl.textContent = rec.awb;
      statusEl.textContent = rec.status;
      statusEl.classList.remove('hidden');
      const isDelivered = /terima|ttd|delivered|sign/i.test(rec.status);
      statusEl.classList.toggle('delivered', isDelivered);

      document.getElementById('cntScan').textContent = rec.scans.length;
      document.getElementById('cntRetur').textContent = rec.retur.length;
      document.getElementById('cntCall').textContent = rec.calls.length;
      document.getElementById('cntProblem').textContent = rec.problems.length;
      document.getElementById('cntTicket').textContent = rec.tickets.length;
      document.getElementById('cntFlight').textContent = rec.flights.length;

      rawBox.textContent = JSON.stringify(rec.raw, null, 2);
      if (showRawJson) {
        tableWrap.classList.add('hidden');
        rawBox.classList.remove('hidden');
      } else {
        rawBox.classList.add('hidden');
        tableWrap.classList.remove('hidden');
      }

      const list = rec.scans;
      if (list.length === 0) {
        tableWrap.innerHTML = '<div class="empty-state">Tidak ada riwayat alur scan pada resi ini.</div>';
      } else {
        const indexed = list.map((item, idx) => ({ no: idx + 1, idx, item }));
        if (!sortAsc) indexed.reverse();

        const rowsHtml = indexed.map(({ no, idx, item }) => {
          const scanTime = item.scanTime || item.operateTime || '-';
          const uploadTime = item.uploadTime || item.createTime || scanTime;
          const scanType = item.scanTypeName || item.scanType || '-';
          const isTtd = /ttd|terima|sign/i.test(scanType);
          const cleanText = item.waybillTrackingContent || item.desc || item.trackingDesc || '-';
          const hasPhoto = item.existImageAndVideo === 1 || item.existImageAndVideo === '1';

          return '<tr>' +
            '<td class="col-no">' + no + '</td>' +
            '<td class="col-time">' + escapeHtml(scanTime) + '</td>' +
            '<td class="col-time">' + escapeHtml(uploadTime) + '</td>' +
            '<td class="col-scan"><span class="tl-line"></span><span class="tl-dot' + (isTtd ? ' ttd' : '') + '"></span>' +
              '<span class="' + (isTtd ? 'scan-ttd-text' : '') + '">' + escapeHtml(scanType) + '</span>' +
            '</td>' +
            '<td>' + renderHumanContent(cleanText, idx) + '</td>' +
            '<td class="col-act">' +
              (hasPhoto ? '<button class="row-icon-btn" title="Terdapat Bukti Foto/TTD" onclick="openScanRowPopup(' + idx + ')">🖼</button>' : '') +
              '<button class="row-icon-btn" title="Detail Lengkap Langkah Ini" onclick="openScanRowPopup(' + idx + ')">ⓘ</button>' +
            '</td>' +
          '</tr>';
        }).join('');

        tableWrap.innerHTML =
          '<table class="jms-table">' +
            '<thead><tr><th class="col-no">No.</th><th>Waktu Scan</th><th>Waktu Upload</th><th>Jenis Scan</th><th>Detail Tracking</th><th class="col-act">Info</th></tr></thead>' +
            '<tbody>' + rowsHtml + '</tbody>' +
          '</table>';
      }

      renderSubTabBody(rec);
    }

    function renderHumanContent(rawText, scanIdx) {
      const rec = trackingStore[selectedAwb];
      const item = rec ? rec.scans[scanIdx] : null;
      const parts = String(rawText).split(/(【[^】]+】)/g);

      return parts.map(part => {
        if (!part.startsWith('【') || !part.endsWith('】')) {
          return escapeHtml(part);
        }
        const inner = part.slice(1, -1).trim();
        const meta = detectBracketEntity(inner, item);

        if (meta) {
          const cls = meta.color === 'red' ? 'tok-loc tok-clickable' : 'tok-blue tok-clickable';
          return '<span class="' + cls + '" title="Klik untuk detail ' + escapeHtml(meta.type) + '" onclick="openBracketPopup(' + scanIdx + ', \'' + meta.kind + '\')">【' + escapeHtml(inner) + '】</span>';
        }

        const isCodeLike = /^[A-Z0-9_-]{5,}$/.test(inner);
        return '<span class="' + (isCodeLike ? 'tok-blue' : 'tok-loc') + '">【' + escapeHtml(inner) + '】</span>';
      }).join('');
    }

    function detectBracketEntity(inner, item) {
      if (!item || !inner) return null;
      const norm = inner.toLowerCase();

      if (item.scanNetworkName && norm === String(item.scanNetworkName).trim().toLowerCase()) {
        return { kind: 'network', type: 'Droppoint / Gateway', color: 'red' };
      }
      if (item.staffName && norm === String(item.staffName).trim().toLowerCase()) {
        return { kind: 'staff', type: 'Sprinter / Petugas', color: 'blue' };
      }
      if (item.scanByName && norm === String(item.scanByName).trim().toLowerCase()) {
        return { kind: 'scanner', type: 'Petugas Scan', color: 'blue' };
      }
      if (item.packageNumber && norm === String(item.packageNumber).trim().toLowerCase()) {
        return { kind: 'bagging', type: 'Nomor Bagging', color: 'blue' };
      }
      return null;
    }

    function openBracketPopup(scanIdx, kind) {
      const rec = trackingStore[selectedAwb];
      if (!rec || !rec.scans[scanIdx]) return;
      const s = rec.scans[scanIdx];

      if (kind === 'network') {
        showPopup('Informasi Droppoint / Gateway', [
          ['Nama Droppoint', s.scanNetworkName || '-'],
          ['Kode DP Scan', s.scanNetworkCode || '-'],
          ['Network ID', s.scanNetworkId || '-'],
          ['Waktu Scan', s.scanTime || '-'],
          ['Sumber Data', s.dataSource || '-']
        ], s.scanNetworkCode || s.scanNetworkName || '');
      } else if (kind === 'staff') {
        showPopup('Informasi Sprinter / Kurir', [
          ['Nama Petugas', s.staffName || '-'],
          ['Kode Petugas', s.staffCode || '-'],
          ['No. Telepon', s.staffContact || '-'],
          ['Droppoint Asal', s.scanNetworkName || '-']
        ], s.staffContact || s.staffCode || '');
      } else if (kind === 'scanner') {
        showPopup('Informasi Petugas Scan', [
          ['Nama Petugas Scan', s.scanByName || '-'],
          ['Kode Petugas Scan', s.scanByCode || '-'],
          ['Lokasi Scan', (s.scanNetworkName || '-') + (s.scanNetworkCode ? ' (' + s.scanNetworkCode + ')' : '')],
          ['Waktu Scan', s.scanTime || '-']
        ], s.scanByCode || s.scanByName || '');
      } else if (kind === 'bagging') {
        showPopup('Informasi Nomor Bagging', [
          ['Nomor Bagging', s.packageNumber || '-'],
          ['No. Waybill', s.waybillNo || s.billCode || '-'],
          ['Lokasi Scan', s.scanNetworkName || '-'],
          ['Waktu Scan', s.scanTime || '-']
        ], s.packageNumber || '');
      }
    }

    function openScanRowPopup(scanIdx) {
      const rec = trackingStore[selectedAwb];
      if (!rec || !rec.scans[scanIdx]) return;
      const s = rec.scans[scanIdx];

      const rows = [
        ['Jenis Scan', s.scanTypeName || '-'],
        ['Status', s.status || '-'],
        ['Waktu Scan', s.scanTime || '-'],
        ['Waktu Upload', s.uploadTime || '-'],
        ['Droppoint', (s.scanNetworkName || '-') + (s.scanNetworkCode ? ' [' + s.scanNetworkCode + ']' : '')],
        ['Petugas Scan', (s.scanByName || '-') + (s.scanByCode ? ' (' + s.scanByCode + ')' : '')],
        ['Sprinter / Kurir', (s.staffName || '-') + (s.staffCode ? ' (' + s.staffCode + ')' : '')],
        ['Kontak Sprinter', s.staffContact || '-'],
        ['No. Bagging', s.packageNumber || '-'],
        ['Penerima / Remark', s.remark1 || '-'],
        ['Bukti Foto/TTD', (s.existImageAndVideo === 1 || s.existImageAndVideo === '1') ? 'Tersedia (imgType: ' + (s.imgType || '-') + ')' : 'Tidak Ada'],
        ['Sumber Input', s.dataSource || '-']
      ];
      showPopup('Detail Langkah Scan #' + (scanIdx + 1), rows, s.waybillTrackingContent || '');
    }

    function showPopup(title, pairs, copyVal) {
      document.getElementById('popupTitle').textContent = title;
      popupCopyValue = copyVal || '';
      const copyBtn = document.getElementById('popupCopyBtn');
      copyBtn.classList.toggle('hidden', !popupCopyValue);

      document.getElementById('popupBody').innerHTML = pairs.map(([k, v]) =>
        '<div class="kv-row"><span class="kv-key">' + escapeHtml(k) + '</span><span class="kv-val">' + escapeHtml(String(v)) + '</span></div>'
      ).join('');
      document.getElementById('infoPopup').classList.remove('hidden');
    }

    function closePopup() {
      document.getElementById('infoPopup').classList.add('hidden');
    }

    function closePopupOnBackdrop(e) {
      if (e.target.id === 'infoPopup') closePopup();
    }

    function copyPopupMainValue() {
      if (popupCopyValue) copyText(popupCopyValue);
    }

    function switchSubTab(el) {
      document.querySelectorAll('.jms-subtab').forEach(t => t.classList.remove('active'));
      el.classList.add('active');
      activeSubTab = el.dataset.sub;
      if (selectedAwb && trackingStore[selectedAwb]) {
        renderSubTabBody(trackingStore[selectedAwb]);
      }
    }

    function renderSubTabBody(rec) {
      const box = document.getElementById('subTabContent');
      const map = {
        retur: rec.retur,
        call: rec.calls,
        problem: rec.problems,
        ticket: rec.tickets,
        flight: rec.flights
      };
      const arr = map[activeSubTab] || [];
      if (arr.length === 0) {
        box.textContent = 'Tidak ada data pada kategori ini.';
      } else {
        box.innerHTML = '<pre style="margin:0;font-family:monospace;font-size:0.78rem;color:#1e293b;">' + escapeHtml(JSON.stringify(arr, null, 2)) + '</pre>';
      }
    }

    function toggleSortOrder() {
      sortAsc = !sortAsc;
      document.getElementById('sortLabel').textContent = sortAsc ? 'Terlama → Terbaru' : 'Terbaru → Terlama';
      renderActiveAwbDetail();
    }

    function toggleRawView() {
      showRawJson = !showRawJson;
      document.getElementById('rawBtnLabel').textContent = showRawJson ? 'Lihat Tabel Tracking' : 'Lihat Raw JSON';
      renderActiveAwbDetail();
    }

    function removeAwb(awb) {
      delete trackingStore[awb];
      awbOrder = awbOrder.filter(x => x !== awb);
      if (selectedAwb === awb) selectedAwb = awbOrder[0] || '';
      renderAwbSidebar();
      renderActiveAwbDetail();
    }

    function clearAllTracking() {
      trackingStore = {};
      awbOrder = [];
      selectedAwb = '';
      document.getElementById('awbInput').value = '';
      renderAwbSidebar();
      renderActiveAwbDetail();
    }

    function copyAllAwbs() {
      if (awbOrder.length === 0) return;
      copyText(awbOrder.join('\n'));
    }

    function copyText(txt) {
      navigator.clipboard.writeText(txt);
    }

    function downloadCurrentJson() {
      if (!selectedAwb || !trackingStore[selectedAwb]) return;
      const content = JSON.stringify(trackingStore[selectedAwb].raw, null, 2);
      const blob = new Blob([content], { type: 'application/json' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'tracking-' + selectedAwb + '.json';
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