package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"strings"
)

type stickerPrintRequest struct {
	ImageBase64 string `json:"image_base64"`
	WidthMM     int    `json:"width_mm"`
	HeightMM    int    `json:"height_mm"`
	Copies      int    `json:"copies"`
	PreviewText string `json:"preview_text"`
}

func (sm *ServerManager) handleStickerPrint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	var req stickerPrintRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	raw := strings.TrimSpace(req.ImageBase64)
	if raw == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Отсутствует изображение стикера (image_base64)",
		})
		return
	}

	if idx := strings.Index(raw, ","); idx != -1 {
		raw = raw[idx+1:]
	}

	imgBytes, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Некорректный base64 PNG: " + err.Error(),
		})
		return
	}

	img, err := png.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  "Не удалось декодировать PNG: " + err.Error(),
		})
		return
	}

	copies := req.Copies
	if copies < 1 {
		copies = 1
	} else if copies > 50 {
		copies = 50
	}

	if err := sm.printer.PrintCustomImage(img, req.WidthMM, req.HeightMM, copies); err != nil {
		log.Printf("[Server:StickerEditor] Ошибка печати стикера: %v", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "error",
			"error":  err.Error(),
		})
		return
	}

	cfg := sm.printer.GetLabelConfig()
	wMM := req.WidthMM
	hMM := req.HeightMM
	if wMM <= 0 {
		wMM = cfg.WidthMM
	}
	if hMM <= 0 {
		hMM = cfg.HeightMM
	}

	summary := strings.TrimSpace(req.PreviewText)
	if len([]rune(summary)) > 60 {
		summary = string([]rune(summary)[:60]) + "…"
	}
	details := fmt.Sprintf("Стикер %dx%d мм (копий: %d)", wMM, hMM, copies)
	if summary != "" {
		details += " — " + summary
	}
	if sm.db != nil {
		sm.db.LogHistory("custom_sticker_print", "", "", details)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"message":   fmt.Sprintf("Стикер %dx%d мм отправлен на печать (копий: %d)", wMM, hMM, copies),
		"width_mm":  wMM,
		"height_mm": hMM,
		"copies":    copies,
	})
}

func (sm *ServerManager) handleStickerEditor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(stickerEditorHTML))
}

const stickerEditorHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Редактор стикера — Ozon КГТ-Агент</title>
  <style>
    :root {
      --bg: #0f172a;
      --card: #1e293b;
      --border: #334155;
      --text: #f8fafc;
      --muted: #94a3b8;
      --primary: #3b82f6;
      --accent: #7c3aed;
      --green: #22c55e;
      --red: #ef4444;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Arial, sans-serif;
      background: var(--bg);
      color: var(--text);
      min-height: 100vh;
      padding: 20px;
    }
    .wrap { max-width: 1220px; margin: 0 auto; }
    header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 12px;
      padding-bottom: 16px;
      margin-bottom: 20px;
      border-bottom: 1px solid var(--border);
    }
    .brand { display: flex; align-items: center; gap: 12px; }
    .brand h1 { font-size: 20px; font-weight: 700; }
    .brand span { color: #a78bfa; }
    .printer-pill {
      font-size: 13px;
      color: var(--muted);
      background: var(--card);
      border: 1px solid var(--border);
      padding: 6px 12px;
      border-radius: 999px;
    }
    .printer-pill strong { color: var(--text); }

    .btn {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: 6px;
      padding: 8px 14px;
      border-radius: 8px;
      border: 1px solid var(--border);
      background: var(--card);
      color: var(--text);
      font-size: 13px;
      font-weight: 600;
      cursor: pointer;
      text-decoration: none;
      transition: background 0.15s, border-color 0.15s, opacity 0.15s;
    }
    .btn:hover { background: #334155; }
    .btn:disabled { opacity: 0.55; cursor: not-allowed; }
    .btn-primary { background: var(--primary); border-color: #2563eb; }
    .btn-primary:hover { background: #2563eb; }
    .btn-accent { background: var(--accent); border-color: #6d28d9; }
    .btn-accent:hover { background: #6d28d9; }
    .btn-danger { background: #991b1b; border-color: #b91c1c; }
    .btn-danger:hover { background: #b91c1c; }
    .btn-sm { padding: 6px 10px; font-size: 12px; }
    .btn-active { background: var(--primary); border-color: #60a5fa; }

    .layout {
      display: grid;
      grid-template-columns: 1fr 340px;
      gap: 20px;
      align-items: start;
    }
    @media (max-width: 920px) {
      .layout { grid-template-columns: 1fr; }
    }

    .panel {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 16px;
    }
    .toolbar {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      justify-content: space-between;
      gap: 10px;
      margin-bottom: 16px;
    }
    .toolbar-group {
      display: flex;
      flex-wrap: wrap;
      align-items: center;
      gap: 8px;
    }

    .input, .select, .textarea {
      background: #0f172a;
      color: var(--text);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 7px 10px;
      font-size: 13px;
      font-family: inherit;
    }
    .input:focus, .select:focus, .textarea:focus {
      outline: none;
      border-color: var(--primary);
    }
    .input-num { width: 68px; text-align: center; }
    .textarea {
      width: 100%;
      min-height: 86px;
      resize: vertical;
      line-height: 1.4;
      font-family: Arial, sans-serif;
    }

    .stage {
      background:
        radial-gradient(circle at 1px 1px, #334155 1px, transparent 0);
      background-size: 18px 18px;
      background-color: #0b1220;
      border: 1px solid var(--border);
      border-radius: 10px;
      min-height: 430px;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      padding: 24px;
      position: relative;
      overflow: auto;
    }
    .canvas-shell {
      position: relative;
      background: #ffffff;
      border-radius: 8px;
      box-shadow: 0 18px 40px rgba(0, 0, 0, 0.55), 0 0 0 1px rgba(255,255,255,0.12);
      line-height: 0;
    }
    #stickerCanvas {
      display: block;
      border-radius: 8px;
      cursor: default;
      touch-action: none;
      user-select: none;
    }
    .stage-meta {
      margin-top: 14px;
      font-size: 12px;
      color: var(--muted);
      display: flex;
      gap: 16px;
      flex-wrap: wrap;
      justify-content: center;
    }

    .field { margin-bottom: 14px; }
    .field-label {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 12px;
      font-weight: 600;
      color: var(--muted);
      margin-bottom: 6px;
      text-transform: uppercase;
      letter-spacing: 0.04em;
    }
    .row { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
    .divider { height: 1px; background: var(--border); margin: 14px 0; }

    .blocks-list {
      display: flex;
      flex-direction: column;
      gap: 6px;
      max-height: 150px;
      overflow-y: auto;
      margin-bottom: 12px;
    }
    .block-item {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      padding: 7px 10px;
      border-radius: 8px;
      background: #0f172a;
      border: 1px solid var(--border);
      cursor: pointer;
      font-size: 13px;
    }
    .block-item.active {
      border-color: var(--primary);
      background: rgba(59, 130, 246, 0.14);
    }
    .block-item-text {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      flex: 1;
    }
    .block-item-size {
      font-size: 11px;
      color: var(--muted);
      flex-shrink: 0;
    }

    .print-bar {
      display: flex;
      gap: 8px;
      align-items: center;
      margin-top: 12px;
    }
    .print-bar .btn-print {
      flex: 1;
      padding: 11px 16px;
      font-size: 14px;
    }
    .status-msg {
      margin-top: 10px;
      min-height: 20px;
      font-size: 13px;
      font-weight: 600;
    }
    .status-msg.ok { color: var(--green); }
    .status-msg.err { color: var(--red); }

    .checkbox-row {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      font-size: 13px;
      color: var(--text);
      cursor: pointer;
      user-select: none;
    }
    .hint {
      font-size: 12px;
      color: var(--muted);
      line-height: 1.45;
      margin-top: 8px;
    }
    input[type="range"] {
      flex: 1;
      accent-color: var(--primary);
    }
  </style>
</head>
<body>
  <div class="wrap">
    <header>
      <div class="brand">
        <a href="/" class="btn btn-sm">← Назад в панель</a>
        <h1>✏️ Редактор <span>стикера</span></h1>
      </div>
      <div id="printerPill" class="printer-pill">Принтер: <strong>загрузка...</strong></div>
    </header>

    <div class="layout">
      <!-- Левая часть: панель формата и холст -->
      <div class="panel">
        <div class="toolbar">
          <div class="toolbar-group">
            <label style="font-size: 13px; color: var(--muted);">📐 Формат:</label>
            <select id="formatSelect" class="select" onchange="onFormatPresetChange()">
              <option value="40x30">40×30 мм (компактный)</option>
              <option value="58x40">58×40 мм (стандартный)</option>
              <option value="58x30">58×30 мм</option>
              <option value="58x60">58×60 мм</option>
              <option value="75x120">75×120 мм</option>
              <option value="custom">Свой размер</option>
            </select>
            <input id="widthMM" class="input input-num" type="number" min="20" max="120" value="58" title="Ширина (мм)" onchange="onCustomSizeChange()">
            <span style="color: var(--muted);">×</span>
            <input id="heightMM" class="input input-num" type="number" min="15" max="200" value="40" title="Высота (мм)" onchange="onCustomSizeChange()">
            <span style="font-size: 12px; color: var(--muted);">мм</span>
          </div>

          <div class="toolbar-group">
            <button class="btn btn-accent btn-sm" onclick="addTextBlock()">+ Добавить текст</button>
            <button class="btn btn-sm" onclick="downloadPNG()">💾 PNG</button>
            <button class="btn btn-sm" onclick="clearCanvas()">🧹 Очистить</button>
          </div>
        </div>

        <div class="stage">
          <div class="canvas-shell">
            <canvas id="stickerCanvas"></canvas>
          </div>
          <div class="stage-meta">
            <span id="metaSize">Размер: 58×40 мм</span>
            <span id="metaDots">Холст: 464×320 px (203 DPI)</span>
            <span>Шрифт: Arial (базовый)</span>
          </div>
        </div>

        <div class="hint">
          💡 Перетаскивайте текстовые блоки мышкой прямо по холсту. Двойной клик по тексту открывает ввод. Нажмите <strong>Ctrl+Enter</strong> для быстрой печати.
        </div>
      </div>

      <!-- Правая часть: свойства выбранного текста и печать -->
      <div class="panel">
        <div class="field">
          <div class="field-label">
            <span>Текстовые блоки</span>
            <span id="blocksCount">1</span>
          </div>
          <div id="blocksList" class="blocks-list"></div>
        </div>

        <div id="editorControls">
          <div class="field">
            <div class="field-label"><span>Текст (поддерживает переносы)</span></div>
            <textarea id="textInput" class="textarea" placeholder="Введите текст для стикера..."></textarea>
          </div>

          <div class="field">
            <div class="field-label">
              <span>Размер шрифта</span>
              <span id="fontSizeVal">42 px</span>
            </div>
            <div class="row">
              <button class="btn btn-sm" onclick="stepFontSize(-4)">−</button>
              <input id="fontSizeRange" type="range" min="12" max="140" value="42">
              <button class="btn btn-sm" onclick="stepFontSize(4)">+</button>
            </div>
          </div>

          <div class="field">
            <div class="field-label"><span>Стиль и выравнивание</span></div>
            <div class="row">
              <button id="btnBold" class="btn btn-sm" onclick="toggleBold()"><strong>Ж</strong> Жирный</button>
              <button id="btnAlignLeft" class="btn btn-sm" onclick="setAlign('left')">⬅</button>
              <button id="btnAlignCenter" class="btn btn-sm" onclick="setAlign('center')">⬌</button>
              <button id="btnAlignRight" class="btn btn-sm" onclick="setAlign('right')">➡</button>
            </div>
          </div>

          <div class="field">
            <div class="field-label"><span>Позиция на стикере</span></div>
            <div class="row">
              <button class="btn btn-sm" onclick="centerSelected('h')">↔ По центру X</button>
              <button class="btn btn-sm" onclick="centerSelected('v')">↕ По центру Y</button>
              <button class="btn btn-sm" onclick="duplicateSelected()">📋 Дубль</button>
              <button class="btn btn-sm btn-danger" onclick="deleteSelected()">🗑 Удалить</button>
            </div>
          </div>
        </div>

        <div class="divider"></div>

        <div class="field">
          <label class="checkbox-row">
            <input id="chkBorder" type="checkbox" onchange="render()">
            <span>Добавить тонкую рамку по краю стикера</span>
          </label>
        </div>

        <div class="print-bar">
          <label style="font-size: 13px; color: var(--muted); white-space: nowrap;">Копий:</label>
          <input id="copiesInput" class="input input-num" type="number" min="1" max="50" value="1">
          <button id="btnPrint" class="btn btn-primary btn-print" onclick="printSticker()">🖨️ Печать</button>
        </div>

        <div id="statusMsg" class="status-msg"></div>
      </div>
    </div>
  </div>

  <script>
    const FONT_FAMILY = 'Arial, sans-serif';
    const canvas = document.getElementById('stickerCanvas');
    const ctx = canvas.getContext('2d');

    let labelW = 58;
    let labelH = 40;
    let dotsW = 464;
    let dotsH = 320;
    let displayScale = 1.4;

    let nextId = 1;
    let blocks = [];
    let selectedId = null;

    // Состояние перетаскивания
    let dragging = false;
    let dragOffsetX = 0;
    let dragOffsetY = 0;
    let snapGuideX = false;
    let snapGuideY = false;

    function computeDots(wMM, hMM) {
      let w = (wMM * 8) & ~7;
      if (w < 160) w = 160;
      let h = hMM * 8;
      if (h < 120) h = 120;
      return { w, h };
    }

    function updateCanvasDimensions(recenterIfSingle) {
      labelW = Math.max(20, Math.min(120, parseInt(document.getElementById('widthMM').value, 10) || 58));
      labelH = Math.max(15, Math.min(200, parseInt(document.getElementById('heightMM').value, 10) || 40));
      document.getElementById('widthMM').value = labelW;
      document.getElementById('heightMM').value = labelH;

      const d = computeDots(labelW, labelH);
      dotsW = d.w;
      dotsH = d.h;
      canvas.width = dotsW;
      canvas.height = dotsH;

      // Масштаб отображения на экране (чтобы стикер был крупным и удобным)
      const maxViewW = 680;
      const maxViewH = 440;
      displayScale = Math.min(maxViewW / dotsW, maxViewH / dotsH, 1.8);
      if (displayScale < 0.75) displayScale = 0.75;
      canvas.style.width = Math.round(dotsW * displayScale) + 'px';
      canvas.style.height = Math.round(dotsH * displayScale) + 'px';

      document.getElementById('metaSize').textContent = 'Размер: ' + labelW + '×' + labelH + ' мм';
      document.getElementById('metaDots').textContent = 'Холст: ' + dotsW + '×' + dotsH + ' px (203 DPI)';

      syncFormatDropdown();

      if (recenterIfSingle && blocks.length === 1) {
        blocks[0].x = Math.round(dotsW / 2);
        blocks[0].y = Math.round(dotsH / 2);
      } else {
        // Держим блоки в пределах нового холста
        blocks.forEach(b => {
          b.x = Math.max(16, Math.min(dotsW - 16, b.x));
          b.y = Math.max(16, Math.min(dotsH - 16, b.y));
        });
      }
      render();
    }

    function syncFormatDropdown() {
      const sel = document.getElementById('formatSelect');
      const key = labelW + 'x' + labelH;
      const known = ['40x30', '58x40', '58x30', '58x60', '75x120'];
      sel.value = known.includes(key) ? key : 'custom';
    }

    function onFormatPresetChange() {
      const val = document.getElementById('formatSelect').value;
      if (val === 'custom') return;
      const parts = val.split('x');
      document.getElementById('widthMM').value = parseInt(parts[0], 10);
      document.getElementById('heightMM').value = parseInt(parts[1], 10);
      updateCanvasDimensions(true);
    }

    function onCustomSizeChange() {
      updateCanvasDimensions(false);
    }

    function getSelected() {
      return blocks.find(b => b.id === selectedId) || null;
    }

    function addTextBlock(initialText) {
      const compact = labelW <= 45 || labelH <= 32;
      const b = {
        id: nextId++,
        text: initialText !== undefined ? initialText : 'Новый текст',
        x: Math.round(dotsW / 2),
        y: Math.round(dotsH / 2),
        fontSize: compact ? 32 : 44,
        bold: true,
        align: 'center'
      };
      blocks.push(b);
      selectedId = b.id;
      syncUI();
      render();
      const input = document.getElementById('textInput');
      input.focus();
      input.select();
    }

    function duplicateSelected() {
      const cur = getSelected();
      if (!cur) return;
      const copy = {
        ...cur,
        id: nextId++,
        x: Math.min(dotsW - 20, cur.x + 18),
        y: Math.min(dotsH - 20, cur.y + 24)
      };
      blocks.push(copy);
      selectedId = copy.id;
      syncUI();
      render();
    }

    function deleteSelected() {
      if (selectedId === null) return;
      blocks = blocks.filter(b => b.id !== selectedId);
      selectedId = blocks.length ? blocks[blocks.length - 1].id : null;
      syncUI();
      render();
    }

    function clearCanvas() {
      blocks = [];
      selectedId = null;
      syncUI();
      render();
    }

    function stepFontSize(delta) {
      const cur = getSelected();
      if (!cur) return;
      cur.fontSize = Math.max(12, Math.min(140, cur.fontSize + delta));
      syncUI();
      render();
    }

    function toggleBold() {
      const cur = getSelected();
      if (!cur) return;
      cur.bold = !cur.bold;
      syncUI();
      render();
    }

    function setAlign(align) {
      const cur = getSelected();
      if (!cur) return;
      cur.align = align;
      syncUI();
      render();
    }

    function centerSelected(axis) {
      const cur = getSelected();
      if (!cur) return;
      if (axis === 'h') cur.x = Math.round(dotsW / 2);
      if (axis === 'v') cur.y = Math.round(dotsH / 2);
      render();
    }

    function measureBlock(b) {
      ctx.save();
      ctx.font = (b.bold ? 'bold ' : '') + b.fontSize + 'px ' + FONT_FAMILY;
      const lines = (b.text || ' ').split('\n');
      const lineH = Math.round(b.fontSize * 1.18);
      let maxW = 24;
      for (const line of lines) {
        const w = ctx.measureText(line || ' ').width;
        if (w > maxW) maxW = w;
      }
      ctx.restore();
      const totalH = Math.max(lineH, lines.length * lineH);
      let left = b.x - maxW / 2;
      if (b.align === 'left') left = b.x;
      if (b.align === 'right') left = b.x - maxW;
      const top = b.y - totalH / 2;
      return { lines, lineH, width: maxW, height: totalH, left, top };
    }

    function drawSticker(targetCtx, forPrint) {
      targetCtx.save();
      targetCtx.fillStyle = '#ffffff';
      targetCtx.fillRect(0, 0, dotsW, dotsH);

      if (document.getElementById('chkBorder').checked) {
        targetCtx.strokeStyle = '#000000';
        targetCtx.lineWidth = 3;
        targetCtx.strokeRect(6, 6, dotsW - 12, dotsH - 12);
      }

      // Направляющие центра (только в редакторе при перетаскивании)
      if (!forPrint && dragging) {
        targetCtx.save();
        targetCtx.strokeStyle = '#3b82f6';
        targetCtx.lineWidth = 1;
        targetCtx.setLineDash([5, 5]);
        if (snapGuideX) {
          targetCtx.beginPath();
          targetCtx.moveTo(dotsW / 2, 0);
          targetCtx.lineTo(dotsW / 2, dotsH);
          targetCtx.stroke();
        }
        if (snapGuideY) {
          targetCtx.beginPath();
          targetCtx.moveTo(0, dotsH / 2);
          targetCtx.lineTo(dotsW, dotsH / 2);
          targetCtx.stroke();
        }
        targetCtx.restore();
      }

      for (const b of blocks) {
        const m = measureBlock(b);
        targetCtx.save();
        targetCtx.fillStyle = '#000000';
        targetCtx.font = (b.bold ? 'bold ' : '') + b.fontSize + 'px ' + FONT_FAMILY;
        targetCtx.textAlign = b.align;
        targetCtx.textBaseline = 'middle';

        const startY = b.y - ((m.lines.length - 1) * m.lineH) / 2;
        m.lines.forEach((line, idx) => {
          targetCtx.fillText(line, b.x, startY + idx * m.lineH);
        });

        // Рамка выделения активного блока (не печатается)
        if (!forPrint && b.id === selectedId) {
          targetCtx.strokeStyle = '#2563eb';
          targetCtx.lineWidth = 2;
          targetCtx.setLineDash([6, 4]);
          targetCtx.strokeRect(m.left - 8, m.top - 6, m.width + 16, m.height + 12);
        }
        targetCtx.restore();
      }
      targetCtx.restore();
    }

    function render() {
      drawSticker(ctx, false);
    }

    function syncUI() {
      const list = document.getElementById('blocksList');
      document.getElementById('blocksCount').textContent = String(blocks.length);
      list.innerHTML = '';

      if (blocks.length === 0) {
        list.innerHTML = '<div style="font-size:12px;color:var(--muted);padding:6px;">Холст пуст — нажмите «+ Добавить текст»</div>';
      } else {
        blocks.forEach((b, idx) => {
          const div = document.createElement('div');
          div.className = 'block-item' + (b.id === selectedId ? ' active' : '');
          div.onclick = () => { selectedId = b.id; syncUI(); render(); };
          const preview = (b.text || '(пусто)').replace(/\n/g, ' ↵ ');
          div.innerHTML =
            '<span class="block-item-text">' + (idx + 1) + '. ' + escapeHtml(preview) + '</span>' +
            '<span class="block-item-size">' + b.fontSize + 'px</span>';
          list.appendChild(div);
        });
      }

      const cur = getSelected();
      const ctrl = document.getElementById('editorControls');
      if (!cur) {
        ctrl.style.opacity = '0.45';
        ctrl.style.pointerEvents = 'none';
        document.getElementById('textInput').value = '';
        return;
      }
      ctrl.style.opacity = '1';
      ctrl.style.pointerEvents = 'auto';

      const ti = document.getElementById('textInput');
      if (ti.value !== cur.text) ti.value = cur.text;
      document.getElementById('fontSizeRange').value = cur.fontSize;
      document.getElementById('fontSizeVal').textContent = cur.fontSize + ' px';

      document.getElementById('btnBold').classList.toggle('btn-active', !!cur.bold);
      document.getElementById('btnAlignLeft').classList.toggle('btn-active', cur.align === 'left');
      document.getElementById('btnAlignCenter').classList.toggle('btn-active', cur.align === 'center');
      document.getElementById('btnAlignRight').classList.toggle('btn-active', cur.align === 'right');
    }

    function escapeHtml(s) {
      return String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
    }

    // Привязка инпутов
    document.getElementById('textInput').addEventListener('input', (e) => {
      const cur = getSelected();
      if (!cur) return;
      cur.text = e.target.value;
      // Обновляем список без потери фокуса
      const activeEl = document.querySelector('.block-item.active .block-item-text');
      if (activeEl) {
        const idx = blocks.findIndex(b => b.id === cur.id) + 1;
        activeEl.textContent = idx + '. ' + (cur.text || '(пусто)').replace(/\n/g, ' ↵ ');
      }
      render();
    });

    document.getElementById('fontSizeRange').addEventListener('input', (e) => {
      const cur = getSelected();
      if (!cur) return;
      cur.fontSize = parseInt(e.target.value, 10) || 32;
      document.getElementById('fontSizeVal').textContent = cur.fontSize + ' px';
      render();
    });

    // Координаты указателя в пикселях холста
    function getCanvasPoint(evt) {
      const rect = canvas.getBoundingClientRect();
      const clientX = evt.touches ? evt.touches[0].clientX : evt.clientX;
      const clientY = evt.touches ? evt.touches[0].clientY : evt.clientY;
      return {
        x: ((clientX - rect.left) / rect.width) * dotsW,
        y: ((clientY - rect.top) / rect.height) * dotsH
      };
    }

    function hitTest(pt) {
      for (let i = blocks.length - 1; i >= 0; i--) {
        const b = blocks[i];
        const m = measureBlock(b);
        if (pt.x >= m.left - 10 && pt.x <= m.left + m.width + 10 &&
            pt.y >= m.top - 8 && pt.y <= m.top + m.height + 8) {
          return b;
        }
      }
      return null;
    }

    function onPointerDown(evt) {
      const pt = getCanvasPoint(evt);
      const hit = hitTest(pt);
      if (hit) {
        selectedId = hit.id;
        dragging = true;
        dragOffsetX = pt.x - hit.x;
        dragOffsetY = pt.y - hit.y;
        canvas.style.cursor = 'grabbing';
        syncUI();
        render();
      } else {
        selectedId = null;
        syncUI();
        render();
      }
    }

    function onPointerMove(evt) {
      const pt = getCanvasPoint(evt);
      if (!dragging) {
        canvas.style.cursor = hitTest(pt) ? 'grab' : 'default';
        return;
      }
      const cur = getSelected();
      if (!cur) return;

      let nx = Math.round(pt.x - dragOffsetX);
      let ny = Math.round(pt.y - dragOffsetY);

      // Мягкое прилипание к центру холста (±7 px)
      snapGuideX = false;
      snapGuideY = false;
      if (Math.abs(nx - dotsW / 2) <= 7) {
        nx = Math.round(dotsW / 2);
        snapGuideX = true;
      }
      if (Math.abs(ny - dotsH / 2) <= 7) {
        ny = Math.round(dotsH / 2);
        snapGuideY = true;
      }

      cur.x = Math.max(8, Math.min(dotsW - 8, nx));
      cur.y = Math.max(8, Math.min(dotsH - 8, ny));
      render();
    }

    function onPointerUp() {
      if (dragging) {
        dragging = false;
        snapGuideX = false;
        snapGuideY = false;
        canvas.style.cursor = 'default';
        render();
      }
    }

    canvas.addEventListener('mousedown', onPointerDown);
    window.addEventListener('mousemove', onPointerMove);
    window.addEventListener('mouseup', onPointerUp);

    canvas.addEventListener('touchstart', (e) => { e.preventDefault(); onPointerDown(e); }, { passive: false });
    window.addEventListener('touchmove', (e) => { if (dragging) { e.preventDefault(); onPointerMove(e); } }, { passive: false });
    window.addEventListener('touchend', onPointerUp);

    canvas.addEventListener('dblclick', (e) => {
      const hit = hitTest(getCanvasPoint(e));
      if (hit) {
        selectedId = hit.id;
        syncUI();
        render();
        const ti = document.getElementById('textInput');
        ti.focus();
        ti.select();
      }
    });

    // Горячие клавиши
    window.addEventListener('keydown', (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
        e.preventDefault();
        printSticker();
      } else if (e.key === 'Delete' && document.activeElement.tagName !== 'TEXTAREA' && document.activeElement.tagName !== 'INPUT') {
        deleteSelected();
      }
    });

    function exportCleanPNG() {
      const off = document.createElement('canvas');
      off.width = dotsW;
      off.height = dotsH;
      const octx = off.getContext('2d');
      drawSticker(octx, true);
      return off.toDataURL('image/png');
    }

    function downloadPNG() {
      const link = document.createElement('a');
      link.download = 'sticker-' + labelW + 'x' + labelH + '.png';
      link.href = exportCleanPNG();
      link.click();
    }

    function setStatus(msg, isErr) {
      const el = document.getElementById('statusMsg');
      el.textContent = msg;
      el.className = 'status-msg ' + (isErr ? 'err' : 'ok');
    }

    async function printSticker() {
      const btn = document.getElementById('btnPrint');
      const copies = Math.max(1, Math.min(50, parseInt(document.getElementById('copiesInput').value, 10) || 1));
      document.getElementById('copiesInput').value = copies;

      btn.disabled = true;
      setStatus('Отправка на принтер...', false);

      try {
        const pngDataUrl = exportCleanPNG();
        const previewText = blocks.map(b => b.text.trim()).filter(Boolean).join(' / ');
        const res = await fetch('/api/v1/sticker/print', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            image_base64: pngDataUrl,
            width_mm: labelW,
            height_mm: labelH,
            copies: copies,
            preview_text: previewText
          })
        });
        const data = await res.json();
        if (!res.ok || data.status !== 'ok') {
          setStatus('Ошибка: ' + (data.error || res.statusText), true);
        } else {
          setStatus('✅ ' + (data.message || 'Отправлено на печать'), false);
        }
      } catch (err) {
        setStatus('Ошибка соединения: ' + err.message, true);
      } finally {
        btn.disabled = false;
      }
    }

    async function init() {
      try {
        const res = await fetch('/api/v1/status');
        if (res.ok) {
          const data = await res.json();
          const lc = data.label_config || {};
          if (lc.width_mm) document.getElementById('widthMM').value = lc.width_mm;
          if (lc.height_mm) document.getElementById('heightMM').value = lc.height_mm;
          const pName = data.printer_name || 'не задан';
          const pMode = data.printer_mode === 'mock' ? ' (MOCK)' : '';
          document.getElementById('printerPill').innerHTML =
            'Принтер: <strong>' + escapeHtml(pName + pMode) + '</strong>';
        }
      } catch (e) {
        document.getElementById('printerPill').innerHTML = 'Принтер: <strong>нет связи</strong>';
      }

      updateCanvasDimensions(false);
      addTextBlock('Ваш текст');
    }

    init();
  </script>
</body>
</html>
`
