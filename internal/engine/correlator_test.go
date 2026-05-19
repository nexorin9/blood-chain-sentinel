package engine

import (
	"testing"
	"time"

	"blood-chain-sentinel/internal/models"
)

func TestMatchBloodBagToTransfusion(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			BloodType:     "A",
			RhType:        "+",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
		{
			BagID:         "BAG002",
			BloodType:     "B",
			RhType:        "+",
			ComponentType: "血浆",
			StorageTempMin: -25.0,
			StorageTempMax: -18.0,
		},
	}

	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			NurseID:   "N001",
			StartTime: time.Now().Add(-2 * time.Hour),
			EndTime:   time.Now().Add(-1 * time.Hour),
			Status:    models.TransfusionStatusCompleted,
		},
		{
			BagID:     "BAG001",
			PatientID: "P001",
			NurseID:   "N002",
			StartTime: time.Now().Add(-30 * time.Minute),
			EndTime:   time.Now().Add(-15 * time.Minute),
			Status:    models.TransfusionStatusCompleted,
		},
	}

	result := correlator.MatchBloodBagToTransfusion(bloodProducts, transfusions)

	// 验证 BAG001 匹配正确
	if match, ok := result["BAG001"]; ok {
		if match.BloodProduct == nil || match.BloodProduct.BagID != "BAG001" {
			t.Errorf("BAG001 blood product should match")
		}
		if len(match.Transfusions) != 2 {
			t.Errorf("BAG001 should have 2 transfusions, got %d", len(match.Transfusions))
		}
	} else {
		t.Errorf("BAG001 should exist in result")
	}

	// 验证 BAG002 匹配正确（只有血袋没有输注记录）
	if match, ok := result["BAG002"]; ok {
		if match.BloodProduct == nil || match.BloodProduct.BagID != "BAG002" {
			t.Errorf("BAG002 blood product should match")
		}
		if len(match.Transfusions) != 0 {
			t.Errorf("BAG002 should have 0 transfusions, got %d", len(match.Transfusions))
		}
	} else {
		t.Errorf("BAG002 should exist in result")
	}
}

func TestDetectTemperatureAnomaly_NormalChain(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 正常温度范围内的记录
	temperatureRecords := []models.TemperatureRecord{
		{BagID: "BAG001", Timestamp: time.Now().Add(-5 * time.Hour), TempC: 4.0, Location: "血库冰箱"},
		{BagID: "BAG001", Timestamp: time.Now().Add(-4 * time.Hour), TempC: 5.0, Location: "血库冰箱"},
		{BagID: "BAG001", Timestamp: time.Now().Add(-3 * time.Hour), TempC: 4.5, Location: "运输箱"},
		{BagID: "BAG001", Timestamp: time.Now().Add(-2 * time.Hour), TempC: 5.5, Location: "运输箱"},
		{BagID: "BAG001", Timestamp: time.Now().Add(-1 * time.Hour), TempC: 4.0, Location: "病区冰箱"},
	}

	anomalies := correlator.DetectTemperatureAnomaly(temperatureRecords, bloodProducts)

	// 正常链不应该有异常
	if len(anomalies) != 0 {
		t.Errorf("Normal chain should have 0 anomalies, got %d", len(anomalies))
	}
}

func TestDetectTemperatureAnomaly_BreakChain(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 包含异常温度的记录（温度超标）
	temperatureRecords := []models.TemperatureRecord{
		{BagID: "BAG001", Timestamp: time.Now().Add(-5 * time.Hour), TempC: 4.0, Location: "血库冰箱"},
		{BagID: "BAG001", Timestamp: time.Now().Add(-4 * time.Hour), TempC: 10.0, Location: "血库冰箱"}, // 超温
		{BagID: "BAG001", Timestamp: time.Now().Add(-3 * time.Hour), TempC: 11.0, Location: "血库冰箱"}, // 继续超温
		{BagID: "BAG001", Timestamp: time.Now().Add(-2 * time.Hour), TempC: 5.0, Location: "血库冰箱"},  // 恢复正常
		{BagID: "BAG001", Timestamp: time.Now().Add(-1 * time.Hour), TempC: 4.5, Location: "病区冰箱"},
	}

	anomalies := correlator.DetectTemperatureAnomaly(temperatureRecords, bloodProducts)

	// 应该有1个异常事件（连续超温时段）
	if len(anomalies) != 1 {
		t.Errorf("Should have 1 anomaly event, got %d", len(anomalies))
	}

	if anomalies[0].BagID != "BAG001" {
		t.Errorf("Anomaly BagID should be BAG001")
	}

	if anomalies[0].TempC != 10.0 {
		t.Errorf("Anomaly temp should be 10.0, got %f", anomalies[0].TempC)
	}

	if anomalies[0].BreakNode != "血库" {
		t.Errorf("Anomaly break node should be 血库, got %s", anomalies[0].BreakNode)
	}
}

