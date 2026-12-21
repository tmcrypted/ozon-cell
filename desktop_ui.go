package main

const desktopUIHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Ozon Cell</title>
  <style>
    :root {
      --bg: #0b1120;
      --sidebar: #0f172a;
      --surface: #131d33;
      --card: #162036;
      --card-hover: #1c2944;
      --border: #25334e;
      --border-strong: #334569;
      --text: #f8fafc;
      --muted: #94a3b8;
      --ozon: #005bff;
      --primary: #3b82f6;
      --primary-hover: #2563eb;
      --accent: #7c3aed;
      --green: #22c55e;
      --green-bg: rgba(34, 197, 94, 0.14);
      --green-border: rgba(34, 197, 94, 0.35);
      --red: #ef4444;
      --red-bg: rgba(239, 68, 68, 0.14);
      --red-border: rgba(239, 68, 68, 0.35);
      --amber: #f59e0b;
      --amber-bg: rgba(245, 158, 11, 0.14);
      --amber-border: rgba(245, 158, 11, 0.35);
      --radius: 12px;
      --sidebar-w: 224px;
    }

    * { box-sizing: border-box; margin: 0; padding: 0; }
    html, body {
      height: 100%;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Arial, sans-serif;
      background: var(--bg);
      color: var(--text);
      overflow: hidden;
      font-size: 14px;
      line-height: 1.45;
    }

    code {
      font-family: Consolas, "Cascadia Code", monospace;
      background: #0b1220;
      border: 1px solid var(--border);
      padding: 2px 6px;
      border-radius: 6px;
      color: #93c5fd;
      font-size: 12.5px;
    }

    /* App Shell */
    .app-shell {
      display: grid;
      grid-template-columns: var(--sidebar-w) 1fr;
      height: 100vh;
      width: 100vw;
    }

    /* Sidebar */
    .sidebar {
      background: var(--sidebar);
      border-right: 1px solid var(--border);
      display: flex;
      flex-direction: column;
      padding: 16px 12px;
      user-select: none;
    }
    .brand {
      display: flex;
      align-items: center;
      gap: 10px;
      padding: 4px 8px 18px;
      margin-bottom: 10px;
      border-bottom: 1px solid var(--border);
    }
    .brand-badge {
      width: 34px;
      height: 34px;
      border-radius: 10px;
      background: linear-gradient(135deg, var(--ozon), #2563eb);
      display: flex;
      align-items: center;
      justify-content: center;
      font-weight: 800;
      font-size: 13px;
      color: #fff;
      flex-shrink: 0;
      box-shadow: 0 6px 16px rgba(0, 91, 255, 0.35);
    }
    .brand-title {
      font-size: 16px;
      font-weight: 800;
      letter-spacing: -0.01em;
    }
    .brand-sub {
      font-size: 11px;
      color: var(--muted);
    }

    .nav-list {
      display: flex;
      flex-direction: column;
      gap: 4px;
      flex: 1;
    }
    .nav-item {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      width: 100%;
      padding: 10px 12px;
      border-radius: 10px;
      border: 1px solid transparent;
      background: transparent;
      color: #cbd5e1;
      font-size: 13.5px;
      font-weight: 600;
      cursor: pointer;
      text-align: left;
      transition: background 0.14s, color 0.14s, border-color 0.14s;
    }
    .nav-item:hover {
      background: rgba(59, 130, 246, 0.08);
      color: #fff;
    }
    .nav-item.active {
      background: rgba(0, 91, 255, 0.18);
      border-color: rgba(59, 130, 246, 0.4);
      color: #fff;
    }
    .nav-item-left {
      display: flex;
      align-items: center;
      gap: 9px;
      min-width: 0;
    }
    .nav-icon { font-size: 16px; width: 20px; text-align: center; }
    .nav-dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--amber);
      flex-shrink: 0;
      box-shadow: 0 0 8px var(--amber);
    }
    .nav-dot.ok {
      background: var(--green);
      box-shadow: 0 0 8px var(--green);
    }
    .nav-dot.err {
      background: var(--red);
      box-shadow: 0 0 8px var(--red);
    }

    .sidebar-footer {
      border-top: 1px solid var(--border);
      padding: 12px 8px 2px;
      font-size: 11.5px;
      color: var(--muted);
      display: flex;
      flex-direction: column;
      gap: 4px;
    }

    /* Main Column */
    .main-col {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      background: var(--bg);
    }

    .topbar {
      min-height: 54px;
      flex-shrink: 0;
      border-bottom: 1px solid var(--border);
      background: rgba(15, 23, 42, 0.9);
      padding: 8px 20px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
    }
    .topbar-left {
      display: flex;
      align-items: center;
      gap: 9px;
      min-width: 0;
    }
    .topbar-title {
      font-size: 16px;
      font-weight: 700;
      white-space: nowrap;
    }
    .version-badge {
      display: inline-flex;
      align-items: center;
      padding: 2px 8px;
      border-radius: 7px;
      font-family: Consolas, "Cascadia Code", monospace;
      font-size: 11.5px;
      font-weight: 700;
      background: #0b1220;
      border: 1px solid var(--border-strong);
      color: #93c5fd;
      cursor: pointer;
      white-space: nowrap;
      transition: border-color 0.14s, color 0.14s, background 0.14s;
    }
    .version-badge:hover {
      border-color: var(--primary);
      color: #dbeafe;
      background: #111c33;
    }
    .topbar-pills {
      display: flex;
      align-items: center;
      gap: 8px;
      flex-wrap: wrap;
      justify-content: flex-end;
    }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 5px 11px;
      border-radius: 999px;
      font-size: 12px;
      font-weight: 600;
      border: 1px solid var(--border);
      background: var(--card);
      color: #e2e8f0;
      white-space: nowrap;
    }
    .pill.idle { background: var(--green-bg); border-color: var(--green-border); color: #86efac; }
    .pill.waiting { background: var(--amber-bg); border-color: var(--amber-border); color: #fcd34d; }
    .pill.warn { background: var(--amber-bg); border-color: var(--amber-border); color: #fcd34d; cursor: pointer; }
    .pill.err { background: var(--red-bg); border-color: var(--red-border); color: #fca5a5; cursor: pointer; }
    .pill.ok { background: var(--green-bg); border-color: var(--green-border); color: #86efac; cursor: pointer; }
    .pill.muted { background: var(--card); border-color: var(--border-strong); color: #cbd5e1; cursor: pointer; }
    .pill.muted:hover { background: var(--card-hover); color: #f8fafc; }
    .pill.checking {
      background: rgba(59, 130, 246, 0.14);
      border-color: rgba(96, 165, 250, 0.45);
      color: #93c5fd;
      cursor: pointer;
    }
    @keyframes updatePulse {
      0%, 100% { box-shadow: 0 0 10px rgba(16, 185, 129, 0.25); border-color: rgba(52, 211, 153, 0.55); }
      50% { box-shadow: 0 0 18px rgba(16, 185, 129, 0.6); border-color: rgba(110, 231, 183, 0.95); }
    }
    .pill.update {
      background: linear-gradient(135deg, rgba(16, 185, 129, 0.22), rgba(59, 130, 246, 0.28));
      border-color: rgba(52, 211, 153, 0.55);
      color: #a7f3d0;
      cursor: pointer;
      animation: updatePulse 2.2s ease-in-out infinite;
    }
    .pill.update:hover {
      background: linear-gradient(135deg, rgba(16, 185, 129, 0.34), rgba(59, 130, 246, 0.4));
      color: #ecfdf5;
    }

    /* Update Banner & Modal */
    .update-banner {
      max-width: 1240px;
      margin: 0 auto 16px;
      background: linear-gradient(135deg, rgba(16, 185, 129, 0.14), rgba(0, 91, 255, 0.18));
      border: 1px solid rgba(52, 211, 153, 0.48);
      border-radius: var(--radius);
      padding: 13px 18px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 14px;
      flex-wrap: wrap;
    }
    .update-banner strong { display: block; font-size: 14px; color: #ecfdf5; margin-bottom: 2px; }
    .update-banner span { font-size: 12.5px; color: #cbd5e1; }
    .update-modal-box {
      width: 100%;
      max-width: 560px;
      background: var(--card);
      border: 1px solid var(--border-strong);
      border-radius: 14px;
      padding: 20px;
      box-shadow: 0 24px 60px rgba(0, 0, 0, 0.6);
      max-height: 90vh;
      display: flex;
      flex-direction: column;
      gap: 14px;
    }
    .update-meta-grid {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 8px;
    }
    @media (max-width: 640px) { .update-meta-grid { grid-template-columns: repeat(2, 1fr); } }
    .update-meta-item {
      background: #0b1220;
      border: 1px solid var(--border);
      border-radius: 9px;
      padding: 8px 10px;
    }
    .update-meta-label { font-size: 11px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.04em; }
    .update-meta-val { font-size: 13px; font-weight: 700; color: #f8fafc; margin-top: 2px; }
    .update-meta-val.green { color: #86efac; }
    .release-notes-box {
      background: #09101f;
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 12px 14px;
      max-height: 220px;
      overflow-y: auto;
      font-size: 13px;
      line-height: 1.55;
      color: #dbeafe;
    }
    .release-notes-box h4 {
      font-size: 13px;
      color: #93c5fd;
      margin: 8px 0 4px;
    }
    .release-notes-box h4:first-child { margin-top: 0; }
    .release-notes-box ul { padding-left: 18px; margin: 4px 0; }
    .release-notes-box li { margin-bottom: 3px; color: #e2e8f0; }
    .release-notes-box p { margin: 4px 0; color: #cbd5e1; }
    .progress-wrap {
      background: #0b1220;
      border: 1px solid var(--border-strong);
      border-radius: 10px;
      padding: 11px 13px;
    }
    .progress-head {
      display: flex;
      justify-content: space-between;
      align-items: center;
      gap: 8px;
      font-size: 12.5px;
      font-weight: 600;
      margin-bottom: 8px;
      color: #e2e8f0;
    }
    .progress-track {
      width: 100%;
      height: 10px;
      border-radius: 999px;
      background: #1e293b;
      overflow: hidden;
    }
    .progress-bar {
      height: 100%;
      width: 0%;
      border-radius: 999px;
      background: linear-gradient(90deg, #10b981, #3b82f6);
      transition: width 0.18s ease;
    }
    .update-error-box {
      background: var(--red-bg);
      border: 1px solid var(--red-border);
      border-radius: 10px;
      padding: 10px 12px;
      color: #fecaca;
      font-size: 12.5px;
      line-height: 1.45;
    }
    .update-note {
      font-size: 12px;
      color: var(--muted);
      line-height: 1.45;
    }
    .btn-success {
      background: #059669;
      border-color: #10b981;
      color: #fff;
    }
    .btn-success:hover { background: #047857; }

    .workspace {
      flex: 1;
      overflow-y: auto;
      padding: 20px;
      min-height: 0;
    }

    .tab-pane { display: none; max-width: 1240px; margin: 0 auto; }
    .tab-pane.active { display: block; }

    /* Buttons */
    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      padding: 8px 13px;
      border-radius: 9px;
      border: 1px solid var(--border-strong);
      background: var(--card);
      color: var(--text);
      font-size: 13px;
      font-weight: 600;
      cursor: pointer;
      transition: background 0.14s, border-color 0.14s, opacity 0.14s;
      white-space: nowrap;
      font-family: inherit;
    }
    .btn:hover { background: var(--card-hover); border-color: #475d85; }
    .btn:disabled { opacity: 0.55; cursor: not-allowed; }
    .btn-primary { background: var(--ozon); border-color: #2563eb; color: #fff; }
    .btn-primary:hover { background: #1d4ed8; }
    .btn-accent { background: var(--accent); border-color: #6d28d9; color: #fff; }
    .btn-accent:hover { background: #6d28d9; }
    .btn-teal { background: #0f766e; border-color: #115e59; color: #fff; }
    .btn-teal:hover { background: #0d9488; }
    .btn-danger { background: #991b1b; border-color: #b91c1c; color: #fff; }
    .btn-danger:hover { background: #b91c1c; }
    .btn-sm { padding: 6px 10px; font-size: 12px; border-radius: 8px; }
    .btn-active { background: var(--primary); border-color: #60a5fa; color: #fff; }

    /* Inputs */
    .input, .select, .textarea {
      background: #0b1220;
      color: var(--text);
      border: 1px solid var(--border-strong);
      border-radius: 8px;
      padding: 7px 10px;
      font-size: 13px;
      font-family: inherit;
      width: 100%;
    }
    .input:focus, .select:focus, .textarea:focus {
      outline: none;
      border-color: var(--primary);
    }
    .input-num { width: 72px; text-align: center; }

    /* Cards & Layout */
    .card {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 16px;
      margin-bottom: 16px;
    }
    .card-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
      margin-bottom: 14px;
    }
    .card-title {
      font-size: 14.5px;
      font-weight: 700;
      color: #f1f5f9;
    }
    .card-subtitle {
      font-size: 12.5px;
      color: var(--muted);
      margin-top: 2px;
    }

    /* Onboarding Banner */
    .onboard-banner {
      background: linear-gradient(135deg, rgba(0, 91, 255, 0.16), rgba(124, 58, 237, 0.16));
      border: 1px solid rgba(96, 165, 250, 0.45);
      border-radius: var(--radius);
      padding: 14px 18px;
      margin-bottom: 16px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 14px;
      flex-wrap: wrap;
    }
    .onboard-banner strong { display: block; font-size: 14px; margin-bottom: 2px; }
    .onboard-banner span { font-size: 12.5px; color: #cbd5e1; }

    /* KPI Grid */
    .stats-grid {
      display: grid;
      grid-template-columns: repeat(4, minmax(0, 1fr));
      gap: 12px;
      margin-bottom: 16px;
    }
    @media (max-width: 980px) { .stats-grid { grid-template-columns: repeat(2, 1fr); } }
    .stat-card {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      padding: 14px 16px;
    }
    .stat-label { font-size: 11.5px; color: var(--muted); text-transform: uppercase; letter-spacing: 0.04em; font-weight: 600; }
    .stat-value { font-size: 26px; font-weight: 800; margin-top: 4px; line-height: 1.15; }
    .stat-value.green { color: var(--green); }
    .stat-value.red { color: var(--red); }
    .stat-value.blue { color: #60a5fa; font-size: 18px; padding-top: 6px; }
    .stat-value.sm { font-size: 14px; font-weight: 600; color: #e2e8f0; padding-top: 6px; }

    /* Quick Actions */
    .toolbar-row {
      display: flex;
      align-items: center;
      gap: 8px;
      flex-wrap: wrap;
    }
    .format-chip {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      background: #0b1220;
      border: 1px solid var(--border-strong);
      border-radius: 9px;
      padding: 3px 10px;
      font-size: 12.5px;
      color: var(--muted);
    }
    .format-chip select {
      border: none;
      background: transparent;
      color: var(--text);
      font-weight: 700;
      font-size: 13px;
      padding: 4px 2px;
      width: auto;
      cursor: pointer;
    }
    .format-chip select option { background: #0f172a; color: #fff; }

    /* Cell Groups */
    .cell-group {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: var(--radius);
      margin-bottom: 12px;
      overflow: hidden;
    }
    .cell-group.floor-group { border-color: rgba(59, 130, 246, 0.45); }
    .cell-group-header {
      padding: 11px 14px;
      background: rgba(15, 23, 42, 0.55);
      border-bottom: 1px solid var(--border);
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      cursor: pointer;
      user-select: none;
    }
    .cell-group-header.collapsed { border-bottom: none; }
    .cell-group-header:hover { background: rgba(30, 41, 59, 0.8); }
    .cell-group-title { display: flex; align-items: center; gap: 8px; font-weight: 700; font-size: 13.5px; }
    .cell-group-range-tag {
      font-size: 11.5px;
      color: #93c5fd;
      background: rgba(59, 130, 246, 0.14);
      border: 1px solid rgba(59, 130, 246, 0.3);
      border-radius: 6px;
      padding: 1px 7px;
      font-weight: 600;
    }
    .cell-group-right { display: flex; align-items: center; gap: 10px; font-size: 12.5px; color: var(--muted); }
    .cell-group-right b { color: var(--green); }
    .cell-group-content { padding: 12px; }
    .cells-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
      gap: 8px;
    }
    .cell-card {
      border-radius: 10px;
      padding: 9px 10px;
      border: 1px solid var(--border);
      cursor: pointer;
      transition: transform 0.12s, border-color 0.12s;
      text-align: center;
    }
    .cell-card:hover { transform: translateY(-1px); border-color: #60a5fa; }
    .cell-card.free { background: rgba(34, 197, 94, 0.1); border-color: rgba(34, 197, 94, 0.32); }
    .cell-card.occupied { background: rgba(239, 68, 68, 0.12); border-color: rgba(239, 68, 68, 0.38); }
    .cell-name { font-weight: 800; font-size: 14px; color: #f8fafc; }
    .cell-tag { font-size: 11px; font-weight: 600; margin-top: 2px; display: block; }
    .cell-card.free .cell-tag { color: #86efac; }
    .cell-card.occupied .cell-tag { color: #fca5a5; }
    .cell-barcode {
      margin-top: 4px;
      font-size: 10.5px;
      font-family: Consolas, monospace;
      color: #cbd5e1;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    /* Sticker Editor */
    .editor-layout {
      display: grid;
      grid-template-columns: 1fr 320px;
      gap: 16px;
      align-items: start;
    }
    @media (max-width: 1040px) { .editor-layout { grid-template-columns: 1fr; } }
    .editor-stage {
      background: radial-gradient(circle at 1px 1px, #2b3b5c 1px, transparent 0);
      background-size: 18px 18px;
      background-color: #09101f;
      border: 1px solid var(--border);
      border-radius: 10px;
      min-height: 410px;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 24px;
      overflow: auto;
    }
    .canvas-shell {
      background: #fff;
      border-radius: 8px;
      box-shadow: 0 18px 40px rgba(0, 0, 0, 0.55);
      line-height: 0;
    }
    #stickerCanvas { display: block; border-radius: 8px; touch-action: none; user-select: none; }
    .stage-meta { margin-top: 12px; display: flex; gap: 14px; flex-wrap: wrap; font-size: 12px; color: var(--muted); }
    .blocks-list { display: flex; flex-direction: column; gap: 6px; max-height: 150px; overflow-y: auto; margin-bottom: 10px; }
    .block-item {
      display: flex; align-items: center; justify-content: space-between; gap: 8px;
      padding: 7px 10px; border-radius: 8px; background: #0b1220; border: 1px solid var(--border);
      cursor: pointer; font-size: 12.5px;
    }
    .block-item.active { border-color: var(--primary); background: rgba(59, 130, 246, 0.14); }
    .block-item-text { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; flex: 1; }
    .field { margin-bottom: 12px; }
    .field-label {
      display: flex; justify-content: space-between; align-items: center;
      font-size: 11.5px; font-weight: 700; color: var(--muted);
      margin-bottom: 5px; text-transform: uppercase; letter-spacing: 0.04em;
    }
    .divider { height: 1px; background: var(--border); margin: 12px 0; }
    input[type="range"] { flex: 1; accent-color: var(--primary); }
    .checkbox-row { display: inline-flex; align-items: center; gap: 8px; font-size: 13px; cursor: pointer; user-select: none; }

    /* QR & Range Labels */
    .qr-grid, .large-ranges-grid {
      display: grid;
      grid-template-columns: repeat(auto-fill, minmax(210px, 1fr));
      gap: 12px;
    }
    .qr-card, .large-range-card {
      background: #0f172a;
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 12px;
      position: relative;
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 8px;
      text-align: center;
    }
    .qr-card.selected, .large-range-card.selected { border-color: var(--primary); }
    .qr-checkbox, .large-range-checkbox {
      position: absolute; top: 10px; right: 10px; width: 17px; height: 17px; cursor: pointer; accent-color: var(--primary);
    }
    .qr-title { font-weight: 700; font-size: 13.5px; padding-right: 18px; }
    .qr-desc { font-size: 11.5px; color: var(--muted); }
    .qr-img { width: 140px; height: 140px; background: #fff; border-radius: 8px; padding: 6px; object-fit: contain; }
    .range-label-img { width: 100%; max-width: 210px; background: #fff; border-radius: 8px; border: 1px solid var(--border); }
    .qr-code-text { font-family: Consolas, monospace; font-size: 11.5px; background: #162036; border: 1px solid var(--border); padding: 2px 8px; border-radius: 6px; color: #93c5fd; }

    /* Extension Wizard */
    .ext-hero {
      border-radius: 14px;
      padding: 18px 20px;
      margin-bottom: 16px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 16px;
      flex-wrap: wrap;
      border: 1px solid var(--amber-border);
      background: var(--amber-bg);
    }
    .ext-hero.connected {
      border-color: var(--green-border);
      background: var(--green-bg);
    }
    .ext-hero.error {
      border-color: var(--red-border);
      background: var(--red-bg);
    }
    .ext-hero h2 { font-size: 18px; font-weight: 800; margin-bottom: 3px; }
    .ext-hero p { font-size: 13px; color: #e2e8f0; }

    .path-box {
      display: flex;
      align-items: center;
      gap: 8px;
      background: #0b1220;
      border: 1px solid var(--border-strong);
      border-radius: 10px;
      padding: 8px 10px;
      flex-wrap: wrap;
    }
    .path-text {
      flex: 1;
      min-width: 220px;
      font-family: Consolas, monospace;
      font-size: 13px;
      color: #93c5fd;
      word-break: break-all;
      padding: 2px 4px;
    }
    .wizard-steps {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 12px;
      margin-top: 12px;
    }
    @media (max-width: 960px) { .wizard-steps { grid-template-columns: 1fr; } }
    .wizard-step {
      background: #0f172a;
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
    }
    .wizard-num {
      width: 28px; height: 28px; border-radius: 8px;
      background: linear-gradient(135deg, var(--ozon), var(--accent));
      color: #fff; font-weight: 800; font-size: 14px;
      display: flex; align-items: center; justify-content: center;
      margin-bottom: 10px;
    }
    .wizard-step h4 { font-size: 14px; margin-bottom: 6px; }
    .wizard-step p { font-size: 12.5px; color: var(--muted); line-height: 1.5; }

    /* Settings */
    .settings-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 16px;
    }
    @media (max-width: 1020px) { .settings-grid { grid-template-columns: 1fr; } }
    .form-grid-2 { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px; }
    .form-grid-3 { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px; }
    .form-field { display: flex; flex-direction: column; gap: 5px; }
    .form-field label { font-size: 12px; color: var(--muted); font-weight: 600; }
    .range-row {
      display: grid;
      grid-template-columns: 2fr 0.9fr 0.7fr 0.7fr auto;
      gap: 10px;
      align-items: end;
      background: #0f172a;
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 10px 12px;
      margin-bottom: 8px;
    }
    @media (max-width: 960px) { .range-row { grid-template-columns: 1fr 1fr; } }
    .settings-sticky {
      position: sticky;
      bottom: 0;
      background: rgba(15, 23, 42, 0.96);
      border: 1px solid var(--border-strong);
      border-radius: 12px;
      padding: 12px 16px;
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
      backdrop-filter: blur(8px);
      margin-top: 8px;
    }
    .settings-msg { font-size: 13px; font-weight: 600; }
    .settings-msg.ok { color: var(--green); }
    .settings-msg.err { color: var(--red); }

    /* History & Logs */
    .segmented {
      display: inline-flex;
      background: #0b1220;
      border: 1px solid var(--border);
      border-radius: 9px;
      padding: 3px;
      gap: 2px;
    }
    .seg-btn {
      padding: 6px 12px;
      border-radius: 7px;
      border: none;
      background: transparent;
      color: var(--muted);
      font-size: 12.5px;
      font-weight: 600;
      cursor: pointer;
      font-family: inherit;
    }
    .seg-btn.active { background: var(--primary); color: #fff; }
    .log-table { width: 100%; border-collapse: collapse; font-size: 12.5px; }
    .log-table th, .log-table td {
      padding: 9px 10px;
      border-bottom: 1px solid var(--border);
      text-align: left;
      vertical-align: top;
    }
    .log-table th { color: var(--muted); font-size: 11.5px; text-transform: uppercase; letter-spacing: 0.04em; }
    .console-box {
      background: #070c17;
      border: 1px solid var(--border);
      border-radius: 10px;
      padding: 12px;
      font-family: Consolas, "Cascadia Code", monospace;
      font-size: 12px;
      color: #cbd5e1;
      height: 520px;
      overflow-y: auto;
      white-space: pre-wrap;
      word-break: break-word;
      line-height: 1.5;
    }

    /* Cell Action Modal */
    .modal-backdrop {
      display: none;
      position: fixed;
      inset: 0;
      background: rgba(2, 6, 23, 0.72);
      z-index: 50;
      align-items: center;
      justify-content: center;
      padding: 16px;
    }
    .modal-backdrop.open { display: flex; }
    .modal-box {
      width: 100%;
      max-width: 400px;
      background: var(--card);
      border: 1px solid var(--border-strong);
      border-radius: 14px;
      padding: 18px;
      box-shadow: 0 24px 60px rgba(0, 0, 0, 0.55);
    }

    /* Toast */
    .toast-wrap {
      position: fixed;
      right: 18px;
      bottom: 18px;
      z-index: 60;
      display: flex;
      flex-direction: column;
      gap: 8px;
      pointer-events: none;
    }
    .toast {
      background: #1e293b;
      border: 1px solid var(--border-strong);
      color: #f8fafc;
      padding: 10px 14px;
      border-radius: 10px;
      font-size: 13px;
      font-weight: 600;
      box-shadow: 0 12px 28px rgba(0, 0, 0, 0.45);
      max-width: 360px;
      pointer-events: auto;
    }
    .toast.ok { border-color: var(--green-border); background: #0f2920; color: #bbf7d0; }
    .toast.err { border-color: var(--red-border); background: #2f1419; color: #fecaca; }

    /* Print */
    @media print {
      body, html { overflow: visible !important; height: auto !important; background: #fff !important; color: #000 !important; }
      .sidebar, .topbar, .toast-wrap, .modal-backdrop, .update-banner, .no-print { display: none !important; }
      .app-shell { display: block !important; width: 100% !important; height: auto !important; }
      .workspace { overflow: visible !important; padding: 0 !important; }
      .tab-pane { display: none !important; }
      .tab-pane.active { display: block !important; }
      body.print-qr-only #largeRangesCard { display: none !important; }
      body.print-large-ranges-only #qrCardSection { display: none !important; }
      .card { background: #fff !important; border: none !important; padding: 0 !important; }
      .qr-card, .large-range-card { background: #fff !important; border: 1px dashed #666 !important; color: #000 !important; break-inside: avoid; }
      .qr-card.unselected-for-print, .large-range-card.unselected-for-print { display: none !important; }
      .qr-checkbox, .large-range-checkbox, .btn-qr-single, .card-header { display: none !important; }
      .qr-code-text { color: #000 !important; background: #f1f5f9 !important; border-color: #999 !important; }
      .qr-desc { color: #333 !important; }
    }
  </style>
</head>
<body>
  <div class="app-shell">
    <!-- Боковая навигация -->
    <aside class="sidebar">
      <div class="brand">
        <div class="brand-badge">OZ</div>
        <div>
          <div class="brand-title">Ozon Cell</div>
          <div class="brand-sub">Desktop • Win 10/11</div>
        </div>
      </div>

      <nav class="nav-list">
        <button class="nav-item active" data-tab="overview" onclick="switchTab('overview')">
          <span class="nav-item-left"><span class="nav-icon">📊</span><span>Обзор и КГТ</span></span>
        </button>
        <button class="nav-item" data-tab="editor" onclick="switchTab('editor')">
          <span class="nav-item-left"><span class="nav-icon">✏️</span><span>Стикеры</span></span>
        </button>
        <button class="nav-item" data-tab="labels" onclick="switchTab('labels')">
          <span class="nav-item-left"><span class="nav-icon">🏷️</span><span>QR и зоны</span></span>
        </button>
        <button class="nav-item" data-tab="extension" onclick="switchTab('extension')">
          <span class="nav-item-left"><span class="nav-icon">🧩</span><span>Расширение</span></span>
          <span id="navExtDot" class="nav-dot" title="Статус подключения к Ozon Turbo-PVZ"></span>
        </button>
        <button class="nav-item" data-tab="settings" onclick="switchTab('settings')">
          <span class="nav-item-left"><span class="nav-icon">⚙️</span><span>Настройки</span></span>
        </button>
        <button class="nav-item" data-tab="logs" onclick="switchTab('logs')">
          <span class="nav-item-left"><span class="nav-icon">📜</span><span>Журнал и логи</span></span>
        </button>
      </nav>

      <div class="sidebar-footer">
        <span id="sidebarPrinter">Принтер: —</span>
        <span id="sidebarFormat">Этикетка: —</span>
        <span id="sidebarVersion">Версия: —</span>
        <span style="font-size:10.5px; color:#64748b; margin-top:2px;">Крестик ✕ сворачивает в трей</span>
        <button class="btn btn-danger btn-sm" style="width:100%; margin-top:6px;" onclick="quitApp()">⛔ Закрыть программу</button>
      </div>
    </aside>

    <!-- Правая рабочая область -->
    <div class="main-col">
      <header class="topbar">
        <div class="topbar-left">
          <div id="topbarTitle" class="topbar-title">Обзор и ячейки КГТ</div>
          <span id="topbarVersionPill" class="version-badge" title="Текущая версия Ozon Cell — нажмите для окна обновлений" onclick="openUpdateModal()">—</span>
        </div>
        <div class="topbar-pills">
          <span id="topUpdatePill" class="pill muted" title="Нажмите, чтобы проверить обновления" onclick="openUpdateModal()">🔄 Обновления</span>
          <span id="topStatePill" class="pill idle">● IDLE</span>
          <span id="topOzonPill" class="pill warn" onclick="switchTab('extension')">⏳ Ozon: ожидание</span>
          <span id="topPrinterPill" class="pill">🖨️ —</span>
          <button class="btn btn-danger btn-sm" title="Полностью завершить программу (крестик ✕ сворачивает в трей)" onclick="quitApp()">⛔ Закрыть</button>
        </div>
      </header>

      <main class="workspace">
        <!-- Баннер доступного обновления (отображается поверх любой вкладки) -->
        <div id="updateBanner" class="update-banner no-print" style="display:none;">
          <div>
            <strong id="updateBannerTitle">✨ Доступна новая версия Ozon Cell</strong>
            <span id="updateBannerDesc">Нажмите «Обновить сейчас», чтобы автоматически скачать и установить обновление. Настройки и база сохранятся.</span>
          </div>
          <div class="toolbar-row">
            <button id="btnBannerInstall" class="btn btn-success btn-sm" onclick="startUpdateFromBanner()">⬇️ Обновить сейчас</button>
            <button class="btn btn-sm" onclick="openUpdateModal()">Что нового</button>
            <button class="btn btn-sm" onclick="dismissUpdateBanner()">Позже</button>
          </div>
        </div>

        <!-- ВКЛАДКА 1: ОБЗОР И КГТ -->
        <section id="tab-overview" class="tab-pane active">
          <div id="onboardBanner" class="onboard-banner" style="display:none;">
            <div>
              <strong>🧩 Остался один шаг — подключите расширение Ozon Turbo-PVZ</strong>
              <span>Программа уже распаковала его в постоянную папку. Подключение занимает 30 секунд один раз.</span>
            </div>
            <button class="btn btn-primary" onclick="switchTab('extension')">Открыть мастер →</button>
          </div>

          <div class="stats-grid">
            <div class="stat-card">
              <div class="stat-label">Свободно ячеек</div>
              <div id="freeCount" class="stat-value green">0</div>
            </div>
            <div class="stat-card">
              <div class="stat-label">Занято ячеек</div>
              <div id="occupiedCount" class="stat-value red">0</div>
            </div>
            <div class="stat-card">
              <div class="stat-label">Синхронизация Ozon</div>
              <div id="authStatus" class="stat-value blue">Проверка...</div>
              <div id="authMeta" style="font-size:11.5px; color:var(--muted); margin-top:4px;"></div>
            </div>
            <div class="stat-card">
              <div class="stat-label">Принтер (TSPL)</div>
              <div id="printerStatus" class="stat-value sm">—</div>
            </div>
          </div>

          <div class="card">
            <div class="card-header" style="margin-bottom: 10px;">
              <div class="card-title">⚡ Быстрые действия</div>
              <div style="display:flex; gap:6px; align-items:center;">
                <input id="simBarcodeInput" class="input" style="width: 190px; padding: 6px 10px; font-size: 12.5px;" placeholder="Симуляция ШК / триггера">
                <button class="btn btn-sm" onclick="simulateScan()">Тест скана</button>
              </div>
            </div>
            <div class="toolbar-row">
              <button id="btnSyncOzon" class="btn btn-primary" onclick="syncOzon()">🔄 Синхронизировать с Ozon</button>
              <button class="btn" onclick="testPrint()">🖨️ Тестовая печать (<span class="label-size-text">40x30</span>)</button>
              <button class="btn btn-accent" onclick="switchTab('editor')">✏️ Открыть редактор стикера</button>
              <div class="format-chip">
                <span>📐 Этикетка:</span>
                <select id="quickLabelFormat" onchange="onQuickLabelFormatChange()">
                  <option value="40x30">40×30 мм</option>
                  <option value="58x40">58×40 мм</option>
                  <option value="custom">Другой...</option>
                </select>
              </div>
              <button id="btnPrintAllRangesQuick" class="btn" onclick="printRangesLargeAll()">🏷️ Все диапазоны крупно</button>
            </div>
          </div>

          <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:10px;">
            <div style="font-weight:700; font-size:15px;">Сетка ячеек КГТ</div>
            <div style="font-size:12px; color:var(--muted);">Нажмите на ячейку, чтобы вручную занять или освободить</div>
          </div>
          <div id="cellsGrid"></div>
        </section>

        <!-- ВКЛАДКА 2: РЕДАКТОР СТИКЕРОВ -->
        <section id="tab-editor" class="tab-pane">
          <div class="editor-layout">
            <div class="card" style="margin-bottom:0;">
              <div class="toolbar-row" style="justify-content:space-between; margin-bottom:14px;">
                <div class="toolbar-row">
                  <span style="font-size:12.5px; color:var(--muted); font-weight:600;">📐 Формат:</span>
                  <select id="edFormatSelect" class="select" style="width:auto;" onchange="edOnPresetChange()">
                    <option value="40x30">40×30 мм (компактный)</option>
                    <option value="58x40">58×40 мм (стандартный)</option>
                    <option value="58x30">58×30 мм</option>
                    <option value="58x60">58×60 мм</option>
                    <option value="75x120">75×120 мм</option>
                    <option value="custom">Свой размер</option>
                  </select>
                  <input id="edWidthMM" class="input input-num" type="number" min="20" max="120" value="40" onchange="edOnCustomSizeChange()">
                  <span style="color:var(--muted);">×</span>
                  <input id="edHeightMM" class="input input-num" type="number" min="15" max="200" value="30" onchange="edOnCustomSizeChange()">
                  <span style="font-size:12px; color:var(--muted);">мм</span>
                </div>
                <div class="toolbar-row">
                  <button class="btn btn-accent btn-sm" onclick="edAddBlock()">+ Текст</button>
                  <button class="btn btn-sm" onclick="edDownloadPNG()">💾 PNG</button>
                  <button class="btn btn-sm" onclick="edClear()">🧹 Очистить</button>
                </div>
              </div>

              <div class="editor-stage">
                <div class="canvas-shell">
                  <canvas id="stickerCanvas"></canvas>
                </div>
                <div class="stage-meta">
                  <span id="edMetaSize">Размер: 40×30 мм</span>
                  <span id="edMetaDots">Холст: 320×240 px (203 DPI)</span>
                  <span>Шрифт: Arial (базовый)</span>
                </div>
              </div>
              <div style="font-size:12px; color:var(--muted); margin-top:10px;">
                💡 Перетаскивайте текст мышкой прямо по холсту (прилипает к центру). Двойной клик открывает ввод. <strong>Ctrl+Enter</strong> — быстрая печать.
              </div>
            </div>

            <div class="card" style="margin-bottom:0;">
              <div class="field">
                <div class="field-label"><span>Текстовые блоки</span><span id="edBlocksCount">1</span></div>
                <div id="edBlocksList" class="blocks-list"></div>
              </div>

              <div id="edControls">
                <div class="field">
                  <div class="field-label"><span>Текст (Enter — перенос строки)</span></div>
                  <textarea id="edTextInput" class="textarea" style="min-height:84px; resize:vertical; font-family:Arial,sans-serif;" placeholder="Введите текст стикера..."></textarea>
                </div>

                <div class="field">
                  <div class="field-label"><span>Размер шрифта</span><span id="edFontSizeVal">32 px</span></div>
                  <div class="toolbar-row">
                    <button class="btn btn-sm" onclick="edStepSize(-4)">−</button>
                    <input id="edFontSizeRange" type="range" min="12" max="140" value="32">
                    <button class="btn btn-sm" onclick="edStepSize(4)">+</button>
                  </div>
                </div>

                <div class="field">
                  <div class="field-label"><span>Стиль и выравнивание</span></div>
                  <div class="toolbar-row">
                    <button id="edBtnBold" class="btn btn-sm" onclick="edToggleBold()"><strong>Ж</strong> Жирный</button>
                    <button id="edBtnLeft" class="btn btn-sm" onclick="edSetAlign('left')">⬅</button>
                    <button id="edBtnCenter" class="btn btn-sm" onclick="edSetAlign('center')">⬌</button>
                    <button id="edBtnRight" class="btn btn-sm" onclick="edSetAlign('right')">➡</button>
                  </div>
                </div>

                <div class="field">
                  <div class="field-label"><span>Позиция и действия</span></div>
                  <div class="toolbar-row">
                    <button class="btn btn-sm" onclick="edCenter('h')">↔ Центр X</button>
                    <button class="btn btn-sm" onclick="edCenter('v')">↕ Центр Y</button>
                    <button class="btn btn-sm" onclick="edDuplicate()">📋 Дубль</button>
                    <button class="btn btn-sm btn-danger" onclick="edDelete()">🗑</button>
                  </div>
                </div>
              </div>

              <div class="divider"></div>

              <div class="field">
                <label class="checkbox-row">
                  <input id="edChkBorder" type="checkbox" onchange="edRender()">
                  <span>Тонкая рамка по краю стикера</span>
                </label>
              </div>

              <div class="toolbar-row" style="margin-top:10px;">
                <span style="font-size:12.5px; color:var(--muted);">Копий:</span>
                <input id="edCopies" class="input input-num" type="number" min="1" max="50" value="1">
                <button id="edBtnPrint" class="btn btn-primary" style="flex:1;" onclick="edPrint()">🖨️ Печать</button>
              </div>
              <div id="edStatusMsg" style="margin-top:8px; font-size:12.5px; font-weight:600; min-height:18px;"></div>
            </div>
          </div>
        </section>

        <!-- ВКЛАДКА 3: QR И КРУПНЫЕ ЗОНЫ -->
        <section id="tab-labels" class="tab-pane">
          <div id="qrCardSection" class="card">
            <div class="card-header">
              <div>
                <div class="card-title">📱 QR-коды активации диапазонов</div>
                <div class="card-subtitle">Сканируются для переключения активной зоны КГТ и выхода из режима.</div>
              </div>
              <div class="toolbar-row no-print">
                <button class="btn btn-sm" onclick="toggleSelectAllQRs()">Выбрать все</button>
                <button id="btnPrintSelectedQRs" class="btn btn-primary btn-sm" onclick="printSelectedQRs()">🖨️ Печать на Xprinter (<span class="label-size-text">40x30</span>)</button>
                <button class="btn btn-sm" onclick="printQRSheet()">📄 Печать A4</button>
              </div>
            </div>
            <div id="qrGrid" class="qr-grid">
              <div style="color:var(--muted); font-size:13px;">Загрузка QR-кодов...</div>
            </div>
          </div>

          <div id="largeRangesCard" class="card">
            <div class="card-header">
              <div>
                <div class="card-title">🏷️ Крупные этикетки диапазонов (<span class="label-size-text">40x30</span> мм)</div>
                <div class="card-subtitle">Только «КГТ» и крупный номер диапазона для наклейки на стеллаж.</div>
              </div>
              <div class="toolbar-row no-print">
                <button class="btn btn-sm" onclick="toggleSelectAllLargeRanges()">Выбрать все</button>
                <button id="btnPrintSelectedLargeRanges" class="btn btn-primary btn-sm" onclick="printSelectedLargeRanges()">🖨️ Печать на Xprinter (<span class="label-size-text">40x30</span>)</button>
                <button class="btn btn-sm" onclick="printLargeRangesSheet()">📄 Печать A4</button>
              </div>
            </div>
            <div id="largeRangesGrid" class="large-ranges-grid">
              <div style="color:var(--muted); font-size:13px;">Загрузка диапазонов...</div>
            </div>
          </div>
        </section>

        <!-- ВКЛАДКА 4: РАСШИРЕНИЕ (МАСТЕР ПОДКЛЮЧЕНИЯ) -->
        <section id="tab-extension" class="tab-pane">
          <div id="extHero" class="ext-hero">
            <div>
              <h2 id="extHeroTitle">⏳ Ожидание подключения расширения</h2>
              <p id="extHeroDesc">Подключите папку ниже один раз в Chrome / Яндекс.Браузере / Edge и откройте вкладку turbo-pvz.ozon.ru.</p>
            </div>
            <div class="pill" id="extVersionPill">Версия: —</div>
          </div>

          <div class="card">
            <div class="card-header" style="margin-bottom:10px;">
              <div>
                <div class="card-title">📁 Постоянная папка расширения</div>
                <div class="card-subtitle">Ozon Cell автоматически распаковывает и обновляет расширение сюда при каждом запуске. Путь никогда не меняется.</div>
              </div>
            </div>
            <div class="path-box">
              <div id="extPathText" class="path-text">%APPDATA%\OzonCell\extension</div>
              <button class="btn btn-primary btn-sm" onclick="copyText('extPathText', 'Путь к папке расширения скопирован!')">📋 Скопировать путь</button>
              <button class="btn btn-sm" onclick="openExtensionFolder()">📂 Открыть папку</button>
            </div>

            <div class="wizard-steps">
              <div class="wizard-step">
                <div class="wizard-num">1</div>
                <h4>Откройте страницу расширений</h4>
                <p style="margin-bottom:10px;">Вставьте адрес в адресную строку Chrome, Яндекс.Браузера или Edge:</p>
                <button class="btn btn-sm" style="width:100%;" onclick="copyLiteral('chrome://extensions/', 'Адрес chrome://extensions/ скопирован!')">📋 Скопировать chrome://extensions/</button>
              </div>
              <div class="wizard-step">
                <div class="wizard-num">2</div>
                <h4>Включите «Режим разработчика»</h4>
                <p>Переключите тумблер в правом верхнем углу страницы расширений, затем нажмите <strong>«Загрузить распакованное»</strong>.</p>
              </div>
              <div class="wizard-step">
                <div class="wizard-num">3</div>
                <h4>Вставьте скопированный путь</h4>
                <p>В окне выбора папки вставьте путь из блока выше (<code>Ctrl+V</code> → Enter) и выберите папку. После этого откройте <code>turbo-pvz.ozon.ru</code> — статус сверху сразу станет зелёным.</p>
              </div>
            </div>
          </div>

          <div class="card">
            <div class="card-title" style="margin-bottom:6px;">🔄 Как происходят обновления</div>
            <p style="font-size:13px; color:var(--muted); line-height:1.55;">
              Больше не нужно каждый раз переустанавливать расширение. Когда вы скачаете новый <code>kgt-agent.exe</code>, он сам обновит файлы внутри этой же папки (<code>%APPDATA%\OzonCell\extension</code>). В браузере достаточно один раз нажать значок обновления <strong>↻</strong> на карточке расширения (или просто перезапустить браузер).
            </p>
          </div>
        </section>

        <!-- ВКЛАДКА 5: НАСТРОЙКИ -->
        <section id="tab-settings" class="tab-pane">
          <div class="settings-grid">
            <div class="card">
              <div class="card-header">
                <div class="card-title">🖨️ Принтер</div>
                <button class="btn btn-sm" onclick="refreshPrinters()">🔄 Обновить список</button>
              </div>
              <div class="form-field" style="margin-bottom:10px;">
                <label>Выбор установленного принтера Windows</label>
                <select id="cfgPrinterSelect" class="select" onchange="onPrinterSelectChange()"></select>
              </div>
              <div class="form-grid-2">
                <div class="form-field">
                  <label>Имя принтера (вручную)</label>
                  <input id="cfgPrinterName" class="input" placeholder="Xprinter XP-365B">
                </div>
                <div class="form-field">
                  <label>Режим печати</label>
                  <select id="cfgPrinterMode" class="select">
                    <option value="winspool">winspool (прямая RAW)</option>
                    <option value="powershell">powershell (fallback)</option>
                    <option value="mock">mock (эмуляция без печати)</option>
                  </select>
                </div>
              </div>
            </div>

            <div class="card">
              <div class="card-header">
                <div class="card-title">📐 Этикетка КГТ (TSPL)</div>
              </div>
              <div class="form-field" style="margin-bottom:10px;">
                <label>Пресет формата</label>
                <select id="cfgLabelPreset" class="select" onchange="onSettingsPresetChange()">
                  <option value="40x30">40×30 мм (компактная)</option>
                  <option value="58x40">58×40 мм (стандартная)</option>
                  <option value="custom">Свой размер</option>
                </select>
              </div>
              <div class="form-grid-3" style="margin-bottom:10px;">
                <div class="form-field"><label>Ширина (мм)</label><input id="cfgLabelWidth" class="input" type="number" min="20" max="120" oninput="onManualLabelSizeInput()"></div>
                <div class="form-field"><label>Высота (мм)</label><input id="cfgLabelHeight" class="input" type="number" min="15" max="200" oninput="onManualLabelSizeInput()"></div>
                <div class="form-field"><label>Зазор (мм)</label><input id="cfgLabelGap" class="input" type="number" min="0" max="15" oninput="syncRegularSizeFromKGT()"></div>
              </div>
              <div class="form-grid-2">
                <div class="form-field">
                  <label>Ориентация (DIRECTION)</label>
                  <select id="cfgLabelDirection" class="select">
                    <option value="0">0 (обычная)</option>
                    <option value="1">1 (поворот 180°)</option>
                  </select>
                </div>
                <div class="form-field">
                  <label>Кодовая страница</label>
                  <select id="cfgLabelCodepage" class="select">
                    <option value="UTF-8">UTF-8</option>
                    <option value="1251">1251 (Windows)</option>
                  </select>
                </div>
              </div>
            </div>

            <div class="card">
              <div class="card-header">
                <div class="card-title">📦 Обычные посылки (не-КГТ)</div>
              </div>
              <div class="toolbar-row" style="margin-bottom:12px; gap:14px;">
                <label class="checkbox-row"><input id="cfgRegEnabled" type="checkbox"><span>Включено</span></label>
                <label class="checkbox-row"><input id="cfgRegAutoPrint" type="checkbox"><span>Автопечать</span></label>
                <label class="checkbox-row"><input id="cfgRegVoice" type="checkbox"><span>Озвучка полки</span></label>
              </div>
              <label class="checkbox-row" style="margin-bottom:10px;">
                <input id="cfgRegSyncSize" type="checkbox" onchange="syncRegularSizeFromKGT()">
                <span>Использовать тот же размер этикетки, что и для КГТ</span>
              </label>
              <div id="regSizeGrid" class="form-grid-3">
                <div class="form-field"><label>Ширина (мм)</label><input id="cfgRegWidth" class="input" type="number" min="20" max="120"></div>
                <div class="form-field"><label>Высота (мм)</label><input id="cfgRegHeight" class="input" type="number" min="15" max="200"></div>
                <div class="form-field"><label>Зазор (мм)</label><input id="cfgRegGap" class="input" type="number" min="0" max="15"></div>
              </div>
            </div>

            <div class="card">
              <div class="card-header">
                <div class="card-title">🔊 Звук, голос и система</div>
              </div>
              <div class="toolbar-row" style="margin-bottom:12px; gap:14px;">
                <label class="checkbox-row"><input id="cfgContinuousScan" type="checkbox"><span>Непрерывный скан</span></label>
                <label class="checkbox-row"><input id="cfgSoundEnabled" type="checkbox"><span>Сигналы Beep</span></label>
                <label class="checkbox-row"><input id="cfgVoiceEnabled" type="checkbox"><span>Голос SAPI</span></label>
              </div>
              <div class="form-grid-3" style="margin-bottom:10px;">
                <div class="form-field"><label>Таймаут КГТ (сек)</label><input id="cfgTimeoutSec" class="input" type="number" min="0" max="600"></div>
                <div class="form-field"><label>Скорость голоса</label><input id="cfgVoiceRate" class="input" type="number" min="-10" max="10"></div>
                <div class="form-field"><label>Порт (рестарт)</label><input id="cfgServerPort" class="input" type="number" min="1024" max="65535"></div>
              </div>
              <div class="form-field"><label>Ozon Base URL</label><input id="cfgOzonURL" class="input"></div>
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <div>
                <div class="card-title">🗂️ Диапазоны ячеек КГТ</div>
                <div class="card-subtitle">Укажите название, префикс и номера ячеек — QR-коды активации создаются автоматически.</div>
              </div>
              <button class="btn btn-teal btn-sm" onclick="addRangeRow()">+ Добавить диапазон</button>
            </div>
            <div id="rangesEditorList"></div>
          </div>

          <div class="card">
            <div class="card-header" style="margin-bottom:10px;">
              <div>
                <div class="card-title">🔄 Обновления программы</div>
                <div class="card-subtitle">Проверка новых версий на GitHub Releases. Программа сама не обновляется — только предлагает обновиться в 1 клик (с проверкой SHA-256).</div>
              </div>
              <span id="settingsUpdateBadge" class="pill">Версия: —</span>
            </div>
            <div style="display:flex; flex-direction:column; gap:10px;">
              <div style="display:flex; flex-wrap:wrap; gap:16px; font-size:12.5px; color:var(--muted);">
                <div>Текущая версия: <code id="settingsCurrentVersion">—</code></div>
                <div>Последняя проверка: <span id="settingsLastChecked" style="color:#e2e8f0;">ещё не выполнялась</span></div>
              </div>
              <label class="checkbox-row">
                <input id="cfgAutoCheckUpdates" type="checkbox" checked>
                <span>Автоматически проверять обновления при запуске и в фоне (раз в 6 часов)</span>
              </label>
              <div class="toolbar-row">
                <button id="btnCheckUpdates" class="btn btn-sm" onclick="checkForUpdates()">🔍 Проверить обновления</button>
                <button id="btnSettingsInstallUpdate" class="btn btn-success btn-sm" style="display:none;" onclick="openUpdateModal()">⬇️ Установить обновление</button>
                <button id="btnClearSkippedUpdate" class="btn btn-sm" style="display:none;" onclick="clearSkippedUpdate()">Вернуть напоминание</button>
              </div>
              <div id="settingsUpdateMsg" style="font-size:12.5px; color:var(--muted);"></div>
            </div>
          </div>

          <div class="card">
            <div class="card-header" style="margin-bottom:10px;">
              <div class="card-title">💾 Файлы данных (сохраняются при обновлениях)</div>
              <button class="btn btn-sm" onclick="openAppDataFolder()">📂 Открыть папку данных</button>
            </div>
            <div style="display:flex; flex-direction:column; gap:6px; font-size:12.5px; color:var(--muted);">
              <div>Конфигурация: <code id="cfgFilePath">%APPDATA%\OzonCell\config.json</code></div>
              <div>Расширение браузера: <code id="cfgExtPath">%APPDATA%\OzonCell\extension</code></div>
            </div>
          </div>

          <div class="settings-sticky">
            <span id="settingsMsg" class="settings-msg"></span>
            <div class="toolbar-row">
              <button class="btn" onclick="loadSettingsForm()">Отменить изменения</button>
              <button class="btn" onclick="saveSettings(true)">💾 Сохранить и пробная печать</button>
              <button id="btnSaveSettings" class="btn btn-primary" onclick="saveSettings(false)">💾 Сохранить и применить</button>
            </div>
          </div>
        </section>

        <!-- ВКЛАДКА 6: ЖУРНАЛ И ЛОГИ -->
        <section id="tab-logs" class="tab-pane">
          <div class="card">
            <div class="card-header">
              <div class="segmented">
                <button id="segHistory" class="seg-btn active" onclick="switchLogMode('history')">История операций</button>
                <button id="segConsole" class="seg-btn" onclick="switchLogMode('console')">Логи агента</button>
              </div>
              <div class="toolbar-row">
                <button id="btnCopyLogs" class="btn btn-sm" style="display:none;" onclick="copyConsoleLogs()">📋 Копировать логи</button>
                <button class="btn btn-sm" onclick="refreshLogsTab()">🔄 Обновить</button>
              </div>
            </div>

            <div id="historyPane">
              <div style="overflow-x:auto;">
                <table class="log-table">
                  <thead>
                    <tr>
                      <th>Время</th>
                      <th>Событие</th>
                      <th>Ячейка</th>
                      <th>Штрихкод</th>
                      <th>Детали</th>
                    </tr>
                  </thead>
                  <tbody id="historyBody"></tbody>
                </table>
              </div>
            </div>

            <div id="consolePane" style="display:none;">
              <div id="consoleBox" class="console-box">Загрузка логов...</div>
            </div>
          </div>
        </section>
      </main>
    </div>
  </div>

  <!-- Модальное окно действий с ячейкой -->
  <div id="cellModal" class="modal-backdrop" onclick="if(event.target===this) closeCellModal()">
    <div class="modal-box">
      <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:12px;">
        <h3 id="cellModalTitle" style="font-size:17px;">Ячейка</h3>
        <button class="btn btn-sm" onclick="closeCellModal()">✕</button>
      </div>
      <div id="cellModalBody" style="margin-bottom:14px;"></div>
      <div class="toolbar-row" style="justify-content:flex-end;">
        <button class="btn btn-sm" onclick="closeCellModal()">Отмена</button>
        <button id="cellModalActionBtn" class="btn btn-primary btn-sm">Выполнить</button>
      </div>
    </div>
  </div>

  <!-- Модальное окно обновления программы -->
  <div id="updateModal" class="modal-backdrop" onclick="if(event.target===this) onUpdateBackdropClick()">
    <div class="update-modal-box">
      <div style="display:flex; justify-content:space-between; align-items:center; gap:10px;">
        <h3 id="updateModalTitle" style="font-size:17px;">✨ Обновление Ozon Cell</h3>
        <button id="btnCloseUpdateModalTop" class="btn btn-sm" onclick="closeUpdateModal()">✕</button>
      </div>

      <div class="update-meta-grid">
        <div class="update-meta-item">
          <div class="update-meta-label">Текущая</div>
          <div id="updMetaCurrent" class="update-meta-val">—</div>
        </div>
        <div class="update-meta-item">
          <div class="update-meta-label">Новая</div>
          <div id="updMetaLatest" class="update-meta-val green">—</div>
        </div>
        <div class="update-meta-item">
          <div class="update-meta-label">Размер</div>
          <div id="updMetaSize" class="update-meta-val">—</div>
        </div>
        <div class="update-meta-item">
          <div class="update-meta-label">Дата выхода</div>
          <div id="updMetaDate" class="update-meta-val">—</div>
        </div>
      </div>

      <div>
        <div style="font-size:12px; font-weight:700; color:var(--muted); text-transform:uppercase; letter-spacing:0.04em; margin-bottom:6px;">Что нового</div>
        <div id="updateNotes" class="release-notes-box">Загрузка списка изменений...</div>
      </div>

      <div id="updateProgressWrap" class="progress-wrap" style="display:none;">
        <div class="progress-head">
          <span id="updateProgressLabel">Подготовка...</span>
          <span id="updateProgressNumbers">0%</span>
        </div>
        <div class="progress-track">
          <div id="updateProgressBar" class="progress-bar"></div>
        </div>
      </div>

      <div id="updateErrorBox" class="update-error-box" style="display:none;"></div>

      <div id="updateSelfWarn" class="update-note">
        💾 Все настройки, база ячеек и расширение браузера в <code>%APPDATA%\OzonCell\</code> полностью сохранятся.
      </div>

      <div class="toolbar-row" style="justify-content:space-between; margin-top:2px;">
        <div class="toolbar-row">
          <button id="btnModalCheckUpdates" class="btn btn-sm" onclick="checkForUpdates()">🔍 Проверить</button>
          <button id="btnOpenRelease" class="btn btn-sm" onclick="openReleasePage()">🌐 GitHub</button>
          <button id="btnSkipUpdate" class="btn btn-sm" onclick="skipCurrentUpdate()">Пропустить версию</button>
        </div>
        <div class="toolbar-row">
          <button id="btnCloseUpdateModal" class="btn btn-sm" onclick="closeUpdateModal()">Позже</button>
          <button id="btnInstallUpdate" class="btn btn-success btn-sm" onclick="installUpdate()">⬇️ Скачать и установить</button>
        </div>
      </div>
    </div>
  </div>

  <!-- Тост-уведомления -->
  <div id="toastWrap" class="toast-wrap"></div>

  <script>
    const TAB_TITLES = {
      overview: 'Обзор и ячейки КГТ',
      editor: 'Редактор стикера',
      labels: 'QR-коды и складские таблички',
      extension: 'Подключение расширения браузера',
      settings: 'Настройки Ozon Cell',
      logs: 'Журнал операций и логи агента'
    };

    let currentTab = 'overview';
    let currentLogMode = 'history';
    let currentLabelSizeText = '40x30';
    let lastStatus = null;
    let lastCellsSig = '';
    let editorInitialized = false;
    let settingsLoaded = false;
    let qrItems = [];
    let largeRangeItems = [];
    let editorRanges = [];
    let loadedExitTriggerCodes = [];
    let lastUpdateState = null;
    let dismissedUpdateVersion = '';
    let bannerSnoozeUntil = 0;
    let autoPromptedVersion = '';
    let justUpdatedToastShown = false;
    let loadedSkippedVersion = '';
    let updatePollTimer = null;

    let collapsedGroups = new Set();
    try {
      const saved = localStorage.getItem('kgt_collapsed_groups');
      if (saved) collapsedGroups = new Set(JSON.parse(saved));
    } catch (e) {}

    function escapeHtml(s) {
      return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({
        '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
      }[c]));
    }

    function showToast(msg, kind) {
      const wrap = document.getElementById('toastWrap');
      const el = document.createElement('div');
      el.className = 'toast' + (kind === 'ok' ? ' ok' : (kind === 'err' ? ' err' : ''));
      el.textContent = msg;
      wrap.appendChild(el);
      setTimeout(() => {
        el.style.opacity = '0';
        el.style.transition = 'opacity 0.25s';
        setTimeout(() => el.remove(), 260);
      }, 3400);
    }

    async function copyLiteral(text, toastMsg) {
      try {
        if (navigator.clipboard && navigator.clipboard.writeText) {
          await navigator.clipboard.writeText(text);
        } else {
          const ta = document.createElement('textarea');
          ta.value = text;
          document.body.appendChild(ta);
          ta.select();
          document.execCommand('copy');
          ta.remove();
        }
        showToast('✅ ' + (toastMsg || 'Скопировано'), 'ok');
      } catch (e) {
        showToast('Не удалось скопировать: ' + e.message, 'err');
      }
    }

    function copyText(elementId, toastMsg) {
      const el = document.getElementById(elementId);
      if (!el) return;
      copyLiteral(el.textContent.trim(), toastMsg);
    }

    function switchTab(tab) {
      if (!TAB_TITLES[tab]) tab = 'overview';
      currentTab = tab;
      document.querySelectorAll('.nav-item').forEach(btn => {
        btn.classList.toggle('active', btn.dataset.tab === tab);
      });
      document.querySelectorAll('.tab-pane').forEach(pane => {
        pane.classList.toggle('active', pane.id === 'tab-' + tab);
      });
      document.getElementById('topbarTitle').textContent = TAB_TITLES[tab];

      if (tab === 'editor' && !editorInitialized) {
        edInit();
      } else if (tab === 'labels') {
        loadQRCodes();
        loadLargeRanges();
      } else if (tab === 'settings' && !settingsLoaded) {
        loadSettingsForm();
      } else if (tab === 'logs') {
        refreshLogsTab();
      }
    }

    function switchLogMode(mode) {
      currentLogMode = mode;
      document.getElementById('segHistory').classList.toggle('active', mode === 'history');
      document.getElementById('segConsole').classList.toggle('active', mode === 'console');
      document.getElementById('historyPane').style.display = mode === 'history' ? '' : 'none';
      document.getElementById('consolePane').style.display = mode === 'console' ? '' : 'none';
      document.getElementById('btnCopyLogs').style.display = mode === 'console' ? '' : 'none';
      refreshLogsTab();
    }

    function refreshLogsTab() {
      if (currentLogMode === 'history') loadHistory();
      else loadConsoleLogs();
    }

    async function loadStatus() {
      try {
        const res = await fetch('/api/v1/status');
        if (!res.ok) return;
        const data = await res.json();
        lastStatus = data;

        const lc = data.label_config || { width_mm: 40, height_mm: 30 };
        const sizeLabel = (lc.width_mm || 40) + 'x' + (lc.height_mm || 30);
        currentLabelSizeText = sizeLabel;

        // Topbar state
        const topState = document.getElementById('topStatePill');
        if (data.state === 'WAITING_KGT') {
          let rText = 'ВСЕ ЯЧЕЙКИ';
          if (data.active_range) {
            rText = data.active_range.name + ' (' + data.active_range.prefix + data.active_range.start + '..' + data.active_range.end + ')';
          }
          topState.textContent = '⚡ КГТ: ' + rText;
          topState.className = 'pill waiting';
        } else {
          topState.textContent = '● IDLE';
          topState.className = 'pill idle';
        }

        const topOzon = document.getElementById('topOzonPill');
        const navDot = document.getElementById('navExtDot');
        const onboard = document.getElementById('onboardBanner');
        const authEl = document.getElementById('authStatus');
        const authMeta = document.getElementById('authMeta');
        const extHero = document.getElementById('extHero');
        const extHeroTitle = document.getElementById('extHeroTitle');
        const extHeroDesc = document.getElementById('extHeroDesc');

        const os = data.ozon_sync || {};
        const st = os.state || (data.has_auth ? 'connected' : 'disconnected');
        extHero.classList.remove('connected', 'error');
        navDot.classList.remove('ok', 'err');

        const onboardTitle = onboard.querySelector('strong');
        const onboardDesc = onboard.querySelector('span');

        if (st === 'syncing') {
          topOzon.textContent = '🔄 Ozon: синхронизация...';
          topOzon.className = 'pill warn';
          onboard.style.display = 'none';
          authEl.textContent = 'Синхронизация...';
          authEl.style.color = '#60a5fa';
          authMeta.textContent = os.extension_live ? 'Расширение онлайн' : 'Проверка сохранённой сессии';
          extHeroTitle.textContent = '🔄 Выполняется синхронизация с Ozon...';
          extHeroDesc.textContent = 'Проверяем список полок и остатки Turbo-PVZ.';
        } else if (st === 'connected') {
          topOzon.textContent = '✅ Ozon: подключено';
          topOzon.className = 'pill ok';
          navDot.classList.add('ok');
          onboard.style.display = 'none';
          authEl.textContent = 'Подключено';
          authEl.style.color = '#22c55e';
          authMeta.textContent = 'Браузер онлайн • синхр. ' + (os.last_sync_at || os.auth_updated_at || 'только что');
          extHero.classList.add('connected');
          extHeroTitle.textContent = '✅ Расширение онлайн и синхронизировано';
          extHeroDesc.textContent = 'Сигнал от браузера: ' + (os.extension_last_seen || 'только что') + ' • Успешная синхр.: ' + (os.last_sync_at || '—');
        } else if (st === 'extension_only') {
          topOzon.textContent = '⏳ Ozon: ждём синхр.';
          topOzon.className = 'pill warn';
          onboard.style.display = 'none';
          authEl.textContent = 'Браузер онлайн';
          authEl.style.color = '#f59e0b';
          authMeta.textContent = 'Ожидание успешной синхронизации API';
          extHeroTitle.textContent = '⏳ Расширение подключено, ждём синхронизации';
          extHeroDesc.textContent = 'Сигнал от браузера получен (' + (os.extension_last_seen || 'только что') + '). Нажмите «Синхронизировать с Ozon» на вкладке Обзор.';
        } else if (st === 'token_only') {
          topOzon.textContent = '⚠️ Браузер не открыт';
          topOzon.className = 'pill warn';
          onboard.style.display = 'none';
          authEl.textContent = 'Без браузера';
          authEl.style.color = '#f59e0b';
          authMeta.textContent = 'Сессия работает (синхр. ' + (os.last_sync_at || '—') + '), но расширение оффлайн';
          extHeroTitle.textContent = '⚠️ Сессия Ozon работает, но браузер не в сети';
          extHeroDesc.textContent = 'Последняя синхронизация API прошла успешно (' + (os.last_sync_at || '—') + '), но расширение не присылало сигнал (откройте turbo-pvz.ozon.ru для автообновления токена).';
        } else if (st === 'error') {
          topOzon.textContent = '❌ Ozon: требуется вход';
          topOzon.className = 'pill err';
          navDot.classList.add('err');
          onboard.style.display = 'flex';
          if (onboardTitle) onboardTitle.textContent = '❌ Нет активной сессии Ozon Turbo-PVZ';
          if (onboardDesc) onboardDesc.textContent = os.last_sync_error || 'Токен устарел или браузер закрыт. Откройте turbo-pvz.ozon.ru с подключённым расширением.';
          authEl.textContent = 'Нет связи';
          authEl.style.color = '#ef4444';
          authMeta.textContent = os.last_sync_error ? os.last_sync_error.slice(0, 68) : ('Токен от ' + (os.auth_updated_at || '—') + ' устарел');
          extHero.classList.add('error');
          extHeroTitle.textContent = '❌ Требуется активная вкладка Ozon Turbo-PVZ';
          extHeroDesc.textContent = (os.last_sync_error ? os.last_sync_error + ' ' : '') + 'Откройте turbo-pvz.ozon.ru в браузере с расширением — авторизация обновится сама.';
        } else if (st === 'token_unchecked') {
          topOzon.textContent = '⏳ Ozon: не проверено';
          topOzon.className = 'pill warn';
          onboard.style.display = 'flex';
          if (onboardTitle) onboardTitle.textContent = '⏳ Браузер не подключён (есть старая сессия)';
          if (onboardDesc) onboardDesc.textContent = 'Откройте turbo-pvz.ozon.ru или нажмите «Синхронизировать с Ozon», чтобы проверить связь.';
          authEl.textContent = 'Не проверено';
          authEl.style.color = '#f59e0b';
          authMeta.textContent = 'Старый токен от ' + (os.auth_updated_at || '—') + ' • расширение оффлайн';
          extHeroTitle.textContent = '⏳ Расширение не в сети (найдена сохранённая сессия)';
          extHeroDesc.textContent = 'В базе есть сессия от ' + (os.auth_updated_at || '—') + ', но живой сигнал от браузера ещё не поступал.';
        } else {
          topOzon.textContent = '⏳ Ozon: не подключено';
          topOzon.className = 'pill warn';
          onboard.style.display = 'flex';
          if (onboardTitle) onboardTitle.textContent = '🧩 Остался один шаг — подключите расширение Ozon Turbo-PVZ';
          if (onboardDesc) onboardDesc.textContent = 'Программа уже распаковала его в постоянную папку. Подключение занимает 30 секунд один раз.';
          authEl.textContent = 'Не подключено';
          authEl.style.color = '#f59e0b';
          authMeta.textContent = 'Браузер и расширение не обнаружены';
          extHeroTitle.textContent = '⏳ Ожидание подключения расширения';
          extHeroDesc.textContent = 'Подключите папку ниже один раз в Chrome / Яндекс.Браузере / Edge и откройте вкладку turbo-pvz.ozon.ru.';
        }

        const pShort = (data.printer_name || 'не задан');
        document.getElementById('topPrinterPill').textContent = '🖨️ ' + pShort + ' • ' + sizeLabel;
        document.getElementById('sidebarPrinter').textContent = 'Принтер: ' + pShort;
        document.getElementById('sidebarFormat').textContent = 'Этикетка: ' + sizeLabel + ' мм';
        document.getElementById('freeCount').textContent = data.cells_free || 0;
        document.getElementById('occupiedCount').textContent = data.cells_occupied || 0;
        document.getElementById('printerStatus').textContent = pShort + ' (' + data.printer_mode + ')';

        document.querySelectorAll('.label-size-text').forEach(el => { el.textContent = sizeLabel; });
        const quickSel = document.getElementById('quickLabelFormat');
        if (quickSel) {
          quickSel.value = (sizeLabel === '40x30' || sizeLabel === '58x40') ? sizeLabel : 'custom';
        }

        if (data.extension_path) {
          document.getElementById('extPathText').textContent = data.extension_path;
          document.getElementById('cfgExtPath').textContent = data.extension_path;
        }
        if (data.extension_version) {
          const upd = data.extension_updated > 0 ? ' • обновлено файлов: ' + data.extension_updated : '';
          document.getElementById('extVersionPill').textContent = 'Версия v' + data.extension_version + upd;
        }
        if (data.config_path) {
          document.getElementById('cfgFilePath').textContent = data.config_path;
        }
        if (data.update) {
          renderUpdateUI(data.update, data.extension_updated || 0);
        } else if (data.app_version) {
          renderUpdateUI({ current_version: data.app_version, state: 'idle' }, data.extension_updated || 0);
        }

        // Обновляем сетку ячеек только если данные изменились
        const sig = JSON.stringify({ c: data.cells || [], r: data.cell_ranges || [] });
        if (sig !== lastCellsSig) {
          lastCellsSig = sig;
          renderCells(data.cells || [], data.cell_ranges || []);
        }
      } catch (e) {
        console.error('Ошибка /api/v1/status:', e);
      }
    }

    function toggleGroup(groupId) {
      if (collapsedGroups.has(groupId)) collapsedGroups.delete(groupId);
      else collapsedGroups.add(groupId);
      try { localStorage.setItem('kgt_collapsed_groups', JSON.stringify(Array.from(collapsedGroups))); } catch (e) {}
      const content = document.getElementById('content_' + groupId);
      const header = document.getElementById('header_' + groupId);
      const arrow = document.getElementById('arrow_' + groupId);
      const isCol = collapsedGroups.has(groupId);
      if (content) content.style.display = isCol ? 'none' : '';
      if (header) header.classList.toggle('collapsed', isCol);
      if (arrow) arrow.textContent = isCol ? '▶' : '▼';
    }

    function createCellCard(cell) {
      const div = document.createElement('div');
      const isFree = cell.status === 'free';
      div.className = 'cell-card ' + (isFree ? 'free' : 'occupied');
      div.onclick = () => openCellModal(cell);
      let html = '<div class="cell-name">' + escapeHtml(cell.name) + '</div>' +
        '<span class="cell-tag">' + (isFree ? 'Свободна' : 'Занята') + '</span>';
      if (cell.item_barcode) {
        html += '<div class="cell-barcode" title="' + escapeHtml(cell.item_barcode) + '">' + escapeHtml(cell.item_barcode) + '</div>';
      }
      div.innerHTML = html;
      return div;
    }

    function renderCells(rawCells, rawRanges) {
      const container = document.getElementById('cellsGrid');
      container.innerHTML = '';

      const cells = rawCells.slice().sort((a, b) => {
        const na = parseInt((a.name || '').replace(/\D+/g, ''), 10) || 0;
        const nb = parseInt((b.name || '').replace(/\D+/g, ''), 10) || 0;
        if (na !== nb) return na - nb;
        return (a.name || '').localeCompare(b.name || '', undefined, { numeric: true });
      });

      const ranges = rawRanges.slice().sort((a, b) => {
        const aF = (a.start === 1 && a.end <= 20) || (a.name && a.name.toLowerCase().includes('пол'));
        const bF = (b.start === 1 && b.end <= 20) || (b.name && b.name.toLowerCase().includes('пол'));
        if (aF && !bF) return -1;
        if (!aF && bF) return 1;
        return (a.start || 0) - (b.start || 0);
      });

      if (!ranges.length) {
        const grid = document.createElement('div');
        grid.className = 'cells-grid';
        cells.forEach(c => grid.appendChild(createCellCard(c)));
        container.appendChild(grid);
        return;
      }

      const used = new Set();
      ranges.forEach(r => {
        const groupCells = [];
        cells.forEach(c => {
          if (used.has(c.name)) return;
          const num = parseInt((c.name || '').replace(/\D+/g, ''), 10) || 0;
          if (num >= r.start && num <= r.end) {
            used.add(c.name);
            groupCells.push(c);
          }
        });
        if (!groupCells.length) return;

        const groupId = 'grp_' + String(r.prefix || 'KGT').replace(/\W/g, '') + '_' + r.start + '_' + r.end;
        const isFloor = (r.start === 1 && r.end <= 20) || (r.name && r.name.toLowerCase().includes('пол'));
        const isCol = collapsedGroups.has(groupId);
        const freeN = groupCells.filter(c => c.status === 'free').length;
        const tag = groupCells[0].name + (groupCells.length > 1 ? '..' + groupCells[groupCells.length - 1].name : '');

        const box = document.createElement('div');
        box.className = 'cell-group' + (isFloor ? ' floor-group' : '');
        box.innerHTML =
          '<div class="cell-group-header' + (isCol ? ' collapsed' : '') + '" id="header_' + groupId + '" onclick="toggleGroup(\'' + groupId + '\')">' +
            '<div class="cell-group-title">' +
              '<span id="arrow_' + groupId + '">' + (isCol ? '▶' : '▼') + '</span>' +
              '<span>' + escapeHtml(r.name) + '</span>' +
              '<span class="cell-group-range-tag">' + escapeHtml(tag) + '</span>' +
            '</div>' +
            '<div class="cell-group-right">Свободно: <b>' + freeN + '</b> из ' + groupCells.length + '</div>' +
          '</div>' +
          '<div class="cell-group-content" id="content_' + groupId + '" style="' + (isCol ? 'display:none;' : '') + '">' +
            '<div class="cells-grid"></div>' +
          '</div>';
        const grid = box.querySelector('.cells-grid');
        groupCells.forEach(c => grid.appendChild(createCellCard(c)));
        container.appendChild(box);
      });

      const rest = cells.filter(c => !used.has(c.name));
      if (rest.length) {
        const box = document.createElement('div');
        box.className = 'cell-group';
        box.innerHTML =
          '<div class="cell-group-header"><div class="cell-group-title"><span>Прочие ячейки</span></div>' +
          '<div class="cell-group-right">Всего: ' + rest.length + '</div></div>' +
          '<div class="cell-group-content"><div class="cells-grid"></div></div>';
        const grid = box.querySelector('.cells-grid');
        rest.forEach(c => grid.appendChild(createCellCard(c)));
        container.appendChild(box);
      }
    }

    function openCellModal(cell) {
      const modal = document.getElementById('cellModal');
      const title = document.getElementById('cellModalTitle');
      const body = document.getElementById('cellModalBody');
      const btn = document.getElementById('cellModalActionBtn');
      const isFree = cell.status === 'free';

      title.textContent = 'Ячейка ' + cell.name;
      if (isFree) {
        body.innerHTML =
          '<div style="font-size:13px; color:var(--muted); margin-bottom:8px;">Сейчас свободна. Укажите штрихкод для ручного занятия:</div>' +
          '<input id="modalBarcodeInput" class="input" placeholder="Например, MANUAL-12345">';
        btn.textContent = 'Занять ячейку';
        btn.className = 'btn btn-primary btn-sm';
        btn.onclick = async () => {
          const bc = (document.getElementById('modalBarcodeInput').value || '').trim() || 'MANUAL';
          const res = await fetch('/api/v1/cells/occupy', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name: cell.name, barcode: bc })
          });
          if (res.ok) showToast('✅ Ячейка ' + cell.name + ' занята', 'ok');
          else showToast('❌ Ошибка занятия ячейки', 'err');
          closeCellModal();
          lastCellsSig = '';
          loadStatus();
        };
      } else {
        body.innerHTML =
          '<div style="font-size:13px; color:#cbd5e1;">Статус: <strong style="color:#fca5a5;">Занята</strong></div>' +
          '<div style="font-size:12.5px; color:var(--muted); margin-top:6px;">Штрихкод: <code>' + escapeHtml(cell.item_barcode || '—') + '</code></div>';
        btn.textContent = 'Освободить ячейку';
        btn.className = 'btn btn-danger btn-sm';
        btn.onclick = async () => {
          const res = await fetch('/api/v1/cells/free', {
            method: 'POST', headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ name: cell.name, reason: 'Ручное освобождение в Ozon Cell' })
          });
          if (res.ok) showToast('✅ Ячейка ' + cell.name + ' освобождена', 'ok');
          else showToast('❌ Ошибка освобождения', 'err');
          closeCellModal();
          lastCellsSig = '';
          loadStatus();
        };
      }
      modal.classList.add('open');
    }

    function closeCellModal() {
      document.getElementById('cellModal').classList.remove('open');
    }

    async function syncOzon() {
      const btn = document.getElementById('btnSyncOzon');
      btn.disabled = true;
      btn.textContent = '⏳ Синхронизация...';
      try {
        const res = await fetch('/api/v1/sync', { method: 'POST' });
        const data = await res.json();
        if (res.ok) showToast('✅ ' + (data.message || 'Синхронизация выполнена'), 'ok');
        else showToast('❌ ' + (data.error || 'Сбой синхронизации'), 'err');
      } catch (e) {
        showToast('❌ Ошибка сети: ' + e.message, 'err');
      } finally {
        btn.disabled = false;
        btn.textContent = '🔄 Синхронизировать с Ozon';
        lastCellsSig = '';
        loadStatus();
      }
    }

    async function testPrint() {
      try {
        const res = await fetch('/api/v1/test-print', { method: 'POST' });
        const data = await res.json();
        if (res.ok) showToast('🖨️ ' + data.message, 'ok');
        else showToast('❌ ' + (data.error || 'Ошибка печати'), 'err');
      } catch (e) {
        showToast('❌ ' + e.message, 'err');
      }
    }

    async function simulateScan() {
      const input = document.getElementById('simBarcodeInput');
      const bc = input.value.trim();
      if (!bc) { showToast('Введите штрихкод или триггер', 'err'); return; }
      try {
        const res = await fetch('/api/v1/scan-simulate', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ barcode: bc })
        });
        const data = await res.json();
        if (res.ok) {
          showToast('Скан «' + bc + '» → ' + data.state + (data.intercepted ? ' (перехвачено)' : ''), 'ok');
          input.value = '';
          loadStatus();
        } else showToast('❌ Ошибка симуляции', 'err');
      } catch (e) { showToast('❌ ' + e.message, 'err'); }
    }

    async function onQuickLabelFormatChange() {
      const sel = document.getElementById('quickLabelFormat');
      if (sel.value === 'custom') { switchTab('settings'); return; }
      const parts = sel.value.split('x');
      const w = parseInt(parts[0], 10), h = parseInt(parts[1], 10);
      if (!w || !h) return;
      try {
        const r = await fetch('/api/v1/config');
        const d = await r.json();
        if (!r.ok || !d.config) throw new Error('Не удалось прочитать настройки');
        const c = d.config;
        c.label_config = c.label_config || {};
        c.label_config.width_mm = w;
        c.label_config.height_mm = h;
        c.regular_parcels = c.regular_parcels || {};
        c.regular_parcels.width_mm = w;
        c.regular_parcels.height_mm = h;
        const sr = await fetch('/api/v1/config', {
          method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(c)
        });
        if (!sr.ok) throw new Error('Ошибка сохранения формата');
        settingsLoaded = false;
        showToast('✅ Формат этикетки: ' + w + '×' + h + ' мм', 'ok');
        await loadStatus();
        if (currentTab === 'labels') loadLargeRanges();
      } catch (e) {
        showToast('❌ ' + e.message, 'err');
        loadStatus();
      }
    }

    async function openExtensionFolder() {
      const res = await fetch('/api/v1/extension/open-folder', { method: 'POST' });
      if (res.ok) showToast('📂 Папка расширения открыта в Проводнике', 'ok');
      else showToast('❌ Не удалось открыть папку', 'err');
    }

    async function openAppDataFolder() {
      const res = await fetch('/api/v1/appdata/open-folder', { method: 'POST' });
      if (res.ok) showToast('📂 Папка данных открыта в Проводнике', 'ok');
      else showToast('❌ Не удалось открыть папку', 'err');
    }

    async function quitApp() {
      try {
        showToast('⛔ Закрытие Ozon Cell...', 'ok');
        await fetch('/api/v1/app/quit', { method: 'POST' });
      } catch (e) {
        showToast('❌ Не удалось закрыть: ' + e.message, 'err');
      }
    }

    // ---------- QR & RANGE LABELS ----------
    async function loadQRCodes() {
      try {
        const res = await fetch('/api/v1/qr/list');
        const data = await res.json();
        qrItems = data.items || [];
        renderQRCodes();
      } catch (e) { console.error(e); }
    }

    function renderQRCodes() {
      const grid = document.getElementById('qrGrid');
      grid.innerHTML = '';
      if (!qrItems.length) {
        grid.innerHTML = '<div style="color:var(--muted);">Нет настроенных диапазонов</div>';
        return;
      }
      qrItems.forEach((item, idx) => {
        const card = document.createElement('div');
        card.className = 'qr-card selected';
        card.id = 'qrCard_' + idx;
        card.innerHTML =
          '<input type="checkbox" class="qr-checkbox" id="qrCheck_' + idx + '" checked onchange="document.getElementById(\'qrCard_' + idx + '\').classList.toggle(\'selected\', this.checked)">' +
          '<div class="qr-title">' + escapeHtml(item.title || item.name) + '</div>' +
          '<div class="qr-desc">' + escapeHtml(item.description || '') + '</div>' +
          (item.image_data ? '<img class="qr-img" src="' + item.image_data + '" alt="">' : '') +
          '<span class="qr-code-text">' + escapeHtml(item.trigger_code || '') + '</span>' +
          '<button class="btn btn-sm btn-qr-single" style="width:100%;" onclick="printSingleQR(' + idx + ')">🖨️ Печать на Xprinter</button>';
        grid.appendChild(card);
      });
    }

    function toggleSelectAllQRs() {
      const cbs = document.querySelectorAll('.qr-checkbox');
      const all = Array.from(cbs).every(c => c.checked);
      cbs.forEach((c, idx) => {
        c.checked = !all;
        const card = document.getElementById('qrCard_' + idx);
        if (card) card.classList.toggle('selected', c.checked);
      });
    }

    async function printSingleQR(idx) {
      const item = qrItems[idx];
      if (!item) return;
      const res = await fetch('/api/v1/qr/print', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ranges: [item.id] })
      });
      const d = await res.json();
      showToast(res.ok ? ('✅ ' + d.message) : ('❌ ' + (d.error || 'Ошибка')), res.ok ? 'ok' : 'err');
    }

    async function printSelectedQRs() {
      const selected = qrItems.filter((_, i) => {
        const chk = document.getElementById('qrCheck_' + i);
        return chk && chk.checked;
      }).map(it => it.id);
      if (!selected.length) { showToast('Выберите хотя бы один QR-код', 'err'); return; }
      const res = await fetch('/api/v1/qr/print', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ranges: selected })
      });
      const d = await res.json();
      showToast(res.ok ? ('✅ ' + d.message) : ('❌ ' + (d.error || 'Ошибка')), res.ok ? 'ok' : 'err');
    }

    function printQRSheet() {
      document.body.classList.add('print-qr-only');
      document.body.classList.remove('print-large-ranges-only');
      qrItems.forEach((_, idx) => {
        const chk = document.getElementById('qrCheck_' + idx);
        const card = document.getElementById('qrCard_' + idx);
        if (chk && card) card.classList.toggle('unselected-for-print', !chk.checked);
      });
      window.print();
    }

    async function loadLargeRanges() {
      try {
        const res = await fetch('/api/v1/ranges/large-list');
        const data = await res.json();
        largeRangeItems = data.items || [];
        renderLargeRanges();
      } catch (e) { console.error(e); }
    }

    function renderLargeRanges() {
      const grid = document.getElementById('largeRangesGrid');
      grid.innerHTML = '';
      if (!largeRangeItems.length) {
        grid.innerHTML = '<div style="color:var(--muted);">Нет настроенных диапазонов</div>';
        return;
      }
      largeRangeItems.forEach((item, idx) => {
        const card = document.createElement('div');
        card.className = 'large-range-card selected';
        card.id = 'lrCard_' + idx;
        card.innerHTML =
          '<input type="checkbox" class="large-range-checkbox" id="lrCheck_' + idx + '" checked onchange="document.getElementById(\'lrCard_' + idx + '\').classList.toggle(\'selected\', this.checked)">' +
          '<div class="qr-title">Диапазон ' + escapeHtml(item.range_text) + '</div>' +
          '<div class="qr-desc">' + escapeHtml(currentLabelSizeText) + ' мм • без QR</div>' +
          '<img class="range-label-img" src="' + item.image_data + '" alt="">' +
          '<button class="btn btn-sm btn-qr-single" style="width:100%;" onclick="printSingleLargeRange(' + idx + ')">🖨️ Печать на Xprinter</button>';
        grid.appendChild(card);
      });
    }

    function toggleSelectAllLargeRanges() {
      const cbs = document.querySelectorAll('.large-range-checkbox');
      const all = Array.from(cbs).every(c => c.checked);
      cbs.forEach((c, idx) => {
        c.checked = !all;
        const card = document.getElementById('lrCard_' + idx);
        if (card) card.classList.toggle('selected', c.checked);
      });
    }

    async function printRangesLargeAll() {
      const res = await fetch('/api/v1/ranges/print-large', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ all: true })
      });
      const d = await res.json();
      showToast(res.ok ? ('✅ ' + d.message) : ('❌ ' + (d.error || 'Ошибка')), res.ok ? 'ok' : 'err');
    }

    async function printSingleLargeRange(idx) {
      const item = largeRangeItems[idx];
      if (!item) return;
      const res = await fetch('/api/v1/ranges/print-large', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ranges: [item.id] })
      });
      const d = await res.json();
      showToast(res.ok ? ('✅ ' + d.message) : ('❌ ' + (d.error || 'Ошибка')), res.ok ? 'ok' : 'err');
    }

    async function printSelectedLargeRanges() {
      const selected = largeRangeItems.filter((_, i) => {
        const chk = document.getElementById('lrCheck_' + i);
        return chk && chk.checked;
      }).map(it => it.id);
      if (!selected.length) { showToast('Выберите хотя бы один диапазон', 'err'); return; }
      const res = await fetch('/api/v1/ranges/print-large', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ranges: selected })
      });
      const d = await res.json();
      showToast(res.ok ? ('✅ ' + d.message) : ('❌ ' + (d.error || 'Ошибка')), res.ok ? 'ok' : 'err');
    }

    function printLargeRangesSheet() {
      document.body.classList.add('print-large-ranges-only');
      document.body.classList.remove('print-qr-only');
      largeRangeItems.forEach((_, idx) => {
        const chk = document.getElementById('lrCheck_' + idx);
        const card = document.getElementById('lrCard_' + idx);
        if (chk && card) card.classList.toggle('unselected-for-print', !chk.checked);
      });
      window.print();
    }

    // ---------- SETTINGS ----------
    async function refreshPrinters(selectedName) {
      try {
        const res = await fetch('/api/v1/printers');
        const data = await res.json();
        const sel = document.getElementById('cfgPrinterSelect');
        sel.innerHTML = '';
        const list = data.printers || [];
        let matched = false;
        list.forEach(p => {
          const opt = document.createElement('option');
          opt.value = p.name;
          opt.textContent = p.name + (p.port ? ' [' + p.port + ']' : '') + (p.status ? ' (' + p.status + ')' : '');
          if (selectedName && p.name === selectedName) { opt.selected = true; matched = true; }
          sel.appendChild(opt);
        });
        if (!matched && selectedName) {
          const opt = document.createElement('option');
          opt.value = selectedName;
          opt.textContent = selectedName + ' (текущий)';
          opt.selected = true;
          sel.appendChild(opt);
        }
      } catch (e) { console.error(e); }
    }

    function onPrinterSelectChange() {
      const sel = document.getElementById('cfgPrinterSelect');
      if (sel.value) document.getElementById('cfgPrinterName').value = sel.value;
    }

    function updateSettingsPresetSelect() {
      const w = parseInt(document.getElementById('cfgLabelWidth').value, 10);
      const h = parseInt(document.getElementById('cfgLabelHeight').value, 10);
      const sel = document.getElementById('cfgLabelPreset');
      if (w === 40 && h === 30) sel.value = '40x30';
      else if (w === 58 && h === 40) sel.value = '58x40';
      else sel.value = 'custom';
    }

    function onSettingsPresetChange() {
      const v = document.getElementById('cfgLabelPreset').value;
      if (v === '40x30') {
        document.getElementById('cfgLabelWidth').value = 40;
        document.getElementById('cfgLabelHeight').value = 30;
      } else if (v === '58x40') {
        document.getElementById('cfgLabelWidth').value = 58;
        document.getElementById('cfgLabelHeight').value = 40;
      }
      syncRegularSizeFromKGT();
    }

    function onManualLabelSizeInput() {
      updateSettingsPresetSelect();
      syncRegularSizeFromKGT();
    }

    function syncRegularSizeFromKGT() {
      const synced = document.getElementById('cfgRegSyncSize').checked;
      const grid = document.getElementById('regSizeGrid');
      if (synced) {
        document.getElementById('cfgRegWidth').value = document.getElementById('cfgLabelWidth').value;
        document.getElementById('cfgRegHeight').value = document.getElementById('cfgLabelHeight').value;
        document.getElementById('cfgRegGap').value = document.getElementById('cfgLabelGap').value;
        grid.style.opacity = '0.45';
        grid.style.pointerEvents = 'none';
      } else {
        grid.style.opacity = '1';
        grid.style.pointerEvents = 'auto';
      }
    }

    async function loadSettingsForm() {
      const msg = document.getElementById('settingsMsg');
      msg.textContent = '';
      try {
        const res = await fetch('/api/v1/config');
        const data = await res.json();
        if (!res.ok || !data.config) throw new Error(data.error || 'Не удалось загрузить настройки');
        const c = data.config;
        await refreshPrinters(c.printer_name || '');
        document.getElementById('cfgPrinterName').value = c.printer_name || '';
        document.getElementById('cfgPrinterMode').value = c.printer_mode || 'winspool';

        const lc = c.label_config || {};
        document.getElementById('cfgLabelWidth').value = lc.width_mm || 40;
        document.getElementById('cfgLabelHeight').value = lc.height_mm || 30;
        document.getElementById('cfgLabelGap').value = lc.gap_mm || 2;
        document.getElementById('cfgLabelDirection').value = String(lc.direction == null ? 1 : lc.direction);
        document.getElementById('cfgLabelCodepage').value = lc.codepage || 'UTF-8';
        updateSettingsPresetSelect();

        const rc = c.regular_parcels || {};
        document.getElementById('cfgRegEnabled').checked = !!rc.enabled;
        document.getElementById('cfgRegAutoPrint').checked = !!rc.auto_print;
        document.getElementById('cfgRegVoice').checked = !!rc.voice_enabled;
        document.getElementById('cfgRegWidth').value = rc.width_mm || lc.width_mm || 40;
        document.getElementById('cfgRegHeight').value = rc.height_mm || lc.height_mm || 30;
        document.getElementById('cfgRegGap').value = rc.gap_mm || lc.gap_mm || 2;
        document.getElementById('cfgRegSyncSize').checked = (rc.width_mm === lc.width_mm && rc.height_mm === lc.height_mm);
        syncRegularSizeFromKGT();

        document.getElementById('cfgContinuousScan').checked = !!c.continuous_scan;
        document.getElementById('cfgSoundEnabled').checked = !!c.sound_enabled;
        document.getElementById('cfgVoiceEnabled').checked = !!c.voice_enabled;
        document.getElementById('cfgTimeoutSec').value = c.inactivity_timeout_seconds || 30;
        document.getElementById('cfgVoiceRate').value = c.voice_rate || 5;
        document.getElementById('cfgServerPort').value = c.server_port || 8080;
        loadedExitTriggerCodes = Array.isArray(c.exit_trigger_codes) ? c.exit_trigger_codes.slice() : [];
        loadedSkippedVersion = c.skipped_version || '';
        document.getElementById('cfgAutoCheckUpdates').checked = (c.auto_check_updates !== false);
        document.getElementById('cfgOzonURL').value = c.ozon_base_url || 'https://turbo-pvz.ozon.ru';

        editorRanges = (c.cell_ranges || []).map(r => ({
          name: r.name || '',
          prefix: r.prefix || 'КГТ-',
          start: r.start || 1,
          end: r.end || 1,
          origStart: r.start || 1,
          origEnd: r.end || 1,
          trigger_codes: Array.isArray(r.trigger_codes) ? r.trigger_codes.slice() : []
        }));
        renderRangesEditor();
        settingsLoaded = true;
      } catch (e) {
        msg.textContent = '❌ ' + e.message;
        msg.className = 'settings-msg err';
      }
    }

    function autoBuildTriggerCodes(start, end) {
      return [
        'KGT_' + start + '_' + end,
        'TRIGGER_KGT_' + start + '_' + end,
        'КГТ_' + start + '_' + end
      ];
    }

    function syncRangesFromDOM() {
      editorRanges = Array.from(document.querySelectorAll('.range-row')).map((row, idx) => {
        const prev = editorRanges[idx] || {};
        const start = parseInt(row.querySelector('.r-start').value, 10) || 1;
        const end = parseInt(row.querySelector('.r-end').value, 10) || 1;
        const changed = (start !== prev.origStart || end !== prev.origEnd);
        const triggers = (!changed && Array.isArray(prev.trigger_codes) && prev.trigger_codes.length)
          ? prev.trigger_codes.slice()
          : autoBuildTriggerCodes(start, end);
        return {
          name: row.querySelector('.r-name').value,
          prefix: row.querySelector('.r-prefix').value,
          start: start,
          end: end,
          origStart: prev.origStart,
          origEnd: prev.origEnd,
          trigger_codes: triggers
        };
      });
    }

    function renderRangesEditor() {
      const list = document.getElementById('rangesEditorList');
      list.innerHTML = '';
      editorRanges.forEach((r, idx) => {
        const div = document.createElement('div');
        div.className = 'range-row';
        div.innerHTML =
          '<div class="form-field"><label>Название зоны</label><input class="input r-name" value="' + escapeHtml(r.name) + '"></div>' +
          '<div class="form-field"><label>Префикс</label><input class="input r-prefix" value="' + escapeHtml(r.prefix) + '"></div>' +
          '<div class="form-field"><label>От</label><input class="input r-start" type="number" min="1" value="' + escapeHtml(r.start) + '"></div>' +
          '<div class="form-field"><label>До</label><input class="input r-end" type="number" min="1" value="' + escapeHtml(r.end) + '"></div>' +
          '<div style="display:flex; gap:6px;">' +
            '<button type="button" class="btn btn-sm btn-danger" title="Удалить диапазон" onclick="removeRangeRow(' + idx + ')">🗑 Удалить</button>' +
          '</div>';
        list.appendChild(div);
      });
    }

    function addRangeRow() {
      syncRangesFromDOM();
      const nextStart = editorRanges.length ? Math.max(...editorRanges.map(r => r.end || 0)) + 1 : 1;
      const nextEnd = nextStart + 19;
      editorRanges.push({
        name: 'Зона ' + (editorRanges.length + 1),
        prefix: 'КГТ-', start: nextStart, end: nextEnd,
        origStart: nextStart, origEnd: nextEnd,
        trigger_codes: autoBuildTriggerCodes(nextStart, nextEnd)
      });
      renderRangesEditor();
    }

    function removeRangeRow(idx) {
      syncRangesFromDOM();
      editorRanges.splice(idx, 1);
      renderRangesEditor();
    }

    async function saveSettings(andTestPrint) {
      syncRangesFromDOM();
      const msg = document.getElementById('settingsMsg');
      const btn = document.getElementById('btnSaveSettings');
      msg.textContent = '⏳ Сохранение...';
      msg.className = 'settings-msg';
      btn.disabled = true;

      const labelW = parseInt(document.getElementById('cfgLabelWidth').value, 10) || 40;
      const labelH = parseInt(document.getElementById('cfgLabelHeight').value, 10) || 30;
      const labelGap = parseInt(document.getElementById('cfgLabelGap').value, 10) || 2;
      const labelDir = parseInt(document.getElementById('cfgLabelDirection').value, 10);
      const labelCp = document.getElementById('cfgLabelCodepage').value || 'UTF-8';
      const synced = document.getElementById('cfgRegSyncSize').checked;

      const payload = {
        server_port: parseInt(document.getElementById('cfgServerPort').value, 10) || 8080,
        printer_name: document.getElementById('cfgPrinterName').value.trim(),
        printer_mode: document.getElementById('cfgPrinterMode').value,
        cell_ranges: editorRanges.map(r => {
          const st = parseInt(r.start, 10) || 1;
          const en = parseInt(r.end, 10) || 1;
          const triggers = (Array.isArray(r.trigger_codes) && r.trigger_codes.length)
            ? r.trigger_codes
            : autoBuildTriggerCodes(st, en);
          return {
            name: r.name.trim(),
            prefix: r.prefix.trim() || 'КГТ-',
            start: st,
            end: en,
            trigger_codes: triggers
          };
        }),
        exit_trigger_codes: loadedExitTriggerCodes.length ? loadedExitTriggerCodes : ['EXIT_KGT_MODE', 'KGT_EXIT'],
        inactivity_timeout_seconds: parseInt(document.getElementById('cfgTimeoutSec').value, 10) || 0,
        continuous_scan: document.getElementById('cfgContinuousScan').checked,
        sound_enabled: document.getElementById('cfgSoundEnabled').checked,
        voice_enabled: document.getElementById('cfgVoiceEnabled').checked,
        voice_rate: parseInt(document.getElementById('cfgVoiceRate').value, 10) || 5,
        ozon_base_url: document.getElementById('cfgOzonURL').value.trim() || 'https://turbo-pvz.ozon.ru',
        auto_check_updates: document.getElementById('cfgAutoCheckUpdates').checked,
        skipped_version: loadedSkippedVersion,
        label_config: {
          width_mm: labelW, height_mm: labelH, gap_mm: labelGap,
          direction: isNaN(labelDir) ? 1 : labelDir, codepage: labelCp
        },
        regular_parcels: {
          enabled: document.getElementById('cfgRegEnabled').checked,
          auto_print: document.getElementById('cfgRegAutoPrint').checked,
          voice_enabled: document.getElementById('cfgRegVoice').checked,
          width_mm: synced ? labelW : (parseInt(document.getElementById('cfgRegWidth').value, 10) || labelW),
          height_mm: synced ? labelH : (parseInt(document.getElementById('cfgRegHeight').value, 10) || labelH),
          gap_mm: synced ? labelGap : (parseInt(document.getElementById('cfgRegGap').value, 10) || labelGap),
          direction: isNaN(labelDir) ? 1 : labelDir,
          codepage: labelCp
        }
      };

      try {
        const res = await fetch('/api/v1/config', {
          method: 'PUT', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload)
        });
        const data = await res.json();
        if (!res.ok) throw new Error(data.error || 'Ошибка сохранения');
        msg.textContent = '✅ ' + data.message;
        msg.className = 'settings-msg ok';
        showToast('✅ ' + data.message, 'ok');
        lastCellsSig = '';
        await loadSettingsForm();
        await loadStatus();
        if (andTestPrint) await testPrint();
      } catch (e) {
        msg.textContent = '❌ ' + e.message;
        msg.className = 'settings-msg err';
        showToast('❌ ' + e.message, 'err');
      } finally {
        btn.disabled = false;
      }
    }

    // ---------- AUTO-UPDATE UI ----------
    function formatBytes(bytes) {
      const n = Number(bytes) || 0;
      if (n <= 0) return '—';
      if (n < 1024) return n + ' Б';
      if (n < 1024 * 1024) return (n / 1024).toFixed(0) + ' КБ';
      return (n / (1024 * 1024)).toFixed(1) + ' МБ';
    }

    function formatShortDate(iso) {
      if (!iso) return '—';
      const d = new Date(iso);
      if (isNaN(d.getTime())) return String(iso);
      return d.toLocaleDateString('ru-RU');
    }

    function formatReleaseNotes(text) {
      const raw = String(text || '').trim();
      if (!raw) {
        return '<p style="color:var(--muted);">Список изменений для этого релиза не указан.</p>';
      }
      const lines = raw.split(/\r?\n/);
      let html = '';
      let inList = false;
      for (let i = 0; i < lines.length; i++) {
        const line = lines[i].trim();
        if (!line) {
          if (inList) { html += '</ul>'; inList = false; }
          continue;
        }
        if (/^#{1,4}\s+/.test(line)) {
          if (inList) { html += '</ul>'; inList = false; }
          html += '<h4>' + escapeHtml(line.replace(/^#{1,4}\s+/, '')) + '</h4>';
        } else if (/^[-*•]\s+/.test(line)) {
          if (!inList) { html += '<ul>'; inList = true; }
          html += '<li>' + escapeHtml(line.replace(/^[-*•]\s+/, '')) + '</li>';
        } else {
          if (inList) { html += '</ul>'; inList = false; }
          html += '<p>' + escapeHtml(line) + '</p>';
        }
      }
      if (inList) html += '</ul>';
      return html;
    }

    function isUpdateActivePhase(state) {
      return state === 'checking' || state === 'downloading' || state === 'verifying' || state === 'installing' || state === 'restarting';
    }

    function isUpdateBusyInstalling(state) {
      return state === 'downloading' || state === 'verifying' || state === 'installing' || state === 'restarting';
    }

    function scheduleUpdatePolling(state) {
      const active = isUpdateActivePhase(state);
      if (active && !updatePollTimer) {
        updatePollTimer = setInterval(pollUpdateStatusFast, 350);
      } else if (!active && updatePollTimer) {
        clearInterval(updatePollTimer);
        updatePollTimer = null;
      }
    }

    async function pollUpdateStatusFast() {
      try {
        const res = await fetch('/api/v1/update/status');
        if (!res.ok) return;
        const u = await res.json();
        renderUpdateUI(u, (lastStatus && lastStatus.extension_updated) || 0);
      } catch (e) {
        // Во время перезапуска старый сервер на пару секунд закрывается — это ожидаемо
      }
    }

    function renderUpdateUI(u, extUpdated) {
      if (!u) return;
      lastUpdateState = u;

      const curVer = u.current_version || 'dev';
      const latestVer = u.latest_version || '';
      const hasUpdate = !!u.update_available && !!latestVer;
      const busy = isUpdateBusyInstalling(u.state);
      const isDismissed = dismissedUpdateVersion && dismissedUpdateVersion === latestVer && Date.now() < bannerSnoozeUntil;

      // Sidebar, Header & Settings version labels
      const sidebarVer = document.getElementById('sidebarVersion');
      if (sidebarVer) sidebarVer.textContent = 'Версия: ' + curVer;

      const headerVer = document.getElementById('topbarVersionPill');
      if (headerVer) {
        headerVer.textContent = curVer;
        headerVer.title = 'Текущая версия: ' + curVer + (u.last_checked_at ? (' • проверено: ' + u.last_checked_at) : '') + ' (нажмите для обновлений)';
      }

      const settingsCur = document.getElementById('settingsCurrentVersion');
      if (settingsCur) settingsCur.textContent = curVer;

      const settingsChecked = document.getElementById('settingsLastChecked');
      if (settingsChecked) settingsChecked.textContent = u.last_checked_at || 'ещё не выполнялась';

      const settingsBadge = document.getElementById('settingsUpdateBadge');
      const settingsMsg = document.getElementById('settingsUpdateMsg');
      const btnSettingsInstall = document.getElementById('btnSettingsInstallUpdate');
      const btnClearSkip = document.getElementById('btnClearSkippedUpdate');
      const btnCheck = document.getElementById('btnCheckUpdates');
      const btnModalCheck = document.getElementById('btnModalCheckUpdates');

      if (btnCheck) {
        btnCheck.disabled = (u.state === 'checking' || busy);
        btnCheck.textContent = (u.state === 'checking') ? '⏳ Проверка...' : '🔍 Проверить обновления';
      }
      if (btnModalCheck) {
        btnModalCheck.style.display = busy ? 'none' : '';
        btnModalCheck.disabled = (u.state === 'checking' || busy);
        btnModalCheck.textContent = (u.state === 'checking') ? '⏳ Проверка...' : '🔍 Проверить';
      }

      if (settingsBadge) {
        settingsBadge.className = 'pill';
        if (hasUpdate) {
          settingsBadge.className = 'pill update';
          settingsBadge.textContent = 'Доступна ' + latestVer;
        } else if (u.state === 'up_to_date') {
          settingsBadge.className = 'pill ok';
          settingsBadge.textContent = u.is_dev_build ? ('Dev • релиз ' + latestVer) : 'Актуальная';
        } else if (u.state === 'error') {
          settingsBadge.className = 'pill err';
          settingsBadge.textContent = 'Ошибка проверки';
        } else {
          settingsBadge.textContent = 'Версия: ' + curVer;
        }
      }

      if (settingsMsg) {
        settingsMsg.style.color = 'var(--muted)';
        if (u.state === 'checking') {
          settingsMsg.textContent = '⏳ Проверяем наличие новых релизов на GitHub...';
        } else if (u.state === 'error' && u.error) {
          settingsMsg.style.color = '#fca5a5';
          settingsMsg.textContent = '❌ ' + u.error;
        } else if (hasUpdate && u.is_skipped) {
          settingsMsg.style.color = '#fcd34d';
          settingsMsg.textContent = 'Доступна версия ' + latestVer + ' (ранее пропущена). Вы можете установить её в любой момент.';
        } else if (hasUpdate) {
          settingsMsg.style.color = '#86efac';
          settingsMsg.textContent = '✨ Доступна новая версия ' + latestVer + (u.asset_size ? ' (' + formatBytes(u.asset_size) + ')' : '') + '.';
        } else if (u.state === 'up_to_date') {
          if (u.is_dev_build) {
            settingsMsg.textContent = 'Сборка разработки (dev). Последний опубликованный релиз: ' + (latestVer || '—') + '.';
          } else {
            settingsMsg.style.color = '#86efac';
            settingsMsg.textContent = '✅ У вас установлена последняя версия Ozon Cell.';
          }
        } else {
          settingsMsg.textContent = '';
        }
      }

      if (btnSettingsInstall) {
        btnSettingsInstall.style.display = hasUpdate ? '' : 'none';
        if (hasUpdate) btnSettingsInstall.textContent = '⬇️ Обновить до ' + latestVer;
      }

      if (btnClearSkip) {
        btnClearSkip.style.display = u.skipped_version ? '' : 'none';
        if (u.skipped_version) btnClearSkip.textContent = 'Вернуть напоминание (' + u.skipped_version + ')';
      }

      if (u.skipped_version !== undefined) {
        loadedSkippedVersion = u.skipped_version || '';
      }

      // Topbar pill & workspace banner
      const topPill = document.getElementById('topUpdatePill');
      const banner = document.getElementById('updateBanner');
      const bannerTitle = document.getElementById('updateBannerTitle');
      const bannerDesc = document.getElementById('updateBannerDesc');
      const bannerInstall = document.getElementById('btnBannerInstall');

      if (topPill) {
        const checkedHint = u.last_checked_at ? (' • проверено: ' + u.last_checked_at) : '';
        if (busy) {
          topPill.className = 'pill update';
          if (u.state === 'downloading') {
            topPill.textContent = '⬇️ Обновление ' + (u.progress_percent || 0) + '%';
          } else if (u.state === 'verifying') {
            topPill.textContent = '🔒 Проверка файла...';
          } else if (u.state === 'installing') {
            topPill.textContent = '📦 Установка...';
          } else {
            topPill.textContent = '🚀 Перезапуск...';
          }
          topPill.title = 'Выполняется обновление до ' + (latestVer || 'новой версии');
        } else if (u.state === 'checking') {
          topPill.className = 'pill checking';
          topPill.textContent = '⏳ Проверка обн...';
          topPill.title = 'Проверяем наличие новой версии на GitHub Releases...';
        } else if (hasUpdate && !u.is_skipped) {
          topPill.className = 'pill update';
          topPill.textContent = '✨ Есть обновление ' + latestVer;
          topPill.title = 'Доступна версия ' + latestVer + ' (у вас ' + curVer + ')' + checkedHint + ' — нажмите, чтобы обновиться';
        } else if (hasUpdate && u.is_skipped) {
          topPill.className = 'pill warn';
          topPill.textContent = '⏭ Доступна ' + latestVer;
          topPill.title = 'Вы пропустили версию ' + latestVer + checkedHint + ' — нажмите, чтобы открыть';
        } else if (u.state === 'up_to_date') {
          if (u.is_dev_build) {
            topPill.className = 'pill muted';
            topPill.textContent = '🛠 Dev' + (latestVer ? (' • релиз ' + latestVer) : '');
            topPill.title = 'Локальная сборка разработки' + (latestVer ? ('. Последний релиз: ' + latestVer) : '') + checkedHint;
          } else {
            topPill.className = 'pill ok';
            topPill.textContent = '✓ Актуально';
            topPill.title = 'Обновлений нет — установлена последняя версия ' + curVer + checkedHint;
          }
        } else if (u.state === 'error') {
          topPill.className = 'pill err';
          topPill.textContent = '⚠️ Ошибка обн.';
          topPill.title = (u.error || 'Не удалось проверить обновления') + checkedHint + ' — нажмите, чтобы повторить';
        } else {
          topPill.className = 'pill muted';
          topPill.textContent = u.is_dev_build ? '🛠 Dev' : '🔄 Обновления';
          topPill.title = u.is_dev_build ? 'Сборка разработки — нажмите, чтобы проверить последний релиз' : 'Нажмите, чтобы проверить наличие обновлений';
        }
      }

      if (banner) {
        const showBanner = hasUpdate && !u.is_skipped && !isDismissed;
        banner.style.display = showBanner ? 'flex' : 'none';
        if (showBanner) {
          bannerTitle.textContent = '✨ Доступна новая версия Ozon Cell ' + latestVer;
          const sizePart = u.asset_size ? (' • ' + formatBytes(u.asset_size)) : '';
          bannerDesc.textContent = 'У вас ' + curVer + ' → новая ' + latestVer + sizePart + '. Настройки, база и расширение сохранятся.';
          if (bannerInstall) {
            bannerInstall.disabled = busy || !u.can_self_update;
            bannerInstall.style.display = u.can_self_update ? '' : 'none';
            bannerInstall.textContent = busy ? '⏳ Установка...' : '⬇️ Обновить сейчас';
          }
        }
      }

      // Modal elements
      const modalTitle = document.getElementById('updateModalTitle');
      if (modalTitle) {
        modalTitle.textContent = hasUpdate ? ('✨ Обновление до ' + latestVer) : '🔄 Обновление Ozon Cell';
      }
      const elCur = document.getElementById('updMetaCurrent');
      const elLat = document.getElementById('updMetaLatest');
      const elSize = document.getElementById('updMetaSize');
      const elDate = document.getElementById('updMetaDate');
      if (elCur) elCur.textContent = curVer;
      if (elLat) elLat.textContent = latestVer || '—';
      if (elSize) elSize.textContent = formatBytes(u.asset_size);
      if (elDate) elDate.textContent = formatShortDate(u.published_at);

      const notesEl = document.getElementById('updateNotes');
      if (notesEl) notesEl.innerHTML = formatReleaseNotes(u.release_notes);

      const progWrap = document.getElementById('updateProgressWrap');
      const progLabel = document.getElementById('updateProgressLabel');
      const progNums = document.getElementById('updateProgressNumbers');
      const progBar = document.getElementById('updateProgressBar');

      if (progWrap && progLabel && progNums && progBar) {
        if (busy) {
          progWrap.style.display = '';
          if (u.state === 'downloading') {
            const pct = Math.max(0, Math.min(100, u.progress_percent || 0));
            progLabel.textContent = '⬇️ Скачивание обновления...';
            progNums.textContent = pct + '%' + (u.total_bytes ? (' • ' + formatBytes(u.downloaded_bytes) + ' / ' + formatBytes(u.total_bytes)) : '');
            progBar.style.width = pct + '%';
          } else if (u.state === 'verifying') {
            progLabel.textContent = '🔒 Проверка целостности (PE + SHA-256)...';
            progNums.textContent = '100%';
            progBar.style.width = '100%';
          } else if (u.state === 'installing') {
            progLabel.textContent = '📦 Замена файла программы...';
            progNums.textContent = '100%';
            progBar.style.width = '100%';
          } else if (u.state === 'restarting') {
            progLabel.textContent = '🚀 Перезапуск Ozon Cell... окно закроется и откроется заново';
            progNums.textContent = 'Готово';
            progBar.style.width = '100%';
          }
        } else {
          progWrap.style.display = 'none';
          progBar.style.width = '0%';
        }
      }

      const errBox = document.getElementById('updateErrorBox');
      if (errBox) {
        if (u.state === 'error' && u.error) {
          errBox.style.display = '';
          errBox.textContent = '❌ ' + u.error;
        } else {
          errBox.style.display = 'none';
          errBox.textContent = '';
        }
      }

      const selfWarn = document.getElementById('updateSelfWarn');
      if (selfWarn) {
        if (hasUpdate && !u.can_self_update && u.self_update_reason) {
          selfWarn.style.color = '#fcd34d';
          selfWarn.textContent = '⚠️ ' + u.self_update_reason;
        } else {
          selfWarn.style.color = 'var(--muted)';
          selfWarn.innerHTML = '💾 Программа не обновляется без вашего согласия. После нажатия кнопки настройки, база и расширение в <code>%APPDATA%\\OzonCell\\</code> сохранятся.';
        }
      }

      const btnInstall = document.getElementById('btnInstallUpdate');
      const btnSkip = document.getElementById('btnSkipUpdate');
      const btnClose = document.getElementById('btnCloseUpdateModal');
      const btnCloseTop = document.getElementById('btnCloseUpdateModalTop');
      if (btnInstall) {
        btnInstall.style.display = (hasUpdate && u.can_self_update) ? '' : 'none';
        btnInstall.disabled = busy;
        btnInstall.textContent = busy ? '⏳ Установка...' : '⬇️ Скачать и установить';
      }
      if (btnSkip) {
        btnSkip.style.display = (hasUpdate && !busy && !u.is_skipped) ? '' : 'none';
      }
      if (btnClose) {
        btnClose.disabled = busy;
        btnClose.textContent = hasUpdate ? 'Позже' : 'Закрыть';
      }
      if (btnCloseTop) btnCloseTop.disabled = busy;

      // Однократное поздравление после успешного обновления
      if (!justUpdatedToastShown && u.just_updated_from) {
        justUpdatedToastShown = true;
        showToast('🎉 Ozon Cell успешно обновлён: ' + u.just_updated_from + ' → ' + curVer, 'ok');
        if (extUpdated > 0) {
          setTimeout(() => {
            showToast('🧩 Расширение браузера обновлено — нажмите ↻ на карточке в chrome://extensions/', 'ok');
          }, 1200);
        }
      }

      // Настойчивое предложение обновиться: автоматически открываем окно обновления
      // один раз за запуск на версию (не перебивая приёмку КГТ и открытую модалку ячейки).
      // Установка запускается ТОЛЬКО по нажатию кнопки пользователем.
      if (hasUpdate && !u.is_skipped && !busy && autoPromptedVersion !== latestVer) {
        const isWaitingKGT = lastStatus && lastStatus.state === 'WAITING_KGT';
        const cellModalEl = document.getElementById('cellModal');
        const cellModalOpen = cellModalEl && cellModalEl.classList.contains('open');
        const updModalEl = document.getElementById('updateModal');
        if (!isWaitingKGT && !cellModalOpen && updModalEl) {
          autoPromptedVersion = latestVer;
          updModalEl.classList.add('open');
        }
      }

      scheduleUpdatePolling(u.state);
    }

    function startUpdateFromBanner() {
      const modal = document.getElementById('updateModal');
      modal.classList.add('open');
      installUpdate();
    }

    async function openUpdateModal() {
      const modal = document.getElementById('updateModal');
      modal.classList.add('open');
      try {
        const res = await fetch('/api/v1/update/status');
        if (res.ok) {
          const u = await res.json();
          renderUpdateUI(u, (lastStatus && lastStatus.extension_updated) || 0);
        }
      } catch (e) {}
    }

    function closeUpdateModal() {
      if (lastUpdateState && isUpdateBusyInstalling(lastUpdateState.state)) return;
      document.getElementById('updateModal').classList.remove('open');
      if (lastUpdateState && lastUpdateState.update_available && !lastUpdateState.is_skipped && lastUpdateState.latest_version) {
        // Не закрываем навсегда: напоминаем баннером снова через 1 час
        dismissedUpdateVersion = lastUpdateState.latest_version;
        bannerSnoozeUntil = Date.now() + 60 * 60 * 1000;
        const banner = document.getElementById('updateBanner');
        if (banner) banner.style.display = 'none';
      }
    }

    function onUpdateBackdropClick() {
      if (lastUpdateState && isUpdateBusyInstalling(lastUpdateState.state)) return;
      closeUpdateModal();
    }

    function dismissUpdateBanner() {
      if (lastUpdateState && lastUpdateState.latest_version) {
        dismissedUpdateVersion = lastUpdateState.latest_version;
        bannerSnoozeUntil = Date.now() + 60 * 60 * 1000;
      }
      const banner = document.getElementById('updateBanner');
      if (banner) banner.style.display = 'none';
      showToast('Напомним об обновлении через 1 час (бейдж всегда в шапке)', 'ok');
    }

    async function checkForUpdates() {
      const btn = document.getElementById('btnCheckUpdates');
      const btnModal = document.getElementById('btnModalCheckUpdates');
      if (btn) { btn.disabled = true; btn.textContent = '⏳ Проверка...'; }
      if (btnModal) { btnModal.disabled = true; btnModal.textContent = '⏳ Проверка...'; }
      try {
        const res = await fetch('/api/v1/update/check', { method: 'POST' });
        const u = await res.json();
        renderUpdateUI(u, (lastStatus && lastStatus.extension_updated) || 0);
        if (u.update_available) {
          dismissedUpdateVersion = '';
          bannerSnoozeUntil = 0;
          renderUpdateUI(u, (lastStatus && lastStatus.extension_updated) || 0);
          showToast('✨ Найдена новая версия ' + u.latest_version + '!', 'ok');
        } else if (u.state === 'up_to_date') {
          showToast(u.is_dev_build ? ('Режим dev • последний релиз ' + (u.latest_version || '—')) : '✅ У вас установлена последняя версия', 'ok');
        } else if (u.error) {
          showToast('❌ ' + u.error, 'err');
        }
      } catch (e) {
        showToast('❌ Ошибка проверки обновлений: ' + e.message, 'err');
      }
    }

    async function installUpdate() {
      if (!lastUpdateState || !lastUpdateState.update_available) return;
      if (!lastUpdateState.can_self_update) {
        showToast('⚠️ ' + (lastUpdateState.self_update_reason || 'Автоустановка недоступна — откройте GitHub'), 'err');
        return;
      }
      try {
        const res = await fetch('/api/v1/update/install', { method: 'POST' });
        const data = await res.json();
        if (!res.ok) {
          showToast('❌ ' + (data.error || 'Не удалось начать обновление'), 'err');
          return;
        }
        if (data.update) renderUpdateUI(data.update, (lastStatus && lastStatus.extension_updated) || 0);
        scheduleUpdatePolling('downloading');
      } catch (e) {
        showToast('❌ Ошибка запуска обновления: ' + e.message, 'err');
      }
    }

    async function skipCurrentUpdate() {
      if (!lastUpdateState || !lastUpdateState.latest_version) return;
      try {
        const res = await fetch('/api/v1/update/skip', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ version: lastUpdateState.latest_version })
        });
        const data = await res.json();
        if (res.ok && data.update) {
          renderUpdateUI(data.update, (lastStatus && lastStatus.extension_updated) || 0);
          closeUpdateModal();
          showToast('Версия ' + data.update.skipped_version + ' пропущена', 'ok');
        } else {
          showToast('❌ ' + (data.error || 'Ошибка'), 'err');
        }
      } catch (e) {
        showToast('❌ ' + e.message, 'err');
      }
    }

    async function clearSkippedUpdate() {
      try {
        const res = await fetch('/api/v1/update/skip', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ clear: true })
        });
        const data = await res.json();
        if (res.ok && data.update) {
          dismissedUpdateVersion = '';
          bannerSnoozeUntil = 0;
          autoPromptedVersion = '';
          renderUpdateUI(data.update, (lastStatus && lastStatus.extension_updated) || 0);
          showToast('Напоминание об обновлении включено', 'ok');
        }
      } catch (e) {
        showToast('❌ ' + e.message, 'err');
      }
    }

    async function openReleasePage() {
      try {
        const res = await fetch('/api/v1/update/open-release', { method: 'POST' });
        if (res.ok) showToast('🌐 Страница релиза открыта в браузере', 'ok');
        else showToast('❌ Не удалось открыть страницу релиза', 'err');
      } catch (e) {
        showToast('❌ ' + e.message, 'err');
      }
    }

    // ---------- HISTORY & LIVE LOGS ----------
    async function loadHistory() {
      try {
        const res = await fetch('/api/v1/history');
        const list = await res.json();
        const tbody = document.getElementById('historyBody');
        tbody.innerHTML = '';
        (list || []).forEach(h => {
          const tr = document.createElement('tr');
          const t = h.created_at ? new Date(h.created_at).toLocaleTimeString() : '—';
          tr.innerHTML =
            '<td>' + escapeHtml(t) + '</td>' +
            '<td><strong>' + escapeHtml(h.action || '') + '</strong></td>' +
            '<td>' + escapeHtml(h.cell_name || '—') + '</td>' +
            '<td><code>' + escapeHtml(h.item_barcode || '—') + '</code></td>' +
            '<td>' + escapeHtml(h.details || '') + '</td>';
          tbody.appendChild(tr);
        });
      } catch (e) { console.error(e); }
    }

    async function loadConsoleLogs() {
      try {
        const res = await fetch('/api/v1/logs');
        const data = await res.json();
        const box = document.getElementById('consoleBox');
        const atBottom = box.scrollHeight - box.scrollTop - box.clientHeight < 60;
        box.textContent = data.text || '(логи пусты)';
        if (atBottom) box.scrollTop = box.scrollHeight;
      } catch (e) { console.error(e); }
    }

    function copyConsoleLogs() {
      copyText('consoleBox', 'Логи агента скопированы!');
    }

    // ---------- EMBEDDED STICKER EDITOR ----------
    const ED_FONT = 'Arial, sans-serif';
    const edCanvas = document.getElementById('stickerCanvas');
    const edCtx = edCanvas.getContext('2d');
    let edW = 40, edH = 30, edDotsW = 320, edDotsH = 240;
    let edNextId = 1, edBlocks = [], edSelectedId = null;
    let edDragging = false, edDragX = 0, edDragY = 0, edSnapX = false, edSnapY = false;

    function edComputeDots(wMM, hMM) {
      let w = (wMM * 8) & ~7;
      if (w < 160) w = 160;
      let h = hMM * 8;
      if (h < 120) h = 120;
      return { w, h };
    }

    function edUpdateDims(recenterSingle) {
      edW = Math.max(20, Math.min(120, parseInt(document.getElementById('edWidthMM').value, 10) || 40));
      edH = Math.max(15, Math.min(200, parseInt(document.getElementById('edHeightMM').value, 10) || 30));
      document.getElementById('edWidthMM').value = edW;
      document.getElementById('edHeightMM').value = edH;

      const d = edComputeDots(edW, edH);
      edDotsW = d.w;
      edDotsH = d.h;
      edCanvas.width = edDotsW;
      edCanvas.height = edDotsH;

      const scale = Math.max(0.7, Math.min(620 / edDotsW, 380 / edDotsH, 1.8));
      edCanvas.style.width = Math.round(edDotsW * scale) + 'px';
      edCanvas.style.height = Math.round(edDotsH * scale) + 'px';

      document.getElementById('edMetaSize').textContent = 'Размер: ' + edW + '×' + edH + ' мм';
      document.getElementById('edMetaDots').textContent = 'Холст: ' + edDotsW + '×' + edDotsH + ' px (203 DPI)';

      const key = edW + 'x' + edH;
      const known = ['40x30', '58x40', '58x30', '58x60', '75x120'];
      document.getElementById('edFormatSelect').value = known.includes(key) ? key : 'custom';

      if (recenterSingle && edBlocks.length === 1) {
        edBlocks[0].x = Math.round(edDotsW / 2);
        edBlocks[0].y = Math.round(edDotsH / 2);
      } else {
        edBlocks.forEach(b => {
          b.x = Math.max(16, Math.min(edDotsW - 16, b.x));
          b.y = Math.max(16, Math.min(edDotsH - 16, b.y));
        });
      }
      edRender();
    }

    function edOnPresetChange() {
      const val = document.getElementById('edFormatSelect').value;
      if (val === 'custom') return;
      const p = val.split('x');
      document.getElementById('edWidthMM').value = parseInt(p[0], 10);
      document.getElementById('edHeightMM').value = parseInt(p[1], 10);
      edUpdateDims(true);
    }

    function edOnCustomSizeChange() { edUpdateDims(false); }
    function edGetSel() { return edBlocks.find(b => b.id === edSelectedId) || null; }

    function edAddBlock(text) {
      const compact = edW <= 45 || edH <= 32;
      const b = {
        id: edNextId++,
        text: text !== undefined ? text : 'Новый текст',
        x: Math.round(edDotsW / 2),
        y: Math.round(edDotsH / 2),
        fontSize: compact ? 32 : 44,
        bold: true,
        align: 'center'
      };
      edBlocks.push(b);
      edSelectedId = b.id;
      edSyncUI();
      edRender();
    }

    function edDuplicate() {
      const cur = edGetSel();
      if (!cur) return;
      const copy = { ...cur, id: edNextId++, x: Math.min(edDotsW - 20, cur.x + 16), y: Math.min(edDotsH - 20, cur.y + 22) };
      edBlocks.push(copy);
      edSelectedId = copy.id;
      edSyncUI();
      edRender();
    }

    function edDelete() {
      if (edSelectedId === null) return;
      edBlocks = edBlocks.filter(b => b.id !== edSelectedId);
      edSelectedId = edBlocks.length ? edBlocks[edBlocks.length - 1].id : null;
      edSyncUI();
      edRender();
    }

    function edClear() { edBlocks = []; edSelectedId = null; edSyncUI(); edRender(); }
    function edStepSize(d) {
      const cur = edGetSel(); if (!cur) return;
      cur.fontSize = Math.max(12, Math.min(140, cur.fontSize + d));
      edSyncUI(); edRender();
    }
    function edToggleBold() { const cur = edGetSel(); if (!cur) return; cur.bold = !cur.bold; edSyncUI(); edRender(); }
    function edSetAlign(a) { const cur = edGetSel(); if (!cur) return; cur.align = a; edSyncUI(); edRender(); }
    function edCenter(axis) {
      const cur = edGetSel(); if (!cur) return;
      if (axis === 'h') cur.x = Math.round(edDotsW / 2);
      else cur.y = Math.round(edDotsH / 2);
      edRender();
    }

    function edMeasure(b) {
      edCtx.save();
      edCtx.font = (b.bold ? 'bold ' : '') + b.fontSize + 'px ' + ED_FONT;
      const lines = (b.text || ' ').split('\n');
      const lineH = Math.round(b.fontSize * 1.18);
      let maxW = 24;
      for (const l of lines) { const w = edCtx.measureText(l || ' ').width; if (w > maxW) maxW = w; }
      edCtx.restore();
      const totalH = Math.max(lineH, lines.length * lineH);
      let left = b.x - maxW / 2;
      if (b.align === 'left') left = b.x;
      if (b.align === 'right') left = b.x - maxW;
      return { lines, lineH, width: maxW, height: totalH, left, top: b.y - totalH / 2 };
    }

    function edDraw(tCtx, forPrint) {
      tCtx.save();
      tCtx.fillStyle = '#ffffff';
      tCtx.fillRect(0, 0, edDotsW, edDotsH);
      if (document.getElementById('edChkBorder').checked) {
        tCtx.strokeStyle = '#000000';
        tCtx.lineWidth = 3;
        tCtx.strokeRect(6, 6, edDotsW - 12, edDotsH - 12);
      }
      if (!forPrint && edDragging) {
        tCtx.save();
        tCtx.strokeStyle = '#3b82f6';
        tCtx.lineWidth = 1;
        tCtx.setLineDash([5, 5]);
        if (edSnapX) { tCtx.beginPath(); tCtx.moveTo(edDotsW / 2, 0); tCtx.lineTo(edDotsW / 2, edDotsH); tCtx.stroke(); }
        if (edSnapY) { tCtx.beginPath(); tCtx.moveTo(0, edDotsH / 2); tCtx.lineTo(edDotsW, edDotsH / 2); tCtx.stroke(); }
        tCtx.restore();
      }
      for (const b of edBlocks) {
        const m = edMeasure(b);
        tCtx.save();
        tCtx.fillStyle = '#000000';
        tCtx.font = (b.bold ? 'bold ' : '') + b.fontSize + 'px ' + ED_FONT;
        tCtx.textAlign = b.align;
        tCtx.textBaseline = 'middle';
        const startY = b.y - ((m.lines.length - 1) * m.lineH) / 2;
        m.lines.forEach((l, i) => tCtx.fillText(l, b.x, startY + i * m.lineH));
        if (!forPrint && b.id === edSelectedId) {
          tCtx.strokeStyle = '#2563eb';
          tCtx.lineWidth = 2;
          tCtx.setLineDash([6, 4]);
          tCtx.strokeRect(m.left - 8, m.top - 6, m.width + 16, m.height + 12);
        }
        tCtx.restore();
      }
      tCtx.restore();
    }

    function edRender() { edDraw(edCtx, false); }

    function edSyncUI() {
      const list = document.getElementById('edBlocksList');
      document.getElementById('edBlocksCount').textContent = String(edBlocks.length);
      list.innerHTML = '';
      if (!edBlocks.length) {
        list.innerHTML = '<div style="font-size:12px; color:var(--muted); padding:4px;">Холст пуст — нажмите «+ Текст»</div>';
      } else {
        edBlocks.forEach((b, idx) => {
          const div = document.createElement('div');
          div.className = 'block-item' + (b.id === edSelectedId ? ' active' : '');
          div.onclick = () => { edSelectedId = b.id; edSyncUI(); edRender(); };
          const prev = (b.text || '(пусто)').replace(/\n/g, ' ↵ ');
          div.innerHTML = '<span class="block-item-text">' + (idx + 1) + '. ' + escapeHtml(prev) + '</span><span style="font-size:11px; color:var(--muted);">' + b.fontSize + 'px</span>';
          list.appendChild(div);
        });
      }
      const cur = edGetSel();
      const ctrl = document.getElementById('edControls');
      if (!cur) {
        ctrl.style.opacity = '0.45';
        ctrl.style.pointerEvents = 'none';
        document.getElementById('edTextInput').value = '';
        return;
      }
      ctrl.style.opacity = '1';
      ctrl.style.pointerEvents = 'auto';
      const ti = document.getElementById('edTextInput');
      if (ti.value !== cur.text) ti.value = cur.text;
      document.getElementById('edFontSizeRange').value = cur.fontSize;
      document.getElementById('edFontSizeVal').textContent = cur.fontSize + ' px';
      document.getElementById('edBtnBold').classList.toggle('btn-active', !!cur.bold);
      document.getElementById('edBtnLeft').classList.toggle('btn-active', cur.align === 'left');
      document.getElementById('edBtnCenter').classList.toggle('btn-active', cur.align === 'center');
      document.getElementById('edBtnRight').classList.toggle('btn-active', cur.align === 'right');
    }

    document.getElementById('edTextInput').addEventListener('input', (e) => {
      const cur = edGetSel(); if (!cur) return;
      cur.text = e.target.value;
      const el = document.querySelector('#edBlocksList .block-item.active .block-item-text');
      if (el) el.textContent = (edBlocks.findIndex(b => b.id === cur.id) + 1) + '. ' + (cur.text || '(пусто)').replace(/\n/g, ' ↵ ');
      edRender();
    });
    document.getElementById('edFontSizeRange').addEventListener('input', (e) => {
      const cur = edGetSel(); if (!cur) return;
      cur.fontSize = parseInt(e.target.value, 10) || 32;
      document.getElementById('edFontSizeVal').textContent = cur.fontSize + ' px';
      edRender();
    });

    function edPt(evt) {
      const rect = edCanvas.getBoundingClientRect();
      return { x: ((evt.clientX - rect.left) / rect.width) * edDotsW, y: ((evt.clientY - rect.top) / rect.height) * edDotsH };
    }
    function edHit(pt) {
      for (let i = edBlocks.length - 1; i >= 0; i--) {
        const b = edBlocks[i], m = edMeasure(b);
        if (pt.x >= m.left - 10 && pt.x <= m.left + m.width + 10 && pt.y >= m.top - 8 && pt.y <= m.top + m.height + 8) return b;
      }
      return null;
    }

    edCanvas.addEventListener('mousedown', (e) => {
      const pt = edPt(e), hit = edHit(pt);
      if (hit) {
        edSelectedId = hit.id;
        edDragging = true;
        edDragX = pt.x - hit.x;
        edDragY = pt.y - hit.y;
        edCanvas.style.cursor = 'grabbing';
      } else {
        edSelectedId = null;
      }
      edSyncUI();
      edRender();
    });
    window.addEventListener('mousemove', (e) => {
      if (currentTab !== 'editor') return;
      const pt = edPt(e);
      if (!edDragging) { edCanvas.style.cursor = edHit(pt) ? 'grab' : 'default'; return; }
      const cur = edGetSel(); if (!cur) return;
      let nx = Math.round(pt.x - edDragX), ny = Math.round(pt.y - edDragY);
      edSnapX = Math.abs(nx - edDotsW / 2) <= 7;
      edSnapY = Math.abs(ny - edDotsH / 2) <= 7;
      if (edSnapX) nx = Math.round(edDotsW / 2);
      if (edSnapY) ny = Math.round(edDotsH / 2);
      cur.x = Math.max(8, Math.min(edDotsW - 8, nx));
      cur.y = Math.max(8, Math.min(edDotsH - 8, ny));
      edRender();
    });
    window.addEventListener('mouseup', () => {
      if (edDragging) { edDragging = false; edSnapX = false; edSnapY = false; edCanvas.style.cursor = 'default'; edRender(); }
    });
    edCanvas.addEventListener('dblclick', (e) => {
      const hit = edHit(edPt(e));
      if (hit) { edSelectedId = hit.id; edSyncUI(); edRender(); const ti = document.getElementById('edTextInput'); ti.focus(); ti.select(); }
    });

    window.addEventListener('keydown', (e) => {
      if (currentTab === 'editor' && (e.ctrlKey || e.metaKey) && e.key === 'Enter') {
        e.preventDefault();
        edPrint();
      }
    });

    function edCleanPNG() {
      const off = document.createElement('canvas');
      off.width = edDotsW; off.height = edDotsH;
      edDraw(off.getContext('2d'), true);
      return off.toDataURL('image/png');
    }
    function edDownloadPNG() {
      const a = document.createElement('a');
      a.download = 'sticker-' + edW + 'x' + edH + '.png';
      a.href = edCleanPNG();
      a.click();
    }
    async function edPrint() {
      const btn = document.getElementById('edBtnPrint');
      const st = document.getElementById('edStatusMsg');
      const copies = Math.max(1, Math.min(50, parseInt(document.getElementById('edCopies').value, 10) || 1));
      document.getElementById('edCopies').value = copies;
      btn.disabled = true;
      st.style.color = '#94a3b8';
      st.textContent = 'Отправка на принтер...';
      try {
        const res = await fetch('/api/v1/sticker/print', {
          method: 'POST', headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            image_base64: edCleanPNG(), width_mm: edW, height_mm: edH, copies: copies,
            preview_text: edBlocks.map(b => b.text.trim()).filter(Boolean).join(' / ')
          })
        });
        const data = await res.json();
        if (!res.ok || data.status !== 'ok') {
          st.style.color = '#ef4444';
          st.textContent = '❌ ' + (data.error || res.statusText);
          showToast('❌ ' + (data.error || 'Ошибка печати'), 'err');
        } else {
          st.style.color = '#22c55e';
          st.textContent = '✅ ' + data.message;
          showToast('✅ ' + data.message, 'ok');
        }
      } catch (e) {
        st.style.color = '#ef4444';
        st.textContent = '❌ ' + e.message;
      } finally {
        btn.disabled = false;
      }
    }

    function edInit() {
      editorInitialized = true;
      if (lastStatus && lastStatus.label_config) {
        if (lastStatus.label_config.width_mm) document.getElementById('edWidthMM').value = lastStatus.label_config.width_mm;
        if (lastStatus.label_config.height_mm) document.getElementById('edHeightMM').value = lastStatus.label_config.height_mm;
      }
      edUpdateDims(false);
      if (!edBlocks.length) edAddBlock('Ваш текст');
    }

    // Периодическое обновление
    setInterval(() => {
      loadStatus();
      if (currentTab === 'logs') refreshLogsTab();
    }, 2000);

    loadStatus();
  </script>
</body>
</html>
`
