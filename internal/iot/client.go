package iot

import (
	"context"
	"fmt"
	"time"

	"blood-chain-sentinel/internal/models"
)

// IoTClient 物联网温度数据客户端
type IoTClient struct {
	apiURL    string
	timeout   time.Duration
	reader    IoTReader
	records   []models.TemperatureRecord // 内存缓存
}

// NewIoTClient 创建 IoT 客户端
func NewIoTClient(apiURL string, timeout time.Duration) *IoTClient {
	return &IoTClient{
		apiURL:  apiURL,
		timeout: timeout,
	}
}

// UseReader 设置使用指定的读取器
func (c *IoTClient) UseReader(reader IoTReader) {
	c.reader = reader
}

// FetchTemperatureRecords 获取温度记录（优先使用配置的读取器）
func (c *IoTClient) FetchTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error) {
	reader := c.getReader()
	return reader.ReadTemperatureRecords(ctx)
}

// getReader 获取读取器实例
func (c *IoTClient) getReader() IoTReader {
	if c.reader != nil {
		return c.reader
	}

	// 默认根据是否配置了 API URL 选择读取器
	if c.apiURL != "" {
		return NewHttpApiReader(c.apiURL, c.timeout)
	}

	// 降级到 JSON 文件读取器（使用相对于 internal/iot/ 的路径）
	return NewJSONFileReader(DefaultDataPath)
}

// DefaultDataPath 默认数据文件路径（相对于 internal/iot/ 目录）
const DefaultDataPath = "../../data/sample_temperature_records.json"

// FetchWithFallback 获取温度记录，失败时降级到文件
func (c *IoTClient) FetchWithFallback(ctx context.Context) ([]models.TemperatureRecord, error) {
	records, err := c.FetchTemperatureRecords(ctx)
	if err == nil {
		return records, nil
	}

	// 降级到 JSON 文件（使用相对于 internal/iot/ 的路径）
	reader := NewJSONFileReader(DefaultDataPath)
	fallbackRecords, fallbackErr := reader.ReadTemperatureRecords(ctx)
	if fallbackErr != nil {
		return nil, fmt.Errorf("主数据源失败: %w, 降级数据源也失败: %v", err, fallbackErr)
	}

	return fallbackRecords, nil
}

// GetRecords 获取内存缓存的温度记录
func (c *IoTClient) GetRecords() []models.TemperatureRecord {
	return c.records
}

// UpdateCache 更新内存缓存
func (c *IoTClient) UpdateCache(records []models.TemperatureRecord) {
	c.records = records
}

// GetTemperatureByBagID 根据血袋编号筛选温度记录
func (c *IoTClient) GetTemperatureByBagID(bagID string) ([]models.TemperatureRecord, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	var filtered []models.TemperatureRecord
	for _, rec := range records {
		if rec.BagID == bagID {
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// GetTemperatureByTimeRange 根据时间范围筛选温度记录
func (c *IoTClient) GetTemperatureByTimeRange(start, end time.Time) ([]models.TemperatureRecord, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	var filtered []models.TemperatureRecord
	for _, rec := range records {
		if rec.Timestamp.After(start) && rec.Timestamp.Before(end) {
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// GetTemperatureByLocation 根据位置筛选温度记录
func (c *IoTClient) GetTemperatureByLocation(location string) ([]models.TemperatureRecord, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	var filtered []models.TemperatureRecord
	for _, rec := range records {
		if rec.Location == location {
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// GetAbnormalTemperatures 获取所有异常温度记录
func (c *IoTClient) GetAbnormalTemperatures(componentType string) ([]models.TemperatureRecord, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	var filtered []models.TemperatureRecord
	for _, rec := range records {
		if rec.IsAbnormal(componentType) {
			filtered = append(filtered, rec)
		}
	}

	return filtered, nil
}

// GetDistinctBagIDs 获取所有不同的血袋编号
func (c *IoTClient) GetDistinctBagIDs() ([]string, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var bagIDs []string
	for _, rec := range records {
		if _, ok := seen[rec.BagID]; !ok {
			seen[rec.BagID] = struct{}{}
			bagIDs = append(bagIDs, rec.BagID)
		}
	}

	return bagIDs, nil
}

// GetDistinctLocations 获取所有不同的位置
func (c *IoTClient) GetDistinctLocations() ([]string, error) {
	records, err := c.FetchWithFallback(context.Background())
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var locations []string
	for _, rec := range records {
		if _, ok := seen[rec.Location]; !ok {
			seen[rec.Location] = struct{}{}
			locations = append(locations, rec.Location)
		}
	}

	return locations, nil
}

// Close 关闭客户端
func (c *IoTClient) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}

// Ensure IoTClient 实现了 IoTReader 接口的部分方法
var _ interface {
	FetchTemperatureRecords(ctx context.Context) ([]models.TemperatureRecord, error)
	Close() error
} = (*IoTClient)(nil)