func TestDetectChainBreak_BreakChain(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 异常温度记录
	anomalies := []AnomalyEvent{
		{
			BagID:       "BAG001",
			StartTime:   time.Now().Add(-3 * time.Hour),
			EndTime:     time.Now().Add(-2 * time.Hour),
			TempC:       10.0,
			Location:    "血库冰箱",
			BreakNode:   "血库",
			DurationMin: 60,
		},
	}

	// 在异常时段内执行的输注
	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-150 * time.Minute), // 在异常时段内
			EndTime:   time.Now().Add(-90 * time.Minute),
			Status:    models.TransfusionStatusCompleted,
			Location:  "病区",
		},
	}

	matchedBags := map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	}{
		"BAG001": {
			BloodProduct: &bloodProducts[0],
			Transfusions: transfusions,
		},
	}

	breaks := correlator.DetectChainBreak(anomalies, matchedBags)

	// 应该检测到1个断裂事件
	if len(breaks) != 1 {
		t.Errorf("Should detect 1 chain break, got %d", len(breaks))
	}

	if breaks[0].BreakNode != "血库" {
		t.Errorf("Break node should be 血库, got %s", breaks[0].BreakNode)
	}
}

func TestDetectChainBreak_NormalChain(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 异常温度记录
	anomalies := []AnomalyEvent{
		{
			BagID:       "BAG001",
			StartTime:   time.Now().Add(-3 * time.Hour),
			EndTime:     time.Now().Add(-2 * time.Hour),
			TempC:       10.0,
			Location:    "血库冰箱",
			BreakNode:   "血库",
			DurationMin: 60,
		},
	}

	// 在异常时段之后执行的输注（正常链）
	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-1 * time.Hour), // 异常时段之后
			EndTime:   time.Now().Add(-30 * time.Minute),
			Status:    models.TransfusionStatusCompleted,
			Location:  "病区",
		},
	}

	matchedBags := map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	}{
		"BAG001": {
			BloodProduct: &bloodProducts[0],
			Transfusions: transfusions,
		},
	}

	breaks := correlator.DetectChainBreak(anomalies, matchedBags)

	// 正常链不应该检测到断裂
	if len(breaks) != 0 {
		t.Errorf("Normal chain should have 0 breaks, got %d", len(breaks))
	}
}

func TestDetectUndeliveredBag_StockpileRisk(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 3小时前开始的待执行输注（超过阈值）
	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-3 * time.Hour),
			EndTime:   time.Now().Add(-150 * time.Minute),
			Status:    models.TransfusionStatusPending, // 未完成
		},
	}

	matchedBags := map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	}{
		"BAG001": {
			BloodProduct: &bloodProducts[0],
			Transfusions: transfusions,
		},
	}

	events := correlator.DetectUndeliveredBag(matchedBags, time.Now())

	// 应该检测到1个积压事件
	if len(events) != 1 {
		t.Errorf("Should detect 1 stockpile event, got %d", len(events))
	}

	if events[0].BagID != "BAG001" {
		t.Errorf("Event BagID should be BAG001")
	}

	if events[0].HoursElapsed < 2 {
		t.Errorf("HoursElapsed should be >= 2, got %d", events[0].HoursElapsed)
	}
}

func TestDetectUndeliveredBag_NoStockpile(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 30分钟前开始的待执行输注（未超过阈值）
	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-30 * time.Minute),
			EndTime:   time.Now().Add(-15 * time.Minute),
			Status:    models.TransfusionStatusPending,
		},
	}

	matchedBags := map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	}{
		"BAG001": {
			BloodProduct: &bloodProducts[0],
			Transfusions: transfusions,
		},
	}

	events := correlator.DetectUndeliveredBag(matchedBags, time.Now())

	// 不应该检测到积压事件
	if len(events) != 0 {
		t.Errorf("Should have 0 stockpile events, got %d", len(events))
	}
}

