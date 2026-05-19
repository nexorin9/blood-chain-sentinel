package his

import (
	"fmt"
	"time"
)

// HisClient HIS数据客户端
type HisClient struct {
	apiURL    string
	authToken string
	reader    HisReader
}

// NewHisClient 创建HIS客户端
// 优先使用API读取器，如果API失败则降级到JSON文件
func NewHisClient(apiURL string, authToken string, jsonFilePath string) *HisClient {
	client := &HisClient{
		apiURL:    apiURL,
		authToken: authToken,
	}

	// 优先使用HTTP API读取器
	if apiURL != "" {
		client.reader = NewHttpApiReader(apiURL, authToken)
	} else {
		// 降级到JSON文件
		client.reader = NewJSONFileReader(jsonFilePath)
	}

	return client
}

// NewHisClientWithReader 使用指定的读取器创建客户端
func NewHisClientWithReader(reader HisReader) *HisClient {
	return &HisClient{
		reader: reader,
	}
}

// FetchTransfusionRecords 获取输注记录
func (c *HisClient) FetchTransfusionRecords() ([]TransfusionRecord, error) {
	return c.reader.ReadTransfusionRecords()
}

// GetTransfusionByBagID 获取指定血袋的输注记录
func (c *HisClient) GetTransfusionByBagID(bagID string) ([]TransfusionRecord, error) {
	records, err := c.reader.ReadTransfusionRecords()
	if err != nil {
		return nil, err
	}

	var filtered []TransfusionRecord
	for _, r := range records {
		if r.BagID == bagID {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

// GetTransfusionByPatientID 获取指定患者的输注记录
func (c *HisClient) GetTransfusionByPatientID(patientID string) ([]TransfusionRecord, error) {
	records, err := c.reader.ReadTransfusionRecords()
	if err != nil {
		return nil, err
	}

	var filtered []TransfusionRecord
	for _, r := range records {
		if r.PatientID == patientID {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

// GetTransfusionByDeptCode 获取指定科室的输注记录
func (c *HisClient) GetTransfusionByDeptCode(deptCode string) ([]TransfusionRecord, error) {
	records, err := c.reader.ReadTransfusionRecords()
	if err != nil {
		return nil, err
	}

	var filtered []TransfusionRecord
	for _, r := range records {
		if r.DeptCode == deptCode {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

// GetCompletedTransfusions 获取已完成的输注记录
func (c *HisClient) GetCompletedTransfusions() ([]TransfusionRecord, error) {
	records, err := c.reader.ReadTransfusionRecords()
	if err != nil {
		return nil, err
	}

	var filtered []TransfusionRecord
	for _, r := range records {
		if r.IsCompleted() {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

// GetTransfusionsByTimeRange 获取指定时间范围内的输注记录
func (c *HisClient) GetTransfusionsByTimeRange(startTime, endTime time.Time) ([]TransfusionRecord, error) {
	records, err := c.reader.ReadTransfusionRecords()
	if err != nil {
		return nil, err
	}

	var filtered []TransfusionRecord
	for _, r := range records {
		if r.StartTime.After(startTime) && r.StartTime.Before(endTime) {
			filtered = append(filtered, r)
		}
	}
	return filtered, nil
}

// FetchWithFallback 尝试从API获取，失败时降级到JSON文件
func (c *HisClient) FetchWithFallback(jsonFilePath string) ([]TransfusionRecord, error) {
	// 如果有API URL，尝试API
	if c.apiURL != "" {
		apiReader := NewHttpApiReader(c.apiURL, c.authToken)
		records, err := apiReader.ReadTransfusionRecords()
		if err == nil {
			return records, nil
		}
		// API失败，打印警告并降级到文件
		fmt.Printf("HIS API读取失败，降级到JSON文件: %v\n", err)
	}

	// 降级到JSON文件
	fileReader := NewJSONFileReader(jsonFilePath)
	return fileReader.ReadTransfusionRecords()
}

// Close 关闭客户端
func (c *HisClient) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}