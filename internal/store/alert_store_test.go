package store

import (
	"testing"
	"time"

	"blood-chain-sentinel/internal/models"
)

func TestNewAlertStore(t *testing.T) {
	store, err := NewAlertStore(":memory:")
	if err != nil {
		t.Fatalf("Failed to create store: %v", err)
	}
	defer store.Close()

	if store.db == nil {
		t.Error("Expected db to be non-nil")
	}
}

func TestAlertStoreGetAlerts(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	// 空查询
	alerts, err := store.GetAlerts("", "", "", 100, 0)
	if err != nil {
		t.Errorf("GetAlerts failed: %v", err)
	}
	if len(alerts) != 0 {
		t.Errorf("Expected 0 alerts, got %d", len(alerts))
	}
}

func TestAlertStoreStats(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	stats, err := store.GetAlertStats()
	if err != nil {
		t.Errorf("GetAlertStats failed: %v", err)
	}
	if stats["total"] != 0 {
		t.Errorf("Expected total 0, got %v", stats["total"])
	}
}

func TestAlertStoreGetAlertByID(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	_, err := store.GetAlertByID("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent alert")
	}
}

func TestAlertStoreGetConveyorCard(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	_, err := store.GetConveyorCard("nonexistent-bag")
	if err == nil {
		t.Error("Expected error for nonexistent card")
	}
}

func TestAlertStoreQueryAlerts(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	alerts, err := store.QueryAlerts("", "", "", "", "", 50, 0)
	if err != nil {
		t.Errorf("QueryAlerts failed: %v", err)
	}
	if len(alerts) != 0 {
		t.Errorf("Expected 0 alerts, got %d", len(alerts))
	}
}

func TestAlertStoreMarkResolved(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	err := store.MarkResolved("nonexistent")
	// Should not panic, may or may not return error
	_ = err
}

func TestAlertStoreSaveAndGet(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	// 创建测试告警
	alert := &models.ColdChainAlert{
		AlertID:   "TEST-001",
		BagID:     "BAG-001",
		AlertType: models.AlertTypeChainBreak,
		Severity:  models.SeverityCritical,
		TriggeredAt: time.Now(),
		Details: models.AlertDetail{
			AnomalyLocation: "血库",
			BreakNode:       "血库",
			Suggestion:      "建议测试",
		},
		Resolved: false,
	}

	// 保存告警
	id, err := store.SaveAlert(alert)
	if err != nil {
		t.Errorf("SaveAlert failed: %v", err)
	}
	if id == "" {
		t.Error("Expected non-empty ID")
	}

	// 获取告警
	retrieved, err := store.GetAlertByID(id)
	if err != nil {
		t.Errorf("GetAlertByID failed: %v", err)
	}
	if retrieved.AlertID != alert.AlertID {
		t.Errorf("Expected alert ID %s, got %s", alert.AlertID, retrieved.AlertID)
	}

	// 获取告警列表
	alerts, err := store.GetAlerts("", "", "", 100, 0)
	if err != nil {
		t.Errorf("GetAlerts failed: %v", err)
	}
	if len(alerts) != 1 {
		t.Errorf("Expected 1 alert, got %d", len(alerts))
	}
}

func TestAlertStoreSaveConveyorCard(t *testing.T) {
	store, _ := NewAlertStore(":memory:")
	defer store.Close()

	// 创建测试告警
	alert := &models.ColdChainAlert{
		AlertID:   "TEST-CC-001",
		BagID:     "BAG-CC-001",
		AlertType: models.AlertTypeChainBreak,
		Severity:  models.SeverityCritical,
		TriggeredAt: time.Now(),
		Details: models.AlertDetail{
			AnomalyLocation: "病区",
			BreakNode:       "病区",
			Suggestion:      "病区建议",
			AnomalyStartTime: func() *time.Time { t := time.Now(); return &t }(),
			AnomalyEndTime:   func() *time.Time { t := time.Now().Add(time.Hour); return &t }(),
			AnomalyTempC:     func() *float64 { t := 25.0; return &t }(),
		},
		Resolved: false,
	}

	// 保存告警（会同时保存传导卡）
	_, err := store.SaveAlert(alert)
	if err != nil {
		t.Errorf("SaveAlert failed: %v", err)
	}

	// 获取传导卡
	card, err := store.GetConveyorCard("BAG-CC-001")
	if err != nil {
		t.Errorf("GetConveyorCard failed: %v", err)
	}
	if card.BagID != "BAG-CC-001" {
		t.Errorf("Expected bag ID BAG-CC-001, got %s", card.BagID)
	}
}