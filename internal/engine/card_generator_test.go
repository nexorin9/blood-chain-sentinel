package engine

import (
	"testing"
	"time"

	"blood-chain-sentinel/internal/models"
)

func TestNewCardGenerator(t *testing.T) {
	cg := NewCardGenerator()
	if cg == nil {
		t.Fatal("NewCardGenerator returned nil")
	}
}

func TestDetermineResponsibilityNode(t *testing.T) {
	cg := NewCardGenerator()

	tests := []struct {
		breakNode string
		expected string
	}{
		{"血库", "血库"},
		{"运输", "运输"},
		{"病区", "病区"},
		{"库存", "库存管理"},
		{"未知", "未知环节"},
		{"", "未知环节"},
	}

	for _, tt := range tests {
		result := cg.DetermineResponsibilityNode(tt.breakNode)
		if result != tt.expected {
			t.Errorf("DetermineResponsibilityNode(%q) = %q, want %q", tt.breakNode, result, tt.expected)
		}
	}
}

func TestBuildResponsibility(t *testing.T) {
	cg := NewCardGenerator()

	tests := []struct {
		breakNode string
		alertType models.AlertType
		wantSubstr string
	}{
		{"血库", models.AlertTypeChainBreak, "血库责任"},
		{"运输", models.AlertTypeChainBreak, "运输责任"},
		{"病区", models.AlertTypeChainBreak, "病区责任"},
		{"", models.AlertTypeChainBreak, "各环节"},
		{"库存", models.AlertTypeStockpileRisk, "库存管理责任"},
	}

	for _, tt := range tests {
		result := cg.buildResponsibility(tt.breakNode, tt.alertType)
		if len(result) == 0 {
			t.Errorf("buildResponsibility(%q, %q) returned empty string", tt.breakNode, tt.alertType)
		}
		if tt.wantSubstr != "" && !contains(result, tt.wantSubstr) {
			t.Errorf("buildResponsibility(%q, %q) = %q, want contains %q", tt.breakNode, tt.alertType, result, tt.wantSubstr)
		}
	}
}

func TestGenerateSuggestion(t *testing.T) {
	cg := NewCardGenerator()

	tests := []struct {
		breakNode string
		alertType models.AlertType
		wantSubstr string
	}{
		{"血库", models.AlertTypeChainBreak, "血库"},
		{"运输", models.AlertTypeChainBreak, "运输"},
		{"病区", models.AlertTypeChainBreak, "病区"},
		{"", models.AlertTypeChainBreak, "输血科"},
		{"库存", models.AlertTypeStockpileRisk, "退回血库"},
	}

	for _, tt := range tests {
		result := cg.GenerateSuggestion(tt.breakNode, tt.alertType)
		if len(result) == 0 {
			t.Errorf("GenerateSuggestion(%q, %q) returned empty string", tt.breakNode, tt.alertType)
		}
		if tt.wantSubstr != "" && !contains(result, tt.wantSubstr) {
			t.Errorf("GenerateSuggestion(%q, %q) = %q, want contains %q", tt.breakNode, tt.alertType, result, tt.wantSubstr)
		}
	}
}

func TestFormatTemperatureAnomaly(t *testing.T) {
	cg := NewCardGenerator()

	period := models.AnomalyPeriod{
		StartTime:   time.Date(2026, 5, 19, 10, 30, 0, 0, time.UTC),
		EndTime:     time.Date(2026, 5, 19, 11, 0, 0, 0, time.UTC),
		DurationMin: 30,
		TempC:       8.5,
		Location:    "血库冰箱",
	}

	result := cg.FormatTemperatureAnomaly(period)
	if !contains(result, "8.5") {
		t.Errorf("FormatTemperatureAnomaly() = %q, want contains temperature 8.5", result)
	}
	if !contains(result, "30") {
		t.Errorf("FormatTemperatureAnomaly() = %q, want contains duration 30", result)
	}
	if !contains(result, "血库冰箱") {
		t.Errorf("FormatTemperatureAnomaly() = %q, want contains location", result)
	}
}

