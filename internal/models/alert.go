package models

import "time"

// AlertType 告警类型
type AlertType string

const (
	AlertTypeChainBreak      AlertType = "chain_break"      // 冷链断裂：温度异常但血袋仍被输注
	AlertTypeTemperatureAnomaly AlertType = "temp_anomaly" // 温度异常
	AlertTypeStockpileRisk   AlertType = "stockpile_risk"  // 库存积压风险：出库后超N小时未执行
)

// Severity 严重程度
type Severity string

const (
	SeverityCritical Severity = "critical" // 严重：冷链断裂
	SeverityWarning  Severity = "warning"  // 警告：温度异常
	SeverityInfo     Severity = "info"     // 提示：库存积压
)

// ColdChainAlert 冷链告警事件
type ColdChainAlert struct {
	AlertID      string      `json:"alert_id"`      // 告警ID
	BagID        string      `json:"bag_id"`        // 血袋编号
	AlertType    AlertType   `json:"alert_type"`    // 告警类型
	Severity     Severity    `json:"severity"`      // 严重程度
	TriggeredAt  time.Time   `json:"triggered_at"`  // 触发时间
	Details      AlertDetail `json:"details"`       // 告警详情
	RawData      interface{} `json:"raw_data"`      // 原始数据（用于调试）
	Resolved     bool        `json:"resolved"`      // 是否已解决
	ResolvedAt   *time.Time  `json:"resolved_at"`   // 解决时间
}

// AlertDetail 告警详情
type AlertDetail struct {
	AnomalyStartTime   *time.Time `json:"anomaly_start_time"`    // 异常开始时间
	AnomalyEndTime     *time.Time `json:"anomaly_end_time"`      // 异常结束时间
	AnomalyTempC       *float64   `json:"anomaly_temp_c"`        // 异常温度
	AnomalyLocation    string     `json:"anomaly_location"`     // 异常位置
	BreakNode          string     `json:"break_node"`            // 断裂节点：血库/运输/病区
	ResponsibilityDept string     `json:"responsibility_dept"`    // 责任科室
	TransfusionTime     *time.Time `json:"transfusion_time"`      // 输注执行时间（如有）
	Suggestion         string     `json:"suggestion"`            // 建议动作
}