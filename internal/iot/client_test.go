package iot

import (
	"context"
	"os"
	"testing"
	"time"

	"blood-chain-sentinel/internal/models"
)

func TestJSONFileReader_ReadTemperatureRecords(t *testing.T) {
	// 使用实际的示例数据文件（从 internal/iot/ 到 blood-chain-sentinel/data/）
	reader := NewJSONFileReader("../../data/sample_temperature_records.json")

	records, err := reader.ReadTemperatureRecords(context.Background())
	if err != nil {
		t.Fatalf("读取温度记录失败: %v", err)
	}

	if len(records) == 0 {
		t.Error("期望读取到温度记录，但实际为空")
	}

	// 验证第一条记录
	if records[0].BagID == "" {
		t.Error("血袋编号不能为空")
	}
	if records[0].Timestamp.IsZero() {
		t.Error("时间戳不能为空")
	}
}

func TestJSONFileReader_EmptyFile(t *testing.T) {
	reader := NewJSONFileReader("data/empty.json")

	// 创建临时空文件
	tmpFile, err := os.CreateTemp("", "empty*.json")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	reader = NewJSONFileReader(tmpFile.Name())

	_, err = reader.ReadTemperatureRecords(context.Background())
	if err != nil {
		t.Logf("空文件返回错误（预期行为）: %v", err)
	}
}

