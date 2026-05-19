package iot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"blood-chain-sentinel/internal/models"
)

// HttpApiReader 通过 HTTP API 读取温度数据
type HttpApiReader struct {
	apiURL    string
	httpClient *http.Client
	timeout   time.Duration
}

// NewHttpApiReader 创建 HTTP API 读取器
func NewHttpApiReader(apiURL string, timeout time.Duration) *HttpApiReader {
	return &HttpApiReader{
		apiURL: apiURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// ReadTemperatureRecords 通过 HTTP GET 请求读取温度记录
func (r *HttpApiReader) ReadTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求IoT API失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("IoT API返回错误状态码 %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %w", err)
	}

	var records []models.TemperatureRecord
	if err := json.Unmarshal(body, &records); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %w", err)
	}

	return records, nil
}

// Close 关闭 HTTP 客户端
func (r *HttpApiReader) Close() error {
	return nil
}

// Ensure HttpApiReader 实现了 IoTReader 接口
var _ IoTReader = (*HttpApiReader)(nil)

// MockHttpApiReader 用于测试的模拟 HTTP API 读取器
type MockHttpApiReader struct {
	records []models.TemperatureRecord
	err     error
}

// NewMockHttpApiReader 创建模拟读取器
func NewMockHttpApiReader(records []models.TemperatureRecord, err error) *MockHttpApiReader {
	return &MockHttpApiReader{
		records: records,
		err:     err,
	}
}

// ReadTemperatureRecords 返回预设的温度记录
func (m *MockHttpApiReader) ReadTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.records, nil
}

// Close 无需关闭
func (m *MockHttpApiReader) Close() error {
	return nil
}

// Ensure MockHttpApiReader 实现了 IoTReader 接口
var _ IoTReader = (*MockHttpApiReader)(nil)

// BufferIoTReader 从字节缓冲区读取温度数据（用于测试）
type BufferIoTReader struct {
	buffer []byte
	err    error
}

// NewBufferIoTReader 创建缓冲区读取器
func NewBufferIoTReader(buffer []byte, err error) *BufferIoTReader {
	return &BufferIoTReader{
		buffer: buffer,
		err:    err,
	}
}

// ReadTemperatureRecords 从缓冲区解析温度记录
func (b *BufferIoTReader) ReadTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error) {
	if b.err != nil {
		return nil, b.err
	}

	var records []models.TemperatureRecord
	if err := json.Unmarshal(b.buffer, &records); err != nil {
		return nil, err
	}

	return records, nil
}

// Close 无需关闭
func (b *BufferIoTReader) Close() error {
	return nil
}

// Ensure BufferIoTReader 实现了 IoTReader 接口
var _ IoTReader = (*BufferIoTReader)(nil)

// Test helper: Create a valid JSON request body for testing
func CreateTestJSONRequest(records []models.TemperatureRecord) ([]byte, error) {
	return json.Marshal(records)
}

// Test helper: Parse temperature records from bytes
func ParseTemperatureRecords(data []byte) ([]models.TemperatureRecord, error) {
	var records []models.TemperatureRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

// ValidateTemperatureRecord 校验单条温度记录的合法性
func ValidateTemperatureRecord(record *models.TemperatureRecord) error {
	if record.BagID == "" {
		return fmt.Errorf("血袋编号不能为空")
	}
	if record.Timestamp.IsZero() {
		return fmt.Errorf("时间戳不能为空")
	}
	if record.TempC < -50 || record.TempC > 50 {
		return fmt.Errorf("温度值超出合理范围: %.1f°C", record.TempC)
	}
	if record.Location == "" {
		return fmt.Errorf("位置信息不能为空")
	}
	return nil
}

// ValidateTemperatureRecords 批量校验温度记录
func ValidateTemperatureRecords(records []models.TemperatureRecord) []error {
	var errs []error
	for i, rec := range records {
		if err := ValidateTemperatureRecord(&rec); err != nil {
			errs = append(errs, fmt.Errorf("记录[%d]: %w", i, err))
		}
	}
	return errs
}

// IoTResponse IoT API 标准响应格式
type IoTResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// ParseIoTResponse 解析标准 IoT API 响应
func ParseIoTResponse(data []byte) ([]models.TemperatureRecord, error) {
	var resp IoTResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}

	if resp.Code != 0 {
		return nil, fmt.Errorf("API错误: %s", resp.Message)
	}

	// 如果 data 已经是数组
	if records, ok := resp.Data.([]any); ok {
		var result []models.TemperatureRecord
		for _, r := range records {
			rec := models.TemperatureRecord{}
			recBytes, err := json.Marshal(r)
			if err != nil {
				continue
			}
			if err := json.Unmarshal(recBytes, &rec); err != nil {
				continue
			}
			result = append(result, rec)
		}
		return result, nil
	}

	return nil, fmt.Errorf("响应数据格式错误")
}

// CreateMockResponse 创建模拟 HTTP 响应
func CreateMockResponse(records []models.TemperatureRecord) *http.Response {
	respBody, _ := json.Marshal(records)
	return &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewReader(respBody)),
		Header:     make(http.Header),
	}
}