package main

import (
	"testing"

	"blood-chain-sentinel/internal/store"
)

func TestAlertStoreBasics(t *testing.T) {
	// 使用内存数据库
	alertStore, err := store.NewAlertStore(":memory:")
	if err != nil {
		t.Fatalf("Failed to create alert store: %v", err)
	}
	defer alertStore.Close()

	// 测试 GetAlertStats
	stats, err := alertStore.GetAlertStats()
	if err != nil {
		t.Errorf("GetAlertStats failed: %v", err)
	}
	if stats["total"] != 0 {
		t.Errorf("Expected total 0, got %v", stats["total"])
	}

	// 测试 GetAlerts（空列表）
	alerts, err := alertStore.GetAlerts("", "", "", 100, 0)
	if err != nil {
		t.Errorf("GetAlerts failed: %v", err)
	}
	if len(alerts) != 0 {
		t.Errorf("Expected 0 alerts, got %d", len(alerts))
	}
}

func TestAlertNotFound(t *testing.T) {
	alertStore, _ := store.NewAlertStore(":memory:")
	defer alertStore.Close()

	// 测试获取不存在的告警
	_, err := alertStore.GetAlertByID("nonexistent")
	if err == nil {
		t.Error("Expected error for nonexistent alert")
	}
}

func TestConveyorCardNotFound(t *testing.T) {
	alertStore, _ := store.NewAlertStore(":memory:")
	defer alertStore.Close()

	// 测试获取不存在的传导卡
	_, err := alertStore.GetConveyorCard("nonexistent-bag")
	if err == nil {
		t.Error("Expected error for nonexistent card")
	}
}

func TestQueryAlerts(t *testing.T) {
	alertStore, _ := store.NewAlertStore(":memory:")
	defer alertStore.Close()

	// 测试空查询
	alerts, err := alertStore.QueryAlerts("", "", "", "", "", 50, 0)
	if err != nil {
		t.Errorf("QueryAlerts failed: %v", err)
	}
	if len(alerts) != 0 {
		t.Errorf("Expected 0 alerts, got %d", len(alerts))
	}
}

func TestMarkResolved(t *testing.T) {
	alertStore, _ := store.NewAlertStore(":memory:")
	defer alertStore.Close()

	// 尝试标记不存在的告警为已解决（不应崩溃）
	err := alertStore.MarkResolved("nonexistent-id")
	// 可能出错因为不存在，但不应崩溃
	_ = err
}