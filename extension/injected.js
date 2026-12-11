// injected.js - Выполняется в контексте страницы Turbo-PVZ (MAIN World)
(function() {
  if (window.__KGT_INJECTED_V2) return;
  window.__KGT_INJECTED_V2 = true;

  console.log('[KGT-Bridge] 🚀 Перехватчик Turbo-PVZ v2.1 (КГТ + Обычные товары) успешно активирован!');

  window.__KGT_IS_WAITING = false;
  window.__KGT_ACTIVE_RANGE = null;

  let scanBuffer = '';
  let lastKeyTime = 0;

  // Кэш для связывания ID статьи с номером отправления (Label) и названием товара
  const articleLabelCache = {};
  const articleNameCache = {};
  let pendingPrintTimer = null;

  const ruEnMap = {
    'й':'q','ц':'w','у':'e','к':'r','е':'t','н':'y','г':'u','ш':'i','щ':'o','з':'p','х':'[','ъ':']',
    'ф':'a','ы':'s','в':'d','а':'f','п':'g','р':'h','о':'j','л':'k','д':'l','ж':';','э':'\'',
    'я':'z','ч':'x','с':'c','м':'v','и':'b','т':'n','ь':'m','б':',','ю':'.',
    'Й':'Q','Ц':'W','У':'E','К':'R','Е':'T','Н':'Y','Г':'U','Ш':'I','Щ':'O','З':'P','Х':'{','Ъ':'}',
    'Ф':'A','Ы':'S','В':'D','А':'F','П':'G','Р':'H','О':'J','Л':'K','Д':'L','Ж':':','Э':'"',
    'Я':'Z','Ч':'X','С':'C','М':'V','И':'B','Т':'N','Ь':'M','Б':'<','Ю':'>'
  };

  function convertRuToEn(s) {
    if (!s) return '';
    return String(s).split('').map(c => ruEnMap[c] || c).join('');
  }

  // 1. Виджет статуса КГТ и обычных товаров по центру верхней шапки
  function createBadge() {
    let badge = document.getElementById('kgt-status-badge');
    if (!badge) {
      const target = document.body || document.documentElement;
      if (!target) {
        setTimeout(createBadge, 100);
        return;
      }
      badge = document.createElement('div');
      badge.id = 'kgt-status-badge';
      badge.style.cssText = `
        position: fixed;
        top: 10px;
        left: 50%;
        transform: translateX(-50%);
        z-index: 99999999;
        padding: 7px 16px;
        border-radius: 8px;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
        font-size: 13px;
        font-weight: 600;
        color: #ffffff;
        background: rgba(15, 23, 42, 0.94);
        border: 1px solid rgba(59, 130, 246, 0.6);
        box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35);
        pointer-events: none;
        transition: all 0.25s ease;
        display: flex;
        align-items: center;
        gap: 8px;
        white-space: nowrap;
      `;
      target.appendChild(badge);
    }
    badge.innerHTML = `<span>📦</span> <span>Автоприемка: КГТ + Обычные (v2.1)</span>`;
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', createBadge);
  } else {
    createBadge();
  }

  function updateBadge(mode, text) {
    const badge = document.getElementById('kgt-status-badge');
    if (!badge) {
      createBadge();
      return;
    }
    if (mode === 'IDLE') {
      badge.style.border = '1px solid rgba(59, 130, 246, 0.6)';
      badge.style.background = 'rgba(15, 23, 42, 0.94)';
      badge.innerHTML = `<span>📦</span> <span>Автоприемка: КГТ + Обычные (v2.1)</span>`;
    } else if (mode === 'WAITING' || mode === 'WAITING_KGT') {
      badge.style.border = '1px solid #f59e0b';
      badge.style.background = 'rgba(180, 83, 9, 0.95)';
      badge.innerHTML = `<span>🎯</span> <span>КГТ: Сканируйте посылку (${text || 'диапазон'})</span>`;
    } else if (mode === 'SUCCESS') {
      badge.style.border = '1px solid #10b981';
      badge.style.background = 'rgba(6, 95, 70, 0.95)';
      badge.innerHTML = `<span>✅</span> <span>${text}</span>`;
      setTimeout(() => {
        if (!window.__KGT_IS_WAITING) updateBadge('IDLE');
      }, 4000);
    } else if (mode === 'REGULAR') {
      badge.style.border = '1px solid #3b82f6';
      badge.style.background = 'rgba(29, 78, 216, 0.95)';
      badge.innerHTML = `<span>🏷️</span> <span>${text}</span>`;
      setTimeout(() => {
        if (!window.__KGT_IS_WAITING) updateBadge('IDLE');
      }, 3500);
    } else if (mode === 'ERROR') {
      badge.style.border = '1px solid #ef4444';
      badge.style.background = 'rgba(153, 27, 27, 0.95)';
      badge.innerHTML = `<span>⚠️</span> <span>${text}</span>`;
      setTimeout(() => {
        if (!window.__KGT_IS_WAITING) updateBadge('IDLE');
      }, 4000);
    }
  }

  function isBarcodeLike(s) {
    if (!s || typeof s !== 'string') return true;
    const str = s.trim();
    if (str.length === 0) return true;
    // Если есть кириллица или пробелы - это человеческое название
    if (/[а-яА-ЯёЁ]/.test(str) || /\s/.test(str)) {
      const upper = str.toUpperCase();
      if (upper.startsWith('КГТ') || upper.startsWith('KGT')) return true;
      return false;
    }
    return true;
  }

  function getProductNameFromDOM() {
    const selectors = [
      '[data-widget*="article"] [class*="title"]',
      '[data-widget*="article"] [class*="name"]',
      '[class*="ArticleCard"] [class*="title"]',
      '[class*="ArticleCard"] [class*="name"]',
      '[class*="article-info"] [class*="title"]',
      '[class*="article-info"] [class*="name"]',
      '[class*="article-title"]',
      '[class*="product-name"]',
      '[class*="ArticleItem"] [class*="title"]'
    ];
    for (const sel of selectors) {
      const el = document.querySelector(sel);
      if (el && el.textContent) {
        const txt = el.textContent.trim();
        if (txt.length >= 3 && !isBarcodeLike(txt)) {
          return txt;
        }
      }
    }
    return '';
  }

  // Универсальная обработка найденной полки
  function processSinglePosition(pos) {
    if (!pos || typeof pos !== 'object') return;
    const rawAddress = pos.address || pos.shelfAddress || pos.targetShelfAddress || pos.shelfName || pos.shelf || '';
    if (!rawAddress || typeof rawAddress !== 'string') return;

    // Пропускаем КГТ ячейки - ими управляет модуль КГТ агента
    const upper = rawAddress.toUpperCase().trim();
    if (upper.startsWith('КГТ') || upper.startsWith('KGT')) {
      return;
    }

    // Нормализуем номер обычной полки: "13-1" -> "13", "1" -> "1", "2-2" -> "2"
    let cleanShelf = rawAddress.trim();
    const dashIdx = cleanShelf.indexOf('-');
    if (dashIdx > 0) {
      cleanShelf = cleanShelf.substring(0, dashIdx).trim();
    }

    const articleId = Number(pos.articleId || pos.id || 0) || 0;
    if (!articleId || articleId <= 0) {
      console.warn('[KGT-Bridge:Regular] ⚠️ Пропущена позиция без валидного articleId:', pos);
      return;
    }

    // 100% ЖЕЛЕЗНАЯ ЗАЩИТА:
    // Базовый штрихкод товара — это подтвержденный сервером Ozon числовой articleId (например "251539313105000").
    // Если для этого конкретного articleId от Ozon поступил подтвержденный номер отправления (например "12345678-0001-1") — используем его.
    let barcode = String(articleId);

    const cached = articleLabelCache[articleId];
    if (cached) {
      if (typeof cached === 'string' && cached) {
        barcode = cached;
      } else if (typeof cached === 'object') {
        if (cached.postingNumber) {
          barcode = cached.postingNumber;
        } else if (cached.label) {
          barcode = cached.label;
        }
      }
    } else {
      const candPosting = pos.postingNumber ? convertRuToEn(String(pos.postingNumber)).trim() : '';
      const candLabel = pos.label ? convertRuToEn(String(pos.label)).trim() : '';
      if (candPosting) {
        barcode = candPosting;
      } else if (candLabel) {
        barcode = candLabel;
      }
    }

    // Название товара (НЕ штрихкод и НЕ pos.name)
    let itemName = '';
    if (articleId && articleNameCache[articleId] && !isBarcodeLike(articleNameCache[articleId])) {
      itemName = articleNameCache[articleId];
    }
    if (!itemName && pos.articleName && !isBarcodeLike(pos.articleName)) {
      itemName = pos.articleName;
    }
    if (!itemName && pos.itemName && !isBarcodeLike(pos.itemName)) {
      itemName = pos.itemName;
    }
    if (!itemName) {
      itemName = getProductNameFromDOM();
    }
    if (isBarcodeLike(itemName) || itemName === barcode) {
      itemName = '';
    }

    console.log('[KGT-Bridge:Regular] 🏷️ Готово к печати: Полка:', cleanShelf, 'ШК:', barcode, 'Товар:', itemName);

    // Дебаунс 120 мс: если приходят быстрые связанные сетевые ответы Ozon, берем только последний/финальный
    if (pendingPrintTimer) clearTimeout(pendingPrintTimer);
    pendingPrintTimer = setTimeout(() => {
      window.postMessage({
        type: 'REGULAR_PRINT_REQUEST',
        shelf: cleanShelf,
        barcode: barcode,
        article_id: articleId,
        shelf_id: Number(pos.shelfId || pos.targetShelfId || 0) || 0,
        item_name: itemName
      }, '*');
      updateBadge('REGULAR', `Полка ${cleanShelf} (печать...)`);
    }, 120);
  }

  // Универсальный извлекатель полок из сетевых ответов Ozon
  function extractAndProcessShelf(url, data) {
    if (!data || typeof data !== 'object') return;

    // 0. Новый формат Ozon POST /p-api/inbound/ReceiveByScan: data.article.articles[]
    const receivedArticles = (data.article && Array.isArray(data.article.articles))
      ? data.article.articles
      : (Array.isArray(data.articles) ? data.articles : null);
    if (receivedArticles && receivedArticles.length > 0) {
      for (const entry of receivedArticles) {
        if (!entry || typeof entry !== 'object') continue;
        const inner = entry.article || entry;
        const posObj = inner.position || entry.position;
        if (!posObj || !posObj.address) continue;
        processSinglePosition({
          address: posObj.address,
          articleId: Number(entry.articleId || inner.articleId || entry.id || 0) || 0,
          shelfId: Number(posObj.shelfId || posObj.targetShelfId || 0) || 0,
          label: inner.label || entry.label || '',
          postingNumber: inner.postingNumber || entry.postingNumber || ''
        });
      }
      return;
    }

    // 1. Проверяем массив articlePositions или positions
    const positions = data.articlePositions || data.positions;
    if (Array.isArray(positions) && positions.length > 0) {
      for (const pos of positions) {
        processSinglePosition(pos);
      }
      return;
    }

    // 2. Проверяем прямое размещение в объекте
    if (data.shelfAddress || data.address || data.targetShelfAddress || data.shelf) {
      processSinglePosition(data);
      return;
    }

    // 3. Проверяем поле state
    if (data.state && typeof data.state === 'object') {
      if (data.state.shelfAddress || data.state.address || data.state.targetShelfAddress) {
        processSinglePosition(data.state);
        return;
      }
    }
  }

  // 2. Перехват window.fetch
  const originalFetch = window.fetch;
  window.fetch = async function(...args) {
    const url = typeof args[0] === 'string' ? args[0] : (args[0] && args[0].url ? args[0].url : '');
    const options = args[1] || {};
    const bodyStr = typeof options.body === 'string' ? options.body : '';

    // А. Запоминаем сканируемый ШК из запросов resolve-v4, поиска или ReceiveByScan
    const isResolve = url.includes('/api2/inbound/articles/resolve-v4') ||
                      url.includes('/articles/resolve') ||
                      url.includes('/articles/search') ||
                      url.includes('/ReceiveByScan');
    if (isResolve) {
      const upperBody = bodyStr.toUpperCase();

      // Блокируем запросы Turbo-PVZ, содержащие триггер-коды (KGT_20_40, ЛПЕ_20_40, etc.)
      if (upperBody.includes('KGT_') || upperBody.includes('TRIGGER_') || upperBody.includes('EXIT_') || upperBody.includes('КГТ_') || upperBody.includes('ЛПЕ_')) {
        console.log('[KGT-Bridge] 🛡️ Подавлен fetch-запрос Turbo-PVZ с триггер-кодом');
        return new Response(JSON.stringify({ error: "INTERCEPTED_KGT_TRIGGER", success: false }), {
          status: 400,
          headers: { 'Content-Type': 'application/json' }
        });
      }

      // Подавляем параллельный запрос Turbo-PVZ во время активного КГТ
      if (window.__KGT_IS_WAITING) {
        console.log('[KGT-Bridge] 🛡️ Подавлен параллельный fetch-запрос Turbo-PVZ на resolve-v4');
        return new Response(JSON.stringify({ id: 0, state: { success: true } }), {
          status: 200,
          headers: { 'Content-Type': 'application/json' }
        });
      }
    }

    const response = await originalFetch.apply(this, args);

    // Б. Отслеживаем успешное распознавание resolve-v4 для сохранения проверенных данных товара
    if (response && response.ok && isResolve) {
      try {
        response.clone().json().then(data => {
          if (data && data.id) {
            const pNum = data.postingNumber ? convertRuToEn(String(data.postingNumber)).trim() : '';
            const lbl = data.label ? convertRuToEn(String(data.label)).trim() : '';
            articleLabelCache[data.id] = {
              postingNumber: pNum,
              label: lbl || String(data.id)
            };
            const name = data.articleName || data.itemName || data.name || data.title || '';
            if (name) articleNameCache[data.id] = name;
          }
        }).catch(() => {});
      } catch (e) {}
    }

    // В. Отслеживаем фактическое размещение / приемку (ReceiveByScan, Movement/put или clearing/articles/receive)
    const isPlacement = url.includes('/ReceiveByScan') ||
                        url.includes('/Movement/put') ||
                        url.includes('/address-storage/Movement') ||
                        url.includes('/inbound/clearing/articles/receive') ||
                        url.includes('/clearing/articles/receive');

    if (response && response.ok && isPlacement) {
      try {
        response.clone().json().then(data => {
          if (data && data.state && data.state.articleId && data.state.articleName) {
            articleNameCache[data.state.articleId] = data.state.articleName;
          }
          extractAndProcessShelf(url, data);
        }).catch(() => {});
      } catch (e) {}
    }

    return response;
  };

  // 3. Перехват XMLHttpRequest
  const origXhrOpen = XMLHttpRequest.prototype.open;
  const origXhrSend = XMLHttpRequest.prototype.send;
  XMLHttpRequest.prototype.open = function(method, url, ...rest) {
    this._url = url;
    return origXhrOpen.apply(this, [method, url, ...rest]);
  };
  XMLHttpRequest.prototype.send = function(body) {
    if (typeof this._url === 'string') {
      const isResolve = this._url.includes('/resolve') || this._url.includes('resolve-v4') || this._url.includes('/articles/search') || this._url.includes('/ReceiveByScan');
      if (isResolve) {
        const bodyStr = typeof body === 'string' ? body.toUpperCase() : '';
        if (bodyStr.includes('KGT_') || bodyStr.includes('TRIGGER_') || bodyStr.includes('EXIT_') || bodyStr.includes('КГТ_') || bodyStr.includes('ЛПЕ_')) {
          console.log('[KGT-Bridge] 🛡️ Подавлен XHR-запрос Turbo-PVZ с триггер-кодом');
          return;
        }
        if (window.__KGT_IS_WAITING) {
          console.log('[KGT-Bridge] 🛡️ Подавлен параллельный XHR-запрос Turbo-PVZ на resolve-v4');
          return;
        }
      }

      this.addEventListener('load', function() {
        if (this.status >= 200 && this.status < 300 && this._url) {
          const isPlacement = this._url.includes('/ReceiveByScan') ||
                              this._url.includes('/Movement/put') ||
                              this._url.includes('/address-storage/Movement') ||
                              this._url.includes('/inbound/clearing/articles/receive') ||
                              this._url.includes('/clearing/articles/receive');
          if (isPlacement) {
            try {
              const data = JSON.parse(this.responseText);
              if (data && data.state && data.state.articleId && data.state.articleName) {
                articleNameCache[data.state.articleId] = data.state.articleName;
              }
              extractAndProcessShelf(this._url, data);
            } catch (e) {}
          } else if (isResolve) {
            try {
              const data = JSON.parse(this.responseText);
              if (data && data.id) {
                const pNum = data.postingNumber ? convertRuToEn(String(data.postingNumber)).trim() : '';
                const lbl = data.label ? convertRuToEn(String(data.label)).trim() : '';
                articleLabelCache[data.id] = {
                  postingNumber: pNum,
                  label: lbl || String(data.id)
                };
                const name = data.articleName || data.itemName || data.name || data.title || '';
                if (name) articleNameCache[data.id] = name;
              }
            } catch (e) {}
          }
        }
      });
    }
    return origXhrSend.apply(this, [body]);
  };

  // 4. Прием сообщений от content.js
  window.addEventListener('message', function(e) {
    if (!e.data || typeof e.data !== 'object') return;
    if (e.data.type === 'KGT_STATUS_UPDATE') {
      const wasWaiting = window.__KGT_IS_WAITING;
      window.__KGT_IS_WAITING = (e.data.state === 'WAITING_KGT');
      window.__KGT_ACTIVE_RANGE = e.data.range || null;

      if (window.__KGT_IS_WAITING && !wasWaiting) {
        updateBadge('WAITING', window.__KGT_ACTIVE_RANGE);
      } else if (!window.__KGT_IS_WAITING && wasWaiting) {
        updateBadge('IDLE');
      }
    } else if (e.data.type === 'KGT_ACTION_RESULT') {
      if (e.data.success) {
        updateBadge('SUCCESS', e.data.message || 'Успешно обработано');
      } else {
        updateBadge('ERROR', e.data.message || 'Ошибка обработки');
      }
    } else if (e.data.type === 'REGULAR_PRINT_RESULT') {
      if (e.data.success) {
        updateBadge('REGULAR', e.data.message || 'Полка напечатана');
      }
    } else if (e.data.type === 'FORCE_AUTH_REFRESH') {
      console.log('[KGT-Bridge] 🔄 Запрос экстренного обновления токена Turbo-PVZ от агента');
      keepAliveTurboPVZ();
    }
  });

  // Автоматический пинг каждые 45 секунд для предотвращения протухания Bearer-токена
  function keepAliveTurboPVZ() {
    try {
      originalFetch('/api2/address-storage/Movement/shelves', {
        method: 'GET',
        headers: { 'Accept': 'application/json' }
      }).catch(() => {});
    } catch (e) {}
  }
  setInterval(keepAliveTurboPVZ, 45000);

  function normalizeTrigger(s) {
    let norm = convertRuToEn(s).trim().replace(/[- ]/g, '_').toUpperCase();
    norm = norm.replace(/КГТ/g, 'KGT')
      .replace(/ЛПЕ/g, 'KGT')
      .replace(/ТРИГГЕР/g, 'TRIGGER')
      .replace(/ЕКШГГУК/g, 'TRIGGER')
      .replace(/УЧШЕ/g, 'EXIT');
    return norm;
  }

  function isTriggerCode(str) {
    const norm = normalizeTrigger(str);
    return norm.startsWith('KGT_') || norm.startsWith('TRIGGER_') || norm.startsWith('EXIT_') || norm === 'KGT_MODE' || norm === 'KGT_EXIT';
  }

  function clearActiveInputs() {
    const active = document.activeElement;
    if (active && (active.tagName === 'INPUT' || active.tagName === 'TEXTAREA')) {
      active.value = '';
      active.dispatchEvent(new Event('input', { bubbles: true }));
      active.dispatchEvent(new Event('change', { bubbles: true }));
    }
  }

  // 5. Блокировка вставки символов в DOM во время режима ожидания КГТ
  window.addEventListener('beforeinput', function(e) {
    if (window.__KGT_IS_WAITING) {
      e.preventDefault();
      e.stopPropagation();
      e.stopImmediatePropagation();
    }
  }, true);

  // 6. Перехват событий клавиатуры на уровне захвата
  window.addEventListener('keydown', function(e) {
    const now = Date.now();
    if (now - lastKeyTime > 350) {
      scanBuffer = '';
    }
    lastKeyTime = now;

    if (e.key === 'Enter') {
      const text = scanBuffer.trim();
      scanBuffer = '';

      if (!text) return;

      // А. Проверяем триггер диапазона КГТ (например, KGT_20_40)
      if (isTriggerCode(text)) {
        console.log('[KGT-Bridge] 🎯 Перехвачен QR-триггер КГТ:', text);
        e.preventDefault();
        e.stopPropagation();
        e.stopImmediatePropagation();
        clearActiveInputs();

        window.__KGT_IS_WAITING = true;
        window.__KGT_ACTIVE_RANGE = text;
        updateBadge('WAITING', text);

        window.postMessage({ type: 'KGT_SCAN_REQUEST', barcode: text }, '*');
        return;
      }

      // Б. Если агент в режиме ожидания КГТ (StateWaitingKGT)
      if (window.__KGT_IS_WAITING && text.length >= 3) {
        console.log('[KGT-Bridge] 📦 Перехвачен КГТ-товар:', text);
        e.preventDefault();
        e.stopPropagation();
        e.stopImmediatePropagation();
        clearActiveInputs();

        window.__KGT_IS_WAITING = false;
        updateBadge('SUCCESS', `Приемка КГТ: ${text}...`);

        window.postMessage({ type: 'KGT_SCAN_REQUEST', barcode: text }, '*');
        return;
      }

      // В. Обычные нажатия Enter вне режима КГТ не перехватываются и не сохраняются
    } else if (e.key === 'Escape') {
      if (window.__KGT_IS_WAITING) {
        window.__KGT_IS_WAITING = false;
        updateBadge('IDLE');
        clearActiveInputs();
        window.postMessage({ type: 'KGT_SCAN_REQUEST', barcode: 'EXIT_KGT_MODE' }, '*');
      }
    } else if (e.key.length === 1) {
      scanBuffer += e.key;

      if (window.__KGT_IS_WAITING) {
        e.preventDefault();
        e.stopPropagation();
        e.stopImmediatePropagation();
      }
    }
  }, true);
})();
