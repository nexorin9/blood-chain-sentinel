package models

import "time"

// ConveyorCard 冷链传导卡
// 记录血袋从出库到输注全流程的温度传导轨迹，标注异常节点和责任方
type ConveyorCard struct {
	BagID           string              `json:"bag_id"`            // 血袋编号
	BloodType       string              `json:"blood_type"`        // 血型
	ComponentType   string              `json:"component_type"`    // 血液成分
	PatientID       string              `json:"patient_id"`        // 患者ID
	PatientName     string              `json:"patient_name"`      // 患者姓名（脱敏）
	Department      string              `json:"department"`        // 输注科室
	OutboundTime    time.Time           `json:"outbound_time"`     // 出库时间
	TransfusionTime *time.Time          `json:"transfusion_time"`  // 输注时间（如果已完成）
	AnomalyPeriods  []AnomalyPeriod     `json:"anomaly_periods"`   // 异常温度时段列表
	BreakNode       string              `json:"break_node"`        // 断裂节点：血库/运输/病区
	Responsibility  string              `json:"responsibility"`     // 责任提示
	Suggestion      string              `json:"suggestion"`        // 建议动作
	Status          string              `json:"status"`            // 状态：正常/断裂/积压
	GeneratedAt     time.Time           `json:"generated_at"`      // 生成时间
}

// AnomalyPeriod 异常温度时段
type AnomalyPeriod struct {
	StartTime   time.Time `json:"start_time"`   // 开始时间
	EndTime     time.Time `json:"end_time"`     // 结束时间
	DurationMin int      `json:"duration_min"` // 持续时长（分钟）
	TempC       float64   `json:"temp_c"`       // 异常温度
	Location    string    `json:"location"`     // 异常位置
	BreakNode   string    `json:"break_node"`   // 对应责任节点
}