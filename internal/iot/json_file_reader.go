package iot

import (
	"context"
	"encoding/json"
	"os"

	"blood-chain-sentinel/internal/models"
)

// JSONFileReader 从本地 JSON 文件读取温度数据
type JSONFileReader struct {
	filePath string
}

// NewJSONFileReader 创建 JSON 文件读取器
func NewJSONFileReader(filePath string) *JSONFileReader {
	return &JSONFileReader{
		filePath: filePath,
	}
}

// ReadTemperatureRecords 从 JSON 文件读取温度记录
func (r *JSONFileReader) ReadTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, err
	}

	var records []models.TemperatureRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}

	// 过滤时间戳在指定上下文时间范围内的记录
	var filtered []models.TemperatureRecord
	for _, rec := range records {
		select {
		case <-ctx.Done():
			return filtered, ctx.Err()
		default:
			// 校验时间戳格式
			if rec.Timestamp.IsZero() {
				continue
			}
			// 校验温度数值范围（-50°C 到 +50°C 合理范围）
			if rec.TempC < -50 || rec.TempC > 50 {
				continue
			}
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// Close 关闭资源（JSON 文件读取器无需关闭）
func (r *JSONFileReader) Close() error {
	return nil
}

// Ensure JSONFileReader 实现了 IoTReader 接口
var _ IoTReader = (*JSONFileReader)(nil)