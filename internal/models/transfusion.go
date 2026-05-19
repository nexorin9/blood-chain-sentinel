package models

import "time"

// TransfusionStatus 输注状态
type TransfusionStatus string

const (
	TransfusionStatusPending   TransfusionStatus = "pending"    // 待执行
	TransfusionStatusRunning   TransfusionStatus = "running"    // 执行中
	TransfusionStatusCompleted TransfusionStatus = "completed"  // 已完成
	TransfusionStatusCancelled TransfusionStatus = "cancelled" // 已取消
)

// TransfusionExecution 输注执行记录（来自HIS）
type TransfusionExecution struct {
	BagID      string            `json:"bag_id"`       // 血袋编号
	PatientID  string            `json:"patient_id"`   // 患者ID
	NurseID    string            `json:"nurse_id"`     // 护士ID
	DeptCode   string            `json:"dept_code"`    // 科室代码
	DeptName   string            `json:"dept_name"`    // 科室名称
	StartTime  time.Time         `json:"start_time"`   // 开始时间
	EndTime    time.Time         `json:"end_time"`     // 结束时间
	Status     TransfusionStatus `json:"status"`       // 状态
	Location   string            `json:"location"`     // 执行地点
	DoctorID   string            `json:"doctor_id"`    // 开嘱医生ID
	OrderNo    string            `json:"order_no"`     // 医嘱编号
}

// IsCompleted 检查输注是否已完成
func (te *TransfusionExecution) IsCompleted() bool {
	return te.Status == TransfusionStatusCompleted
}