func TestValidateTemperatureRecord(t *testing.T) {
	tests := []struct {
		name    string
		record  models.TemperatureRecord
		wantErr bool
	}{
		{
			name: "正常记录",
			record: models.TemperatureRecord{
				BagID:     "BAG001",
				Timestamp: time.Now(),
				TempC:     4.5,
				Location:  "血库冷藏区A1",
			},
			wantErr: false,
		},
		{
			name: "空血袋编号",
			record: models.TemperatureRecord{
				BagID:     "",
				Timestamp: time.Now(),
				TempC:     4.5,
				Location:  "血库冷藏区A1",
			},
			wantErr: true,
		},
		{
			name: "温度超范围",
			record: models.TemperatureRecord{
				BagID:     "BAG001",
				Timestamp: time.Now(),
				TempC:     60.0,
				Location:  "血库冷藏区A1",
			},
			wantErr: true,
		},
		{
			name: "温度过低",
			record: models.TemperatureRecord{
				BagID:     "BAG001",
				Timestamp: time.Now(),
				TempC:     -60.0,
				Location:  "血库冷藏区A1",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTemperatureRecord(&tt.record)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateTemperatureRecord() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateTemperatureRecords(t *testing.T) {
	records := []models.TemperatureRecord{
		{BagID: "BAG001", Timestamp: time.Now(), TempC: 4.5, Location: "血库"},
		{BagID: "", Timestamp: time.Now(), TempC: 4.5, Location: "血库"}, // 无效
		{BagID: "BAG002", Timestamp: time.Now(), TempC: 55.0, Location: "血库"}, // 无效
	}

	errs := ValidateTemperatureRecords(records)
	if len(errs) != 2 {
		t.Errorf("期望 2 个错误，实际得到 %d 个", len(errs))
	}
}

func TestMockHttpApiReader(t *testing.T) {
	records := []models.TemperatureRecord{
		{BagID: "BAG001", Timestamp: time.Now(), TempC: 4.5, Location: "血库"},
	}

	reader := NewMockHttpApiReader(records, nil)

	got, err := reader.ReadTemperatureRecords(context.Background())
	if err != nil {
		t.Fatalf("模拟读取失败: %v", err)
	}

	if len(got) != 1 {
		t.Errorf("期望 1 条记录，实际得到 %d 条", len(got))
	}
}

func TestMockHttpApiReader_Error(t *testing.T) {
	reader := NewMockHttpApiReader(nil, context.DeadlineExceeded)

	_, err := reader.ReadTemperatureRecords(context.Background())
	if err == nil {
		t.Error("期望返回错误，但实际为 nil")
	}
}

func TestBufferIoTReader(t *testing.T) {
	buffer := []byte(`[
		{"bag_id":"BAG001","timestamp":"2024-01-15T08:00:00Z","temp_c":4.5,"location":"血库冷藏区A1"},
		{"bag_id":"BAG001","timestamp":"2024-01-15T09:30:00Z","temp_c":5.2,"location":"血库冷藏区A1"}
	]`)

	reader := NewBufferIoTReader(buffer, nil)

	records, err := reader.ReadTemperatureRecords(context.Background())
	if err != nil {
		t.Fatalf("缓冲区读取失败: %v", err)
	}

	if len(records) != 2 {
		t.Errorf("期望 2 条记录，实际得到 %d 条", len(records))
	}
}

func TestBufferIoTReader_Error(t *testing.T) {
	buffer := []byte(`invalid json`)

	reader := NewBufferIoTReader(buffer, nil)

	_, err := reader.ReadTemperatureRecords(context.Background())
	if err == nil {
		t.Error("期望返回 JSON 解析错误，但实际为 nil")
	}
}

func TestIoTClient_FetchWithFallback(t *testing.T) {
	client := NewIoTClient("", 5*time.Second)

	records, err := client.FetchWithFallback(context.Background())
	if err != nil {
		t.Fatalf("获取温度记录失败: %v", err)
	}

	if len(records) == 0 {
		t.Error("期望读取到温度记录，但实际为空")
	}
}

func TestIoTClient_GetDistinctBagIDs(t *testing.T) {
	client := NewIoTClient("", 5*time.Second)

	bagIDs, err := client.GetDistinctBagIDs()
	if err != nil {
		t.Fatalf("获取血袋编号列表失败: %v", err)
	}

	if len(bagIDs) == 0 {
		t.Error("期望获取到血袋编号，但实际为空")
	}

	// 检查是否有重复
	seen := make(map[string]bool)
	for _, id := range bagIDs {
		if seen[id] {
			t.Errorf("血袋编号 %s 重复", id)
		}
		seen[id] = true
	}
}

func TestIoTClient_GetDistinctLocations(t *testing.T) {
	client := NewIoTClient("", 5*time.Second)

	locations, err := client.GetDistinctLocations()
	if err != nil {
		t.Fatalf("获取位置列表失败: %v", err)
	}

	if len(locations) == 0 {
		t.Error("期望获取到位置列表，但实际为空")
	}
}

func TestIoTClient_GetTemperatureByBagID(t *testing.T) {
	client := NewIoTClient("", 5*time.Second)

	records, err := client.GetTemperatureByBagID("BAG001")
	if err != nil {
		t.Fatalf("按血袋编号筛选失败: %v", err)
	}

	// 验证所有记录的 BagID 都是 BAG001
	for _, rec := range records {
		if rec.BagID != "BAG001" {
			t.Errorf("期望 BagID 为 BAG001，实际为 %s", rec.BagID)
		}
	}
}

func TestParseIoTResponse(t *testing.T) {
	// 测试标准响应格式
	data := []byte(`{
		"code": 0,
		"message": "success",
		"data": [
			{"bag_id":"BAG001","timestamp":"2024-01-15T08:00:00Z","temp_c":4.5,"location":"血库"}
		]
	}`)

	records, err := ParseIoTResponse(data)
	if err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}

	if len(records) != 1 {
		t.Errorf("期望 1 条记录，实际得到 %d 条", len(records))
	}
}

func TestParseIoTResponse_Error(t *testing.T) {
	// 测试错误响应
	data := []byte(`{
		"code": 500,
		"message": "internal error",
		"data": null
	}`)

	_, err := ParseIoTResponse(data)
	if err == nil {
		t.Error("期望返回错误，但实际为 nil")
	}
}

func TestCreateTestJSONRequest(t *testing.T) {
	records := []models.TemperatureRecord{
		{BagID: "BAG001", Timestamp: time.Now(), TempC: 4.5, Location: "血库"},
	}

	data, err := CreateTestJSONRequest(records)
	if err != nil {
		t.Fatalf("创建测试 JSON 请求失败: %v", err)
	}

	if len(data) == 0 {
		t.Error("期望生成 JSON 数据，但实际为空")
	}
}

func TestParseTemperatureRecords(t *testing.T) {
	data := []byte(`[
		{"bag_id":"BAG001","timestamp":"2024-01-15T08:00:00Z","temp_c":4.5,"location":"血库"}
	]`)

	records, err := ParseTemperatureRecords(data)
	if err != nil {
		t.Fatalf("解析温度记录失败: %v", err)
	}

	if len(records) != 1 {
		t.Errorf("期望 1 条记录，实际得到 %d 条", len(records))
	}
}