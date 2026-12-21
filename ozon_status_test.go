package main

import (
	"testing"
	"time"
)

func TestOzonClient_RealSyncStatus(t *testing.T) {
	c := NewOzonClient("https://turbo-pvz.ozon.ru", nil)

	// 1. Без токенов -> disconnected
	if st := c.GetSyncStatus(); st.State != "disconnected" || st.ExtensionLive {
		t.Fatalf("expected disconnected, got %+v", st)
	}

	// 2. Восстановленный старый токен из БД НЕ должен считаться "подключено" / "браузер онлайн"
	oldTime := time.Now().Add(-24 * time.Hour)
	c.RestoreAuth(&AuthData{
		BearerToken: "old-token",
		UpdatedAt:   oldTime,
	})
	st := c.GetSyncStatus()
	if st.State != "token_unchecked" || st.ExtensionLive || st.LastSyncOK {
		t.Fatalf("expected token_unchecked with ExtensionLive=false, got %+v", st)
	}
	if st.AuthUpdatedAt != oldTime.Format("02.01.2006 15:04:05") {
		t.Fatalf("RestoreAuth overwrote UpdatedAt: got %q", st.AuthUpdatedAt)
	}

	// 3. Живой сигнал от расширения без успешной синхронизации -> extension_only
	c.MarkExtensionSeen()
	if st := c.GetSyncStatus(); st.State != "extension_only" || !st.ExtensionLive {
		t.Fatalf("expected extension_only, got %+v", st)
	}

	// 4. Ошибка синхронизации -> error
	c.mu.Lock()
	c.lastSyncOK = false
	c.lastSyncErr = "ошибка получения полок: Ozon вернул редирект"
	c.needsAuth = true
	c.mu.Unlock()
	if st := c.GetSyncStatus(); st.State != "error" {
		t.Fatalf("expected error, got %+v", st)
	}

	// 5. Успешная синхронизация + живое расширение -> connected
	c.mu.Lock()
	c.lastSyncOK = true
	c.lastSyncOKAt = time.Now()
	c.lastSyncErr = ""
	c.needsAuth = false
	c.mu.Unlock()
	if st := c.GetSyncStatus(); st.State != "connected" || !st.ExtensionLive || !st.LastSyncOK {
		t.Fatalf("expected connected, got %+v", st)
	}

	// 6. Если сигнал расширения устарел (>2.5 мин), но последняя синхронизация была ок -> token_only
	c.mu.Lock()
	c.lastExtSeenAt = time.Now().Add(-5 * time.Minute)
	c.mu.Unlock()
	if st := c.GetSyncStatus(); st.State != "token_only" || st.ExtensionLive {
		t.Fatalf("expected token_only when extension offline, got %+v", st)
	}
}
