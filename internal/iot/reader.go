package iot

import (
	"context"

	"blood-chain-sentinel/internal/models"
)

// IoTReader 温度数据读取器接口
type IoTReader interface {
	// ReadTemperatureRecords 读取温度记录列表
	ReadTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error)
	// Close 关闭资源
	Close() error
}