// content.js - Загрузчик и мост связи с агентом (работает с правами расширения, без ограничений CSP)
(function() {
  // 1. Внедряем injected.js в страницу
  function inject() {
    if (document.getElementById('kgt-injected-script')) return;
    const target = document.head || document.documentElement || document.body;
    if (!target) {
      setTimeout(inject, 50);
      return;
    }
    try {
      const s = document.createElement('script');
      s.id = 'kgt-injected-script';
      s.src = chrome.runtime.getURL('injected.js');
      s.onload = function() {
        this.remove();
      };
      target.appendChild(s);
      console.log('[KGT-Loader] Скрипт injected.js успешно внедрен.');
    } catch (e) {
      console.error('[KGT-Loader] Ошибка внедрения injected.js:', e);
    }
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', inject, { once: true });
  } else {
    inject();
  }

  // 2. Фоновый опрос статуса агента (работает без CSP)
  async function pollAgentStatus() {
    try {
      const res = await fetch('http://localhost:8080/api/v1/status');
      if (res.ok) {
        const data = await res.json();
        window.postMessage({
          type: 'KGT_STATUS_UPDATE',
          state: data.state,
          range: data.active_range ? data.active_range.name : null
        }, '*');
        if (data.needs_reauth || data.has_token === false) {
          window.postMessage({ type: 'FORCE_AUTH_REFRESH' }, '*');
        }
      }
    } catch (err) {
      // Агент не запущен или перезапускается
    }
  }
  setInterval(pollAgentStatus, 1000);
  pollAgentStatus();

  // 3. Обработка запросов от injected.js на отправку сканов агенту
  window.addEventListener('message', async function(e) {
    if (!e.data || typeof e.data !== 'object') return;
    if (e.data.type === 'KGT_SCAN_REQUEST') {
      const barcode = e.data.barcode;
      try {
        const res = await fetch('http://localhost:8080/api/v1/scan-simulate', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ barcode: barcode })
        });
        if (res.ok) {
          const data = await res.json();
          window.postMessage({
            type: 'KGT_STATUS_UPDATE',
            state: data.state,
            range: data.active_range ? data.active_range.name : null
          }, '*');
          window.postMessage({
            type: 'KGT_ACTION_RESULT',
            success: true,
            message: `✅ Обработано: ${barcode}`
          }, '*');
        } else {
          window.postMessage({
            type: 'KGT_ACTION_RESULT',
            success: false,
            message: `Ошибка агента: HTTP ${res.status}`
          }, '*');
        }
      } catch (err) {
        console.error('[KGT-Bridge] Ошибка отправки штрихкода агенту:', err);
        window.postMessage({
          type: 'KGT_ACTION_RESULT',
          success: false,
          message: `Ошибка связи: ${err.message}`
        }, '*');
      }
    } else if (e.data.type === 'REGULAR_PRINT_REQUEST') {
      console.log('[KGT-Bridge] 📨 Запрос печати обычной полки:', e.data.shelf, 'ШК:', e.data.barcode);
      try {
        const res = await fetch('http://localhost:8080/api/v1/regular/print', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            shelf: e.data.shelf,
            barcode: e.data.barcode,
            article_id: e.data.article_id,
            shelf_id: e.data.shelf_id || 0,
            item_name: e.data.item_name || ''
          })
        });
        const data = await res.json();
        console.log('[KGT-Bridge] 🖨️ Ответ агента:', res.status, data);
        if (res.ok) {
          window.postMessage({
            type: 'REGULAR_PRINT_RESULT',
            success: true,
            message: `Полка ${e.data.shelf} напечатана`
          }, '*');
        } else {
          console.warn('[KGT-Bridge] Сервер вернул ошибку при печати обычной полки:', res.status, data);
        }
      } catch (err) {
        console.error('[KGT-Bridge] Ошибка связи при печати обычной полки:', err);
      }
    }
  });
})();
