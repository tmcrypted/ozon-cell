document.addEventListener('DOMContentLoaded', () => {
    const agentStatusEl = document.getElementById('agentStatus');
    const tokenStatusEl = document.getElementById('tokenStatus');
    const lastSyncEl = document.getElementById('lastSync');
    const errorBoxEl = document.getElementById('errorBox');
    const btnSync = document.getElementById('btnSync');

    function updateUI(status) {
        if (status.isConnected) {
            agentStatusEl.textContent = 'Активен';
            agentStatusEl.className = 'badge badge-success';
        } else {
            agentStatusEl.textContent = 'Не подключен';
            agentStatusEl.className = 'badge badge-danger';
        }

        if (status.hasToken) {
            tokenStatusEl.textContent = 'Получен';
            tokenStatusEl.className = 'badge badge-success';
        } else if (status.hasCookies) {
            tokenStatusEl.textContent = 'Куки получены';
            tokenStatusEl.className = 'badge badge-warning';
        } else {
            tokenStatusEl.textContent = 'Ожидание...';
            tokenStatusEl.className = 'badge badge-warning';
        }

        lastSyncEl.textContent = status.lastSyncTime || '—';

        if (status.lastError) {
            errorBoxEl.textContent = status.lastError;
            errorBoxEl.style.display = 'block';
        } else {
            errorBoxEl.style.display = 'none';
        }
    }

    function refreshStatus() {
        chrome.runtime.sendMessage({ action: 'getStatus' }, (response) => {
            if (chrome.runtime.lastError) {
                agentStatusEl.textContent = 'Ошибка расширения';
                agentStatusEl.className = 'badge badge-danger';
                return;
            }
            if (response) {
                updateUI(response);
            }
        });
    }

    btnSync.addEventListener('click', () => {
        btnSync.disabled = true;
        btnSync.textContent = '⏳ Синхронизация...';

        chrome.runtime.sendMessage({ action: 'forceSync' }, (response) => {
            btnSync.disabled = false;
            btnSync.textContent = '⚡ Синхронизировать сейчас';

            if (response && response.success) {
                refreshStatus();
            } else {
                errorBoxEl.textContent = response?.error || 'Не удалось связаться с агентом на localhost:8080';
                errorBoxEl.style.display = 'block';
                refreshStatus();
            }
        });
    });

    refreshStatus();
});
