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
      s.async = false;
      s.src = chrome.runtime.getURL('injected.js');
      s.onload = function() {
        this.remove();
      };
      target.prepend(s);
      console.log('[KGT-Loader] Скрипт injected.js успешно внедрен.');
    } catch (e) {
      console.error('[KGT-Loader] Ошибка внедрения injected.js:', e);
    }
  }

  // Внедряем немедленно на document_start, чтобы перехватить fetch/XHR до загрузки бандла Turbo-PVZ
  inject();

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

  // 3. Обработка запросов от injected.js на отправку сканов/печати агенту (через background.js без блокировок PNA/CORS)
  window.addEventListener('message', async function(e) {
    if (!e.data || typeof e.data !== 'object') return;
    if (e.data.type === 'KGT_SCAN_REQUEST') {
      const barcode = e.data.barcode;
      try {
        const resp = await new Promise((resolve) => {
          chrome.runtime.sendMessage({ action: 'scanSimulate', barcode: barcode }, (r) => {
            if (chrome.runtime.lastError || !r) {
              resolve({ ok: false, error: chrome.runtime.lastError ? chrome.runtime.lastError.message : 'no response' });
            } else {
              resolve(r);
            }
          });
        });
        if (resp.ok && resp.data) {
          window.postMessage({
            type: 'KGT_STATUS_UPDATE',
            state: resp.data.state,
            range: resp.data.active_range ? resp.data.active_range.name : null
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
            message: `Ошибка агента: ${resp.error || ('HTTP ' + resp.status)}`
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
      const payload = {
        shelf: e.data.shelf,
        barcode: e.data.barcode,
        article_id: e.data.article_id,
        shelf_id: e.data.shelf_id || 0,
        item_name: e.data.item_name || ''
      };
      try {
        const resp = await new Promise((resolve) => {
          chrome.runtime.sendMessage({ action: 'regularPrint', payload: payload }, (r) => {
            if (chrome.runtime.lastError || !r) {
              resolve({ ok: false, error: chrome.runtime.lastError ? chrome.runtime.lastError.message : 'no response' });
            } else {
              resolve(r);
            }
          });
        });
        console.log('[KGT-Bridge] 🖨️ Ответ агента:', resp.status, resp.data || resp.error);
        if (resp.ok) {
          window.postMessage({
            type: 'REGULAR_PRINT_RESULT',
            success: true,
            message: `Полка ${e.data.shelf} напечатана`
          }, '*');
        } else {
          console.warn('[KGT-Bridge] Сервер вернул ошибку при печати обычной полки:', resp.status, resp.data || resp.error);
        }
      } catch (err) {
        console.error('[KGT-Bridge] Ошибка связи при печати обычной полки:', err);
      }
    }
  });
})();
