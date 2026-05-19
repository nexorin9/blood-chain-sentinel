package his

import (
	"os"
	"testing"
	"time"
)

// MockJSONFileReader 用于测试的Mock读取器
type MockJSONFileReader struct {
	records []TransfusionRecord
	err     error
}

func (m *MockJSONFileReader) ReadTransfusionRecords() ([]TransfusionRecord, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.records, nil
}

func (m *MockJSONFileReader) Close() error {
	return nil
}

// TestJSONFileReaderRead 测试从JSON文件读取
func TestJSONFileReaderRead(t *testing.T) {
	// 创建临时测试文件
	testContent := `[
		{
			"execution_id": "TXN001",
			"bag_id": "BAG001",
			"patient_id": "PT110***2345",
			"nurse_id": "DEPT003***789",
			"start_time": "2024-01-15T11:00:00Z",
			"end_time": "2024-01-15T12:00:00Z",
			"status": "completed",
			"location": "3号病房护士站"
		}
	]`

	tmpFile, err := os.CreateTemp("", "test_transfusion_*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(testContent); err != nil {
		t.Fatalf("写入临时文件失败: %v", err)
	}
	tmpFile.Close()

	reader := NewJSONFileReader(tmpFile.Name())
	records, err := reader.ReadTransfusionRecords()
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}

	if len(records) != 1 {
		t.Errorf("期望1条记录，实际: %d", len(records))
	}

	if records[0].BagID != "BAG001" {
		t.Errorf("期望BagID=BAG001，实际: %s", records[0].BagID)
	}

	if records[0].Status != "completed" {
		t.Errorf("期望status=completed，实际: %s", records[0].Status)
	}
}

// TestJSONFileReaderEmpty 测试读取空文件
func TestJSONFileReaderEmpty(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "test_transfusion_empty_*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString("[]"); err != nil {
		t.Fatalf("写入临时文件失败: %v", err)
	}
	tmpFile.Close()

	reader := NewJSONFileReader(tmpFile.Name())
	records, err := reader.ReadTransfusionRecords()
	if err != nil {
		t.Fatalf("读取失败: %v", err)
	}

	if len(records) != 0 {
		t.Errorf("期望0条记录，实际: %d", len(records))
	}
}

// TestValidateRecord 测试记录校验
func TestValidateRecord(t *testing.T) {
	tests := []struct {
		name    string
		record  TransfusionRecord
		wantErr bool
	}{
		{
			name: "有效记录",
			record: TransfusionRecord{
				BagID:     "BAG001",
				StartTime: time.Now(),
				Status:    "completed",
			},
			wantErr: false,
		},
		{
			name: "空BagID",
			record: TransfusionRecord{
				BagID:     "",
				StartTime: time.Now(),
				Status:    "completed",
			},
			wantErr: true,
		},
		{
			name: "空开始时间",
			record: TransfusionRecord{
				BagID:     "BAG001",
				StartTime: time.Time{},
				Status:    "completed",
			},
			wantErr: true,
		},
		{
			name: "无效状态",
			record: TransfusionRecord{
				BagID:     "BAG001",
				StartTime: time.Now(),
				Status:    "invalid",
			},
			wantErr: true,
		},
		{
			name: "空状态",
			record: TransfusionRecord{
				BagID:     "BAG001",
				StartTime: time.Now(),
				Status:    "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateRecord(&tt.record)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateRecord() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestTransfusionRecordStatus 测试输注记录状态判断
func TestTransfusionRecordStatus(t *testing.T) {
	record := TransfusionRecord{
		BagID:  "BAG001",
		Status: "completed",
	}

	if !record.IsCompleted() {
		t.Error("期望IsCompleted()=true")
	}

	if record.IsPending() {
		t.Error("期望IsPending()=false")
	}

	record.Status = "pending"
	if !record.IsPending() {
		t.Error("期望IsPending()=true")
	}

	record.Status = "running"
	if !record.IsRunning() {
		t.Error("期望IsRunning()=true")
	}

	record.Status = "cancelled"
	if !record.IsCancelled() {
		t.Error("期望IsCancelled()=true")
	}
}

// TestHisClientGetTransfusionByBagID 测试按血袋编号查询
func TestHisClientGetTransfusionByBagID(t *testing.T) {
	mockReader := &MockJSONFileReader{
		records: []TransfusionRecord{
			{BagID: "BAG001", Status: "completed"},
			{BagID: "BAG001", Status: "completed"},
			{BagID: "BAG002", Status: "completed"},
		},
	}

	client := NewHisClientWithReader(mockReader)
	records, err := client.GetTransfusionByBagID("BAG001")
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("期望2条记录，实际: %d", len(records))
	}
}

// TestHisClientGetCompletedTransfusions 测试获取已完成的输注记录
func TestHisClientGetCompletedTransfusions(t *testing.T) {
	mockReader := &MockJSONFileReader{
		records: []TransfusionRecord{
			{BagID: "BAG001", Status: "completed"},
			{BagID: "BAG002", Status: "pending"},
			{BagID: "BAG003", Status: "completed"},
		},
	}

	client := NewHisClientWithReader(mockReader)
	records, err := client.GetCompletedTransfusions()
	if err != nil {
		t.Fatalf("查询失败: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("期望2条记录，实际: %d", len(records))
	}
}

// TestTransfusionQueryParamsToQueryString 测试查询参数转换
func TestTransfusionQueryParamsToQueryString(t *testing.T) {
	params := TransfusionQueryParams{
		BagID:     "BAG001",
		PatientID: "PT001",
		DeptCode:  "DEPT001",
		Status:    "completed",
		StartDate: "2024-01-01",
		EndDate:   "2024-01-31",
	}

	queryString := params.ToQueryString()
	expected := "bag_id=BAG001&patient_id=PT001&dept_code=DEPT001&status=completed&start_date=2024-01-01&end_date=2024-01-31"

	if queryString != expected {
		t.Errorf("期望查询字符串: %s，实际: %s", expected, queryString)
	}
}

// TestParseTransfusionRecordFromMap 测试从map解析输注记录
func TestParseTransfusionRecordFromMap(t *testing.T) {
	m := map[string]interface{}{
		"execution_id": "TXN001",
		"bag_id":        "BAG001",
		"patient_id":    "PT001",
		"nurse_id":      "N001",
		"dept_code":     "DEPT001",
		"dept_name":     "内科",
		"start_time":    "2024-01-15T11:00:00Z",
		"end_time":      "2024-01-15T12:00:00Z",
		"status":        "completed",
		"location":      "3号病房",
		"doctor_id":     "D001",
		"order_no":      "ORD001",
	}

	record, err := parseTransfusionRecordFromMap(m)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}

	if record.BagID != "BAG001" {
		t.Errorf("期望BagID=BAG001，实际: %s", record.BagID)
	}

	if record.PatientID != "PT001" {
		t.Errorf("期望PatientID=PT001，实际: %s", record.PatientID)
	}

	if record.Status != "completed" {
		t.Errorf("期望Status=completed，实际: %s", record.Status)
	}
}