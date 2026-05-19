package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"blood-chain-sentinel/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

// AlertStore 告警存储模块
type AlertStore struct {
	db *sql.DB
}

// NewAlertStore 创建告警存储实例
func NewAlertStore(dbPath string) (*AlertStore, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	store := &AlertStore{db: db}
	if err := store.InitDB(); err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %w", err)
	}

	return store, nil
}

// InitDB 初始化数据库表
func (s *AlertStore) InitDB() error {
	schema := `
	CREATE TABLE IF NOT EXISTS alerts (
		id TEXT PRIMARY KEY,
		bag_id TEXT NOT NULL,
		alert_type TEXT NOT NULL,
		severity TEXT NOT NULL,
		triggered_at TEXT NOT NULL,
		details TEXT NOT NULL,
		raw_data TEXT,
		resolved INTEGER DEFAULT 0,
		resolved_at TEXT,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_alerts_bag_id ON alerts(bag_id);
	CREATE INDEX IF NOT EXISTS idx_alerts_alert_type ON alerts(alert_type);
	CREATE INDEX IF NOT EXISTS idx_alerts_severity ON alerts(severity);
	CREATE INDEX IF NOT EXISTS idx_alerts_triggered_at ON alerts(triggered_at);

	CREATE TABLE IF NOT EXISTS conveyor_cards (
		bag_id TEXT PRIMARY KEY,
		blood_type TEXT,
		component_type TEXT,
		patient_id TEXT,
		patient_name TEXT,
		department TEXT,
		outbound_time TEXT,
		transfusion_time TEXT,
		anomaly_periods TEXT,
		break_node TEXT,
		responsibility TEXT,
		suggestion TEXT,
		status TEXT,
		generated_at TEXT,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

// SaveAlert 保存告警
func (s *AlertStore) SaveAlert(alert *models.ColdChainAlert) (string, error) {
	detailsJSON, err := json.Marshal(alert.Details)
	if err != nil {
		return "", fmt.Errorf("序列化告警详情失败: %w", err)
	}

	rawDataJSON, err := json.Marshal(alert.RawData)
	if err != nil {
		return "", fmt.Errorf("序列化原始数据失败: %w", err)
	}

	// 生成 ID
	if alert.AlertID == "" {
		alert.AlertID = fmt.Sprintf("ALT%d", time.Now().UnixNano())
	}

	query := `
	INSERT INTO alerts (id, bag_id, alert_type, severity, triggered_at, details, raw_data, resolved, resolved_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err = s.db.Exec(query,
		alert.AlertID,
		alert.BagID,
		string(alert.AlertType),
		string(alert.Severity),
		alert.TriggeredAt.Format(time.RFC3339),
		string(detailsJSON),
		string(rawDataJSON),
		0,
		nil,
	)
	if err != nil {
		return "", fmt.Errorf("插入告警失败: %w", err)
	}

	// 同时保存传导卡
	s.SaveConveyorCard(alert)

	return alert.AlertID, nil
}

// SaveConveyorCard 保存传导卡
func (s *AlertStore) SaveConveyorCard(alert *models.ColdChainAlert) error {
	if alert.BagID == "" {
		return nil
	}

	var anomalyPeriodsJSON string
	if alert.Details.AnomalyStartTime != nil {
		periods := []models.AnomalyPeriod{
			{
				StartTime: *alert.Details.AnomalyStartTime,
				EndTime:   *alert.Details.AnomalyEndTime,
				TempC:     *alert.Details.AnomalyTempC,
				Location:  alert.Details.AnomalyLocation,
				BreakNode: alert.Details.BreakNode,
			},
		}
		data, _ := json.Marshal(periods)
		anomalyPeriodsJSON = string(data)
	}

	query := `
	INSERT OR REPLACE INTO conveyor_cards (bag_id, blood_type, component_type, patient_id, patient_name, department,
		outbound_time, transfusion_time, anomaly_periods, break_node, responsibility, suggestion, status, generated_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`
	_, err := s.db.Exec(query,
		alert.BagID,
		"", // blood_type - 从 blood_product 获取
		"", // component_type
		"", // patient_id
		"", // patient_name
		"", // department
		"", // outbound_time
		alert.Details.TransfusionTime,
		anomalyPeriodsJSON,
		alert.Details.BreakNode,
		alert.Details.ResponsibilityDept,
		alert.Details.Suggestion,
		"断裂",
		time.Now().Format(time.RFC3339),
	)
	return err
}

// GetAlerts 获取告警列表
func (s *AlertStore) GetAlerts(alertType, severity, bagID string, limit, offset int) ([]models.ColdChainAlert, error) {
	query := `SELECT id, bag_id, alert_type, severity, triggered_at, details, raw_data, resolved, resolved_at FROM alerts WHERE 1=1`
	args := []interface{}{}

	if alertType != "" {
		query += " AND alert_type = ?"
		args = append(args, alertType)
	}
	if severity != "" {
		query += " AND severity = ?"
		args = append(args, severity)
	}
	if bagID != "" {
		query += " AND bag_id = ?"
		args = append(args, bagID)
	}

	query += " ORDER BY triggered_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.ColdChainAlert
	for rows.Next() {
		var alert models.ColdChainAlert
		var detailsJSON, rawDataJSON string
		var resolvedAt sql.NullString

		err := rows.Scan(&alert.AlertID, &alert.BagID, &alert.AlertType, &alert.Severity, &alert.TriggeredAt,
			&detailsJSON, &rawDataJSON, &alert.Resolved, &resolvedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(detailsJSON), &alert.Details)
		json.Unmarshal([]byte(rawDataJSON), &alert.RawData)

		if resolvedAt.Valid {
			t, _ := time.Parse(time.RFC3339, resolvedAt.String)
			alert.ResolvedAt = &t
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// GetAlertByID 获取单个告警
func (s *AlertStore) GetAlertByID(id string) (*models.ColdChainAlert, error) {
	query := `SELECT id, bag_id, alert_type, severity, triggered_at, details, raw_data, resolved, resolved_at FROM alerts WHERE id = ?`
	row := s.db.QueryRow(query, id)

	var alert models.ColdChainAlert
	var detailsJSON, rawDataJSON string
	var resolvedAt sql.NullString

	err := row.Scan(&alert.AlertID, &alert.BagID, &alert.AlertType, &alert.Severity, &alert.TriggeredAt,
		&detailsJSON, &rawDataJSON, &alert.Resolved, &resolvedAt)
	if err != nil {
		return nil, fmt.Errorf("告警不存在")
	}

	json.Unmarshal([]byte(detailsJSON), &alert.Details)
	json.Unmarshal([]byte(rawDataJSON), &alert.RawData)

	if resolvedAt.Valid {
		t, _ := time.Parse(time.RFC3339, resolvedAt.String)
		alert.ResolvedAt = &t
	}

	return &alert, nil
}

// GetAlertStats 获取告警统计
func (s *AlertStore) GetAlertStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总告警数
	var total int
	s.db.QueryRow("SELECT COUNT(*) FROM alerts").Scan(&total)
	stats["total"] = total

	// 按类型统计
	typeStats := make(map[string]int)
	rows, _ := s.db.Query("SELECT alert_type, COUNT(*) FROM alerts GROUP BY alert_type")
	for rows.Next() {
		var alertType string
		var count int
		rows.Scan(&alertType, &count)
		typeStats[alertType] = count
	}
	rows.Close()
	stats["by_type"] = typeStats

	// 按严重度统计
	severityStats := make(map[string]int)
	rows, _ = s.db.Query("SELECT severity, COUNT(*) FROM alerts GROUP BY severity")
	for rows.Next() {
		var severity string
		var count int
		rows.Scan(&severity, &count)
		severityStats[severity] = count
	}
	rows.Close()
	stats["by_severity"] = severityStats

	// 未解决告警数
	var unresolved int
	s.db.QueryRow("SELECT COUNT(*) FROM alerts WHERE resolved = 0").Scan(&unresolved)
	stats["unresolved"] = unresolved

	// 断裂事件数
	var chainBreaks int
	s.db.QueryRow("SELECT COUNT(*) FROM alerts WHERE alert_type = 'chain_break'").Scan(&chainBreaks)
	stats["chain_breaks"] = chainBreaks

	// 积压风险数
	var stockpileRisks int
	s.db.QueryRow("SELECT COUNT(*) FROM alerts WHERE alert_type = 'stockpile_risk'").Scan(&stockpileRisks)
	stats["stockpile_risks"] = stockpileRisks

	return stats, nil
}

// MarkResolved 标记告警为已解决
func (s *AlertStore) MarkResolved(id string) error {
	query := "UPDATE alerts SET resolved = 1, resolved_at = ? WHERE id = ?"
	_, err := s.db.Exec(query, time.Now().Format(time.RFC3339), id)
	return err
}

// GetConveyorCard 获取传导卡
func (s *AlertStore) GetConveyorCard(bagID string) (*models.ConveyorCard, error) {
	query := `SELECT bag_id, blood_type, component_type, patient_id, patient_name, department,
		outbound_time, transfusion_time, anomaly_periods, break_node, responsibility, suggestion, status, generated_at
		FROM conveyor_cards WHERE bag_id = ?`

	row := s.db.QueryRow(query, bagID)

	var card models.ConveyorCard
	var anomalyPeriodsJSON string
	var outboundTime, transfusionTime, generatedAt sql.NullString

	err := row.Scan(&card.BagID, &card.BloodType, &card.ComponentType, &card.PatientID, &card.PatientName,
		&card.Department, &outboundTime, &transfusionTime, &anomalyPeriodsJSON, &card.BreakNode,
		&card.Responsibility, &card.Suggestion, &card.Status, &generatedAt)
	if err != nil {
		return nil, fmt.Errorf("传导卡不存在")
	}

	json.Unmarshal([]byte(anomalyPeriodsJSON), &card.AnomalyPeriods)

	if outboundTime.Valid {
		t, _ := time.Parse(time.RFC3339, outboundTime.String)
		card.OutboundTime = t
	}
	if transfusionTime.Valid {
		t, _ := time.Parse(time.RFC3339, transfusionTime.String)
		card.TransfusionTime = &t
	}
	if generatedAt.Valid {
		t, _ := time.Parse(time.RFC3339, generatedAt.String)
		card.GeneratedAt = t
	}

	return &card, nil
}

// QueryAlerts 高级查询
func (s *AlertStore) QueryAlerts(patientID, startTime, endTime, alertType, severity string, limit, offset int) ([]models.ColdChainAlert, error) {
	query := `SELECT id, bag_id, alert_type, severity, triggered_at, details, raw_data, resolved, resolved_at FROM alerts WHERE 1=1`
	args := []interface{}{}

	if patientID != "" {
		query += " AND bag_id IN (SELECT bag_id FROM conveyor_cards WHERE patient_id LIKE ?)"
		args = append(args, "%"+patientID+"%")
	}
	if startTime != "" {
		query += " AND triggered_at >= ?"
		args = append(args, startTime)
	}
	if endTime != "" {
		query += " AND triggered_at <= ?"
		args = append(args, endTime)
	}
	if alertType != "" {
		query += " AND alert_type = ?"
		args = append(args, alertType)
	}
	if severity != "" {
		query += " AND severity = ?"
		args = append(args, severity)
	}

	query += " ORDER BY triggered_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.ColdChainAlert
	for rows.Next() {
		var alert models.ColdChainAlert
		var detailsJSON, rawDataJSON string
		var resolvedAt sql.NullString

		err := rows.Scan(&alert.AlertID, &alert.BagID, &alert.AlertType, &alert.Severity, &alert.TriggeredAt,
			&detailsJSON, &rawDataJSON, &alert.Resolved, &resolvedAt)
		if err != nil {
			continue
		}

		json.Unmarshal([]byte(detailsJSON), &alert.Details)
		json.Unmarshal([]byte(rawDataJSON), &alert.RawData)

		if resolvedAt.Valid {
			t, _ := time.Parse(time.RFC3339, resolvedAt.String)
			alert.ResolvedAt = &t
		}

		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// Close 关闭数据库
func (s *AlertStore) Close() error {
	return s.db.Close()
}