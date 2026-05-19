package models

import (
	"testing"
	"time"
)

func TestTemperatureRecord_IsAbnormal(t *testing.T) {
	tests := []struct {
		name         string
		tempC        float64
		componentType string
		want         bool
	}{
		{
			name:         "红细胞正常温度",
			tempC:        4.0,
			componentType: "红细胞",
			want:         false,
		},
		{
			name:         "红细胞低温异常",
			tempC:        1.5,
			componentType: "红细胞",
			want:         true,
		},
		{
			name:         "红细胞高温异常",
			tempC:        7.0,
			componentType: "红细胞",
			want:         true,
		},
		{
			name:         "血小板正常温度",
			tempC:        22.0,
			componentType: "血小板",
			want:         false,
		},
		{
			name:         "血小板低温异常",
			tempC:        18.0,
			componentType: "血小板",
			want:         true,
		},
		{
			name:         "血浆正常温度",
			tempC:        -20.0,
			componentType: "血浆",
			want:         false,
		},
		{
			name:         "血浆高温异常",
			tempC:        -15.0,
			componentType: "血浆",
			want:         true,
		},
		{
			name:         "未知成分类型",
			tempC:        100.0,
			componentType: "未知成分",
			want:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &TemperatureRecord{
				TempC: tt.tempC,
			}
			if got := tr.IsAbnormal(tt.componentType); got != tt.want {
				t.Errorf("IsAbnormal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBloodProduct_GetTemperatureThreshold(t *testing.T) {
	bp := &BloodProduct{
		StorageTempMin: 2.0,
		StorageTempMax: 6.0,
	}

	threshold := bp.GetTemperatureThreshold()
	if threshold.MinTemp != 2.0 || threshold.MaxTemp != 6.0 {
		t.Errorf("GetTemperatureThreshold() = %v, want {MinTemp: 2.0, MaxTemp: 6.0}", threshold)
	}
}

func TestTransfusionExecution_IsCompleted(t *testing.T) {
	tests := []struct {
		name   string
		status TransfusionStatus
		want   bool
	}{
		{
			name:   "已完成",
			status: TransfusionStatusCompleted,
			want:   true,
		},
		{
			name:   "执行中",
			status: TransfusionStatusRunning,
			want:   false,
		},
		{
			name:   "待执行",
			status: TransfusionStatusPending,
			want:   false,
		},
		{
			name:   "已取消",
			status: TransfusionStatusCancelled,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			te := &TransfusionExecution{Status: tt.status}
			if got := te.IsCompleted(); got != tt.want {
				t.Errorf("IsCompleted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetBreakNodeByLocation(t *testing.T) {
	tests := []struct {
		location string
		want     string
	}{
		{"血库冰箱", "血库"},
		{"运输箱", "运输"},
		{"病区冰箱", "病区"},
		{"护士站", "病区"},
		{"未知位置", "未知"},
	}

	for _, tt := range tests {
		t.Run(tt.location, func(t *testing.T) {
			if got := GetBreakNodeByLocation(tt.location); got != tt.want {
				t.Errorf("GetBreakNodeByLocation(%s) = %v, want %v", tt.location, got, tt.want)
			}
		})
	}
}

func TestBloodComponentThresholds(t *testing.T) {
	// 验证各血液成分阈值是否合理
	expectedThresholds := map[string]TemperatureThreshold{
		"红细胞":   {MinTemp: 2.0, MaxTemp: 6.0},
		"血浆":     {MinTemp: -25.0, MaxTemp: -18.0},
		"血小板":   {MinTemp: 20.0, MaxTemp: 24.0},
		"冷沉淀":   {MinTemp: -25.0, MaxTemp: -18.0},
		"全血":     {MinTemp: 2.0, MaxTemp: 6.0},
	}

	for component, expected := range expectedThresholds {
		got, ok := BloodComponentThresholds[component]
		if !ok {
			t.Errorf("BloodComponentThresholds missing component: %s", component)
			continue
		}
		if got.MinTemp != expected.MinTemp || got.MaxTemp != expected.MaxTemp {
			t.Errorf("BloodComponentThresholds[%s] = %v, want %v", component, got, expected)
		}
	}
}

func TestConveyorCard_Structure(t *testing.T) {
	now := time.Now()
	card := &ConveyorCard{
		BagID:         "BB20240101001",
		BloodType:     "A",
		ComponentType: "红细胞",
		PatientID:     "P001",
		OutboundTime:  now,
		AnomalyPeriods: []AnomalyPeriod{
			{
				StartTime:   now.Add(-1 * time.Hour),
				EndTime:     now.Add(-30 * time.Minute),
				DurationMin: 30,
				TempC:       8.5,
				Location:    "病区冰箱",
				BreakNode:   "病区",
			},
		},
		BreakNode:      "病区",
		Responsibility: "病区温度监控不到位",
		Suggestion:     "检查病区冰箱温控设备，加强护士输注前核查",
		Status:         "断裂",
		GeneratedAt:    now,
	}

	if card.BagID != "BB20240101001" {
		t.Errorf("ConveyorCard BagID = %v, want BB20240101001", card.BagID)
	}
	if len(card.AnomalyPeriods) != 1 {
		t.Errorf("ConveyorCard AnomalyPeriods count = %v, want 1", len(card.AnomalyPeriods))
	}
	if card.BreakNode != "病区" {
		t.Errorf("ConveyorCard BreakNode = %v, want 病区", card.BreakNode)
	}
}