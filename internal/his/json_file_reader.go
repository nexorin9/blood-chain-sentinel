package his

import (
	"encoding/json"
	"os"
)

// JSONFileReader 从本地JSON文件读取HIS输注记录
type JSONFileReader struct {
	filePath string
}

// NewJSONFileReader 创建JSON文件读取器
func NewJSONFileReader(filePath string) *JSONFileReader {
	return &JSONFileReader{filePath: filePath}
}

// ReadTransfusionRecords 从JSON文件读取输注记录
func (r *JSONFileReader) ReadTransfusionRecords() ([]TransfusionRecord, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, err
	}

	var records []TransfusionRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}

	// 校验记录
	for i := range records {
		if err := ValidateRecord(&records[i]); err != nil {
			return nil, err
		}
	}

	return records, nil
}

// Close 关闭资源（JSON文件不需要关闭，实现接口）
func (r *JSONFileReader) Close() error {
	return nil
}

// ValidateRecord 校验单条输注记录
func ValidateRecord(record *TransfusionRecord) error {
	if record.BagID == "" {
		return &ValidationError{Field: "bag_id", Message: "血袋编号不能为空"}
	}
	if record.StartTime.IsZero() {
		return &ValidationError{Field: "start_time", Message: "开始时间不能为空"}
	}
	if record.Status == "" {
		return &ValidationError{Field: "status", Message: "状态不能为空"}
	}
	validStatuses := map[string]bool{
		"pending":   true,
		"running":   true,
		"completed": true,
		"cancelled": true,
	}
	if !validStatuses[record.Status] {
		return &ValidationError{Field: "status", Message: "状态值无效，有效值: pending, running, completed, cancelled"}
	}
	return nil
}

// ValidationError 校验错误
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}