func TestGenerateConveyorCard_BasicFields(t *testing.T) {
	cg := NewCardGenerator()

	startTime := time.Date(2026, 5, 19, 8, 0, 0, 0, time.UTC)
	endTime := time.Date(2026, 5, 19, 11, 0, 0, 0, time.UTC)
	anomalyTemp := 8.5

	alert := models.ColdChainAlert{
		AlertID:   "ALERT-TEST-001",
		BagID:     "BAG-001",
		AlertType: models.AlertTypeChainBreak,
		Severity:  models.SeverityCritical,
		Details: models.AlertDetail{
			AnomalyStartTime: &startTime,
			AnomalyEndTime:   &endTime,
			AnomalyTempC:     &anomalyTemp,
			AnomalyLocation:  "血库冰箱",
			BreakNode:        "血库",
			Suggestion:       "建议：血库复查",
		},
	}

	bloodProduct := &models.BloodProduct{
		BagID:         "BAG-001",
		BloodType:     "A",
		RhType:        "阳性",
		ComponentType: "红细胞",
		CollectionTime: time.Date(2026, 5, 18, 8, 0, 0, 0, time.UTC),
	}

	transfusion := &models.TransfusionExecution{
		BagID:      "BAG-001",
		PatientID:  "P-001",
		StartTime:  time.Date(2026, 5, 19, 10, 0, 0, 0, time.UTC),
		Status:     models.TransfusionStatusCompleted,
		DeptName:   "心内科",
	}

	card := cg.GenerateConveyorCard(alert, bloodProduct, transfusion, nil)

	if card.BagID != "BAG-001" {
		t.Errorf("BagID = %q, want BAG-001", card.BagID)
	}
	if card.BloodType != "A阳性" {
		t.Errorf("BloodType = %q, want A阳性", card.BloodType)
	}
	if card.ComponentType != "红细胞" {
		t.Errorf("ComponentType = %q, want 红细胞", card.ComponentType)
	}
	if card.BreakNode != "血库" {
		t.Errorf("BreakNode = %q, want 血库", card.BreakNode)
	}
	if card.Status != "断裂" {
		t.Errorf("Status = %q, want 断裂", card.Status)
	}
	if len(card.Suggestion) == 0 {
		t.Error("Suggestion should not be empty")
	}
	if len(card.Responsibility) == 0 {
		t.Error("Responsibility should not be empty")
	}
}

func TestGenerateConveyorCard_StockpileRisk(t *testing.T) {
	cg := NewCardGenerator()

	alert := models.ColdChainAlert{
		AlertID:   "ALERT-STOCK-001",
		BagID:     "BAG-002",
		AlertType: models.AlertTypeStockpileRisk,
		Severity:  models.SeverityInfo,
		Details: models.AlertDetail{
			AnomalyLocation: "库存",
			BreakNode:       "库存",
			Suggestion:      "建议：确认使用计划",
		},
	}

	bloodProduct := &models.BloodProduct{
		BagID:         "BAG-002",
		BloodType:     "B",
		RhType:        "阴性",
		ComponentType: "血浆",
		CollectionTime: time.Date(2026, 5, 17, 8, 0, 0, 0, time.UTC),
	}

	card := cg.GenerateConveyorCard(alert, bloodProduct, nil, nil)

	if card.Status != "积压" {
		t.Errorf("Status = %q, want 积压", card.Status)
	}
	if card.BreakNode != "库存管理" {
		t.Errorf("BreakNode = %q, want 库存管理", card.BreakNode)
	}
}

func TestGenerateConveyorCard_WithAnomalyPeriods(t *testing.T) {
	cg := NewCardGenerator()

	startTime := time.Date(2026, 5, 19, 8, 0, 0, 0, time.UTC)
	endTime := time.Date(2026, 5, 19, 9, 30, 0, 0, time.UTC)
	anomalyTemp := 10.0

	alert := models.ColdChainAlert{
		AlertID:   "ALERT-TEST-002",
		BagID:     "BAG-003",
		AlertType: models.AlertTypeChainBreak,
		Severity:  models.SeverityCritical,
		Details: models.AlertDetail{
			AnomalyStartTime: &startTime,
			AnomalyEndTime:   &endTime,
			AnomalyTempC:     &anomalyTemp,
			AnomalyLocation:  "运输箱",
			BreakNode:        "运输",
		},
	}

	bloodProduct := &models.BloodProduct{
		BagID:         "BAG-003",
		BloodType:     "AB",
		RhType:        "阳性",
		ComponentType: "血小板",
		CollectionTime: time.Date(2026, 5, 19, 6, 0, 0, 0, time.UTC),
	}

	card := cg.GenerateConveyorCard(alert, bloodProduct, nil, nil)

	if len(card.AnomalyPeriods) == 0 {
		t.Error("AnomalyPeriods should not be empty for chain break alert")
	}
	if card.BreakNode != "运输" {
		t.Errorf("BreakNode = %q, want 运输", card.BreakNode)
	}
}

func TestFormatConveyorCardSummary(t *testing.T) {
	cg := NewCardGenerator()

	card := models.ConveyorCard{
		BagID:         "BAG-TEST",
		BloodType:     "O",
		ComponentType: "全血",
		Status:        "正常",
		BreakNode:     "正常",
		OutboundTime:  time.Date(2026, 5, 19, 8, 0, 0, 0, time.UTC),
		AnomalyPeriods: []models.AnomalyPeriod{
			{
				StartTime:   time.Date(2026, 5, 19, 8, 30, 0, 0, time.UTC),
				EndTime:     time.Date(2026, 5, 19, 9, 0, 0, 0, time.UTC),
				DurationMin: 30,
				TempC:       8.0,
				Location:    "血库冰箱",
			},
		},
		Responsibility: "测试责任",
		Suggestion:     "测试建议",
	}

	summary := cg.FormatConveyorCardSummary(card)

	if !contains(summary, "BAG-TEST") {
		t.Errorf("Summary should contain BagID")
	}
	if !contains(summary, "断裂") && !contains(summary, "正常") {
		t.Errorf("Summary should contain status")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}