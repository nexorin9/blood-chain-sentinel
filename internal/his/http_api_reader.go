package his

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// HttpApiReader 通过HTTP API读取HIS输注记录
type HttpApiReader struct {
	apiURL    string
	client    *http.Client
	authToken string
}

// NewHttpApiReader 创建HTTP API读取器
func NewHttpApiReader(apiURL string, authToken string) *HttpApiReader {
	return &HttpApiReader{
		apiURL: apiURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		authToken: authToken,
	}
}

// HisApiResponse HIS API标准响应格式
type HisApiResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    []map[string]interface{} `json:"data"`
}

// ReadTransfusionRecords 通过HTTP GET请求读取输注记录
func (r *HttpApiReader) ReadTransfusionRecords() ([]TransfusionRecord, error) {
	req, err := http.NewRequest("GET", r.apiURL, nil)
	if err != nil {
		return nil, err
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	if r.authToken != "" {
		req.Header.Set("Authorization", "Bearer "+r.authToken)
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API返回错误状态码: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// 尝试解析标准响应格式
	var apiResp HisApiResponse
	if err := json.Unmarshal(body, &apiResp); err == nil && apiResp.Code == 0 {
		return parseTransfusionRecordsFromAPI(apiResp.Data)
	}

	// 尝试直接解析为数组
	var records []TransfusionRecord
	if err := json.Unmarshal(body, &records); err != nil {
		return nil, fmt.Errorf("解析输注记录失败: %v", err)
	}

	// 校验记录
	for i := range records {
		if err := ValidateRecord(&records[i]); err != nil {
			return nil, err
		}
	}

	return records, nil
}

// parseTransfusionRecordsFromAPI 从API响应数据解析输注记录
func parseTransfusionRecordsFromAPI(data []map[string]interface{}) ([]TransfusionRecord, error) {
	records := make([]TransfusionRecord, 0, len(data))
	for _, item := range data {
		record, err := parseTransfusionRecordFromMap(item)
		if err != nil {
			continue // 跳过无效记录
		}
		records = append(records, record)
	}
	return records, nil
}

// parseTransfusionRecordFromMap 从map解析输注记录
func parseTransfusionRecordFromMap(m map[string]interface{}) (TransfusionRecord, error) {
	record := TransfusionRecord{}

	if v, ok := m["execution_id"].(string); ok {
		record.ExecutionID = v
	}
	if v, ok := m["bag_id"].(string); ok {
		record.BagID = v
	}
	if v, ok := m["patient_id"].(string); ok {
		record.PatientID = v
	}
	if v, ok := m["nurse_id"].(string); ok {
		record.NurseID = v
	}
	if v, ok := m["dept_code"].(string); ok {
		record.DeptCode = v
	}
	if v, ok := m["dept_name"].(string); ok {
		record.DeptName = v
	}
	if v, ok := m["location"].(string); ok {
		record.Location = v
	}
	if v, ok := m["doctor_id"].(string); ok {
		record.DoctorID = v
	}
	if v, ok := m["order_no"].(string); ok {
		record.OrderNo = v
	}
	if v, ok := m["status"].(string); ok {
		record.Status = v
	}

	// 解析时间
	if v, ok := m["start_time"].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			record.StartTime = t
		}
	}
	if v, ok := m["end_time"].(string); ok {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			record.EndTime = t
		}
	}

	return record, nil
}

// Close 关闭资源
func (r *HttpApiReader) Close() error {
	return nil
}

// BuildQueryParams 构建查询参数
func BuildQueryParams(params map[string]string) string {
	if len(params) == 0 {
		return ""
	}
	values := url.Values{}
	for k, v := range params {
		values.Set(k, v)
	}
	return "?" + values.Encode()
}

// TransfusionQueryParams 输注记录查询参数
type TransfusionQueryParams struct {
	BagID     string // 血袋编号
	PatientID string // 患者ID
	DeptCode  string // 科室代码
	Status    string // 状态
	StartDate string // 开始日期 (YYYY-MM-DD)
	EndDate   string // 结束日期 (YYYY-MM-DD)
}

// ToQueryString 转换为查询字符串
func (p *TransfusionQueryParams) ToQueryString() string {
	var conditions []string
	if p.BagID != "" {
		conditions = append(conditions, "bag_id="+p.BagID)
	}
	if p.PatientID != "" {
		conditions = append(conditions, "patient_id="+p.PatientID)
	}
	if p.DeptCode != "" {
		conditions = append(conditions, "dept_code="+p.DeptCode)
	}
	if p.Status != "" {
		conditions = append(conditions, "status="+p.Status)
	}
	if p.StartDate != "" {
		conditions = append(conditions, "start_date="+p.StartDate)
	}
	if p.EndDate != "" {
		conditions = append(conditions, "end_date="+p.EndDate)
	}
	return strings.Join(conditions, "&")
}