/**
 * Ozon Turbo-PVZ KGT Auth Bridge - Background Service Worker (Manifest V3)
 * Перехватывает авторизационные токены и cookies, передавая их в локальный Go-агент.
 */

const LOCAL_AGENT_URL = 'http://localhost:8080/api/v1/auth';
const STATUS_CHECK_URL = 'http://localhost:8080/api/v1/status';

let lastAuthData = {
    bearer_token: '',
    cookies: '',
    user_agent: navigator.userAgent,
    headers: {},
    timestamp: 0
};

let isConnectedToAgent = false;
let lastSyncTime = null;
let lastError = null;

// Обновление иконки/бейжда
function updateBadge(status) {
    if (status === 'OK') {
        chrome.action.setBadgeText({ text: 'OK' });
        chrome.action.setBadgeBackgroundColor({ color: '#16a34a' }); // Green
    } else if (status === 'AUTH') {
        chrome.action.setBadgeText({ text: 'WAIT' });
        chrome.action.setBadgeBackgroundColor({ color: '#eab308' }); // Yellow
    } else if (status === 'ERR') {
        chrome.action.setBadgeText({ text: 'ERR' });
        chrome.action.setBadgeBackgroundColor({ color: '#dc2626' }); // Red
    } else {
        chrome.action.setBadgeText({ text: '' });
    }
}

// Получение кук для Ozon через Chrome Cookies API
async function getOzonCookies() {
    try {
        const cookiesUrl = await chrome.cookies.getAll({ url: 'https://turbo-pvz.ozon.ru' }).catch(() => []);
        const cookiesTurbo = await chrome.cookies.getAll({ domain: 'turbo-pvz.ozon.ru' }).catch(() => []);
        const cookiesOzon = await chrome.cookies.getAll({ domain: 'ozon.ru' }).catch(() => []);
        
        const allCookies = [...cookiesUrl, ...cookiesTurbo, ...cookiesOzon];
        const uniqueCookiesMap = new Map();
        
        for (const c of allCookies) {
            uniqueCookiesMap.set(c.name, `${c.name}=${c.value}`);
        }
        
        return Array.from(uniqueCookiesMap.values()).join('; ');
    } catch (err) {
        console.error('[KGT Bridge] Ошибка чтения cookies:', err);
        return '';
    }
}

// Отправка учетных данных на локальный Go-агент
async function sendAuthToAgent(authData) {
    try {
        const payload = {
            bearer_token: authData.bearer_token || '',
            cookies: authData.cookies || '',
            user_agent: authData.user_agent || navigator.userAgent,
            headers: authData.headers || {}
        };

        const response = await fetch(LOCAL_AGENT_URL, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(payload)
        });

        if (response.ok) {
            const data = await response.json();
            console.log('[KGT Bridge] Авторизация успешно отправлена в Go-агент:', data);
            isConnectedToAgent = true;
            lastSyncTime = new Date().toLocaleTimeString();
            lastError = null;
            updateBadge('OK');
            chrome.storage.local.set({ 
                lastSyncTime: lastSyncTime,
                isConnected: true,
                hasToken: !!payload.bearer_token
            });
            return { success: true, message: 'Синхронизировано успешно' };
        } else {
            const errText = await response.text();
            throw new Error(`Агент вернул код ${response.status}: ${errText}`);
        }
    } catch (err) {
        console.warn('[KGT Bridge] Не удалось отправить данные в Go-агент:', err.message);
        isConnectedToAgent = false;
        lastError = err.message;
        updateBadge('ERR');
        chrome.storage.local.set({ 
            isConnected: false,
            lastError: err.message 
        });
        return { success: false, error: err.message };
    }
}

// Проверка доступности локального Go-агента
async function checkAgentStatus() {
    try {
        const res = await fetch(STATUS_CHECK_URL, { method: 'GET' });
        if (res.ok) {
            isConnectedToAgent = true;
            if (lastAuthData.bearer_token) {
                updateBadge('OK');
            } else {
                updateBadge('AUTH');
            }
        } else {
            isConnectedToAgent = false;
            updateBadge('ERR');
        }
    } catch (e) {
        isConnectedToAgent = false;
        updateBadge('ERR');
    }
}

