package his

import "time"

// HisReader HIS数据读取接口
type HisReader interface {
	// ReadTransfusionRecords 读取输注执行记录
	ReadTransfusionRecords() ([]TransfusionRecord, error)
	// Close 关闭资源
	Close() error
}

// TransfusionRecord 输注执行记录（来自HIS）
type TransfusionRecord struct {
	ExecutionID string    `json:"execution_id"` // 执行记录ID
	BagID       string    `json:"bag_id"`       // 血袋编号
	PatientID   string    `json:"patient_id"`   // 患者ID
	NurseID     string    `json:"nurse_id"`     // 护士ID
	DeptCode    string    `json:"dept_code"`    // 科室代码
	DeptName    string    `json:"dept_name"`     // 科室名称
	StartTime   time.Time `json:"start_time"`   // 开始时间
	EndTime     time.Time `json:"end_time"`     // 结束时间
	Status      string    `json:"status"`       // 状态: pending, running, completed, cancelled
	Location    string    `json:"location"`     // 执行地点
	DoctorID    string    `json:"doctor_id"`    // 开嘱医生ID
	OrderNo     string    `json:"order_no"`     // 医嘱编号
}

// IsCompleted 检查输注是否已完成
func (tr *TransfusionRecord) IsCompleted() bool {
	return tr.Status == "completed"
}

// IsPending 检查输注是否待执行
func (tr *TransfusionRecord) IsPending() bool {
	return tr.Status == "pending"
}

// IsRunning 检查输注是否执行中
func (tr *TransfusionRecord) IsRunning() bool {
	return tr.Status == "running"
}

// IsCancelled 检查输注是否已取消
func (tr *TransfusionRecord) IsCancelled() bool {
	return tr.Status == "cancelled"
}