func TestDetectUndeliveredBag_CompletedTransfusion(t *testing.T) {
	correlator := NewCorrelator()

	bloodProducts := []models.BloodProduct{
		{
			BagID:         "BAG001",
			ComponentType: "红细胞",
			StorageTempMin: 2.0,
			StorageTempMax: 6.0,
		},
	}

	// 已完成的输注（正常使用的血袋）
	transfusions := []models.TransfusionExecution{
		{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-3 * time.Hour),
			EndTime:   time.Now().Add(-2 * time.Hour),
			Status:    models.TransfusionStatusCompleted,
		},
	}

	matchedBags := map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	}{
		"BAG001": {
			BloodProduct: &bloodProducts[0],
			Transfusions: transfusions,
		},
	}

	events := correlator.DetectUndeliveredBag(matchedBags, time.Now())

	// 已完成输注的血袋不应该检测为积压
	if len(events) != 0 {
		t.Errorf("Completed transfusion should have 0 stockpile events, got %d", len(events))
	}
}

func TestGenerateAlertFromBreak(t *testing.T) {
	correlator := NewCorrelator()

	breakEvent := ChainBreakEvent{
		BagID: "BAG001",
		AnomalyEvent: AnomalyEvent{
			BagID:       "BAG001",
			StartTime:   time.Now().Add(-3 * time.Hour),
			EndTime:     time.Now().Add(-2 * time.Hour),
			TempC:       10.0,
			Location:    "血库冰箱",
			BreakNode:   "血库",
			DurationMin: 60,
		},
		Transfusion: &models.TransfusionExecution{
			BagID:     "BAG001",
			PatientID: "P001",
			StartTime: time.Now().Add(-150 * time.Minute),
			EndTime:   time.Now().Add(-90 * time.Minute),
			Status:    models.TransfusionStatusCompleted,
		},
		BreakNode:  "血库",
		Suggestion: "建议：血库复查存储设备温度记录",
	}

	alert := correlator.GenerateAlertFromBreak(breakEvent)

	if alert.BagID != "BAG001" {
		t.Errorf("Alert BagID should be BAG001")
	}

	if alert.AlertType != models.AlertTypeChainBreak {
		t.Errorf("AlertType should be chain_break")
	}

	if alert.Severity != models.SeverityCritical {
		t.Errorf("Severity should be critical")
	}

	if alert.Details.BreakNode != "血库" {
		t.Errorf("Alert details BreakNode should be 血库")
	}

	if alert.Resolved {
		t.Errorf("Alert should not be resolved initially")
	}
}

func TestGenerateAlertFromAnomaly(t *testing.T) {
	correlator := NewCorrelator()

	anomaly := AnomalyEvent{
		BagID:       "BAG001",
		StartTime:   time.Now().Add(-2 * time.Hour),
		EndTime:     time.Now().Add(-1 * time.Hour),
		TempC:       10.0,
		Location:    "运输箱",
		BreakNode:   "运输",
		DurationMin: 60,
	}

	alert := correlator.GenerateAlertFromAnomaly(anomaly)

	if alert.AlertType != models.AlertTypeTemperatureAnomaly {
		t.Errorf("AlertType should be temp_anomaly")
	}

	if alert.Severity != models.SeverityWarning {
		t.Errorf("Severity should be warning")
	}
}

func TestGenerateAlertFromUndelivered(t *testing.T) {
	correlator := NewCorrelator()

	event := UndeliveredBagEvent{
		BagID:        "BAG001",
		HoursElapsed: 5,
		Suggestion:   "建议退回血库",
	}

	alert := correlator.GenerateAlertFromUndelivered(event)

	if alert.AlertType != models.AlertTypeStockpileRisk {
		t.Errorf("AlertType should be stockpile_risk")
	}

	if alert.Severity != models.SeverityInfo {
		t.Errorf("Severity should be info")
	}
}

func TestNewCorrelator(t *testing.T) {
	correlator := NewCorrelator()

	if correlator == nil {
		t.Errorf("NewCorrelator should not return nil")
	}

	if correlator.ChainBreakThresholdHours != DefaultChainBreakThresholdHours {
		t.Errorf("Default ChainBreakThresholdHours should be %d, got %d",
			DefaultChainBreakThresholdHours, correlator.ChainBreakThresholdHours)
	}
}