// Перехват сетевых запросов к Ozon Turbo-PVZ API
chrome.webRequest.onBeforeSendHeaders.addListener(
    (details) => {
        let authHeader = '';
        let cookieHeader = '';
        let userAgent = navigator.userAgent;
        const customHeaders = {};

        if (details.requestHeaders) {
            for (const header of details.requestHeaders) {
                const nameLower = header.name.toLowerCase();
                if (nameLower === 'authorization') {
                    authHeader = header.value || '';
                } else if (nameLower === 'cookie') {
                    cookieHeader = header.value || '';
                } else if (nameLower === 'user-agent') {
                    userAgent = header.value || userAgent;
                } else if (nameLower.startsWith('x-o3-') || nameLower === 'x-requested-with') {
                    customHeaders[header.name] = header.value;
                }
            }
        }

        // Если нашли токен авторизации или куки
        if (authHeader || cookieHeader) {
            let changed = false;
            if (authHeader && authHeader !== lastAuthData.bearer_token) {
                lastAuthData.bearer_token = authHeader;
                changed = true;
            }
            if (cookieHeader && cookieHeader !== lastAuthData.cookies) {
                lastAuthData.cookies = cookieHeader;
                changed = true;
            }
            lastAuthData.user_agent = userAgent;
            lastAuthData.headers = Object.assign({}, lastAuthData.headers, customHeaders);

            const now = Date.now();
            if (changed || (now - lastAuthData.timestamp > 30000)) { // Отправляем при изменении или раз в 30 секунд
                lastAuthData.timestamp = now;
                console.log('[KGT Bridge] Перехвачены свежие заголовки Turbo-PVZ. Отправка в агент...');
                
                // Дополняем куками через API для полноты картины
                getOzonCookies().then((allCookies) => {
                    if (allCookies && (!lastAuthData.cookies || allCookies.length > lastAuthData.cookies.length)) {
                        lastAuthData.cookies = allCookies;
                    }
                    sendAuthToAgent(lastAuthData);
                });
            }
        }
    },
    {
        urls: [
            "*://turbo-pvz.ozon.ru/p-api/*",
            "*://turbo-pvz.ozon.ru/*"
        ]
    },
    ["requestHeaders", "extraHeaders"]
);

// Периодическая проверка и синхронизация (каждую 1 минуту)
chrome.alarms.create('syncAlarm', { periodInMinutes: 1 });

chrome.alarms.onAlarm.addListener(async (alarm) => {
    if (alarm.name === 'syncAlarm') {
        const cookies = await getOzonCookies();
        if (cookies) {
            lastAuthData.cookies = cookies;
        }
        if (lastAuthData.bearer_token || lastAuthData.cookies) {
            await sendAuthToAgent(lastAuthData);
        } else {
            await checkAgentStatus();
        }
    }
});

// Обработка сообщений из popup
chrome.runtime.onMessage.addListener((request, sender, sendResponse) => {
    if (request.action === 'getStatus') {
        sendResponse({
            isConnected: isConnectedToAgent,
            hasToken: !!lastAuthData.bearer_token,
            hasCookies: !!lastAuthData.cookies,
            lastSyncTime: lastSyncTime,
            lastError: lastError,
            tokenPreview: lastAuthData.bearer_token ? (lastAuthData.bearer_token.substring(0, 25) + '...') : 'Нет'
        });
        return true;
    } else if (request.action === 'forceSync') {
        getOzonCookies().then((cookies) => {
            if (cookies) {
                lastAuthData.cookies = cookies;
            }
            sendAuthToAgent(lastAuthData).then(result => {
                sendResponse(result);
            });
        });
        return true;
    } else if (request.action === 'regularPrint') {
        fetch('http://localhost:8080/api/v1/regular/print', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(request.payload || {})
        })
        .then(async (res) => {
            const data = await res.json().catch(() => ({}));
            sendResponse({ ok: res.ok, status: res.status, data });
        })
        .catch((err) => {
            sendResponse({ ok: false, status: 0, error: err.message });
        });
        return true;
    } else if (request.action === 'scanSimulate') {
        fetch('http://localhost:8080/api/v1/scan-simulate', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ barcode: request.barcode || '' })
        })
        .then(async (res) => {
            const data = await res.json().catch(() => ({}));
            sendResponse({ ok: res.ok, status: res.status, data });
        })
        .catch((err) => {
            sendResponse({ ok: false, status: 0, error: err.message });
        });
        return true;
    }
});

// Инициализация при старте расширения
checkAgentStatus();
console.log('[KGT Bridge] Service Worker запущен и слушает запросы Ozon Turbo-PVZ.');
