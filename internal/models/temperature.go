package models

import "time"

// TemperatureRecord 温度记录（来自IoT温度监控设备）
type TemperatureRecord struct {
	BagID     string    `json:"bag_id"`     // 血袋编号
	Timestamp time.Time `json:"timestamp"`  // 记录时间
	TempC     float64   `json:"temp_c"`     // 温度（摄氏度）
	Location  string    `json:"location"`   // 位置：血库冰箱/运输箱/病区冰箱
}

// IsAbnormal 根据血液成分类型判断温度是否异常
func (t *TemperatureRecord) IsAbnormal(componentType string) bool {
	threshold, ok := BloodComponentThresholds[componentType]
	if !ok {
		return false
	}
	return t.TempC < threshold.MinTemp || t.TempC > threshold.MaxTemp
}