package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"blood-chain-sentinel/internal/models"
	"blood-chain-sentinel/internal/sensitive"
	"blood-chain-sentinel/internal/store"

	"github.com/urfave/cli/v2"
)

var (
	version = "1.0.0"
)

func main() {
	app := &cli.App{
		Name:    "blood-chain-sentinel",
		Version: version,
		Usage:   "冷链哨兵 CLI - 输血冷链传导断裂告警卡管理系统",
		Description: `血库温度监控物联网数据和HIS输注执行记录关联分析工具，
用于发现温度异常但血袋仍被输注的断裂事件，生成冷链传导卡标注责任节点。`,
		Commands: []*cli.Command{
			{
				Name:    "alerts",
				Aliases: []string{"a"},
				Usage:   "列出告警列表",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "type",
						Aliases: []string{"t"},
						Usage:   "告警类型: chain_break, temp_anomaly, stockpile_risk",
					},
					&cli.StringFlag{
						Name:    "severity",
						Aliases: []string{"s"},
						Usage:   "严重程度: critical, warning, info",
					},
					&cli.StringFlag{
						Name:    "date",
						Aliases: []string{"d"},
						Usage:   "日期过滤 (格式: 2006-01-02)",
					},
					&cli.StringFlag{
						Name:    "bag-id",
						Aliases: []string{"b"},
						Usage:   "血袋编号",
					},
					&cli.IntFlag{
						Name:    "limit",
						Aliases: []string{"l"},
						Value:   50,
						Usage:   "返回记录数量上限",
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "输出文件路径 (默认为 stdout)",
					},
				},
				Action: runAlerts,
			},
			{
				Name:    "card",
				Aliases: []string{"c"},
				Usage:   "查询指定血袋的冷链传导卡",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "bag-id",
						Aliases: []string{"b"},
						Required: true,
						Usage:   "血袋编号",
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "输出文件路径 (默认为 stdout)",
					},
				},
				Action: runCard,
			},
			{
				Name:    "export",
				Aliases: []string{"e"},
				Usage:   "导出告警为 JSON 或 CSV 文件",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "format",
						Aliases: []string{"f"},
						Value:   "json",
						Usage:   "导出格式: json, csv",
					},
					&cli.StringFlag{
						Name:    "type",
						Aliases: []string{"t"},
						Usage:   "告警类型过滤",
					},
					&cli.StringFlag{
						Name:    "severity",
						Aliases: []string{"s"},
						Usage:   "严重程度过滤",
					},
					&cli.StringFlag{
						Name:    "start-date",
						Usage:   "开始日期 (格式: 2006-01-02)",
					},
					&cli.StringFlag{
						Name:    "end-date",
						Usage:   "结束日期 (格式: 2006-01-02)",
					},
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "输出文件路径 (默认为 stdout)",
					},
				},
				Action: runExport,
			},
			{
				Name:    "stats",
				Aliases: []string{"s"},
				Usage:   "输出告警统计摘要",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "输出文件路径 (默认为 stdout)",
					},
				},
				Action: runStats,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

// getAlertStore 创建 AlertStore 实例
func getAlertStore() (*store.AlertStore, error) {
	// 优先使用环境变量中的数据库路径
	dbPath := os.Getenv("ALERT_DB_PATH")
	if dbPath == "" {
		// 默认使用当前目录下的 alerts.db
		dbPath = "alerts.db"
	}
	return store.NewAlertStore(dbPath)
}

// getMasker 创建脱敏器实例
func getMasker() *sensitive.Masker {
	return sensitive.NewMasker()
}

// outputJSON 输出 JSON 格式
func outputJSON(v interface{}, outputPath string) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return writeOutput(data, outputPath)
}

// outputCSV 输出 CSV 格式
func outputCSV(records []models.ColdChainAlert, outputPath string) error {
	writer := csv.NewWriter(os.Stdout)
	if outputPath != "" && outputPath != "-" {
		f, err := os.Create(outputPath)
		if err != nil {
			return fmt.Errorf("创建输出文件失败: %w", err)
		}
		defer f.Close()
		writer = csv.NewWriter(f)
	}

	// 写入表头
	headers := []string{"告警ID", "血袋编号", "告警类型", "严重程度", "触发时间", "断裂节点", "责任科室", "建议动作", "是否解决"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("写入 CSV 表头失败: %w", err)
	}

	// 写入数据行
	for _, alert := range records {
		row := []string{
			alert.AlertID,
			alert.BagID,
			string(alert.AlertType),
			string(alert.Severity),
			alert.TriggeredAt.Format("2006-01-02 15:04:05"),
			alert.Details.BreakNode,
			alert.Details.ResponsibilityDept,
			alert.Details.Suggestion,
			fmt.Sprintf("%t", alert.Resolved),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("写入 CSV 数据行失败: %w", err)
		}
	}
	writer.Flush()
	return writer.Error()
}

// writeOutput 写入输出
func writeOutput(data []byte, outputPath string) error {
	if outputPath == "" || outputPath == "-" {
		fmt.Println(string(data))
		return nil
	}
	return os.WriteFile(outputPath, data, 0644)
}

// filterAlertsByDate 按日期过滤告警
func filterAlertsByDate(alerts []models.ColdChainAlert, dateStr string) []models.ColdChainAlert {
	if dateStr == "" {
		return alerts
	}
	filterDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return alerts
	}
	var filtered []models.ColdChainAlert
	for _, alert := range alerts {
		if alert.TriggeredAt.Year() == filterDate.Year() &&
			alert.TriggeredAt.Month() == filterDate.Month() &&
			alert.TriggeredAt.Day() == filterDate.Day() {
			filtered = append(filtered, alert)
		}
	}
	return filtered
}

// runAlerts 执行告警列表命令
func runAlerts(c *cli.Context) error {
	alertType := c.String("type")
	severity := c.String("severity")
	dateStr := c.String("date")
	bagID := c.String("bag-id")
	limit := c.Int("limit")
	outputPath := c.String("output")

	// 初始化数据库
	alertStore, err := getAlertStore()
	if err != nil {
		return fmt.Errorf("数据库初始化失败: %w", err)
	}
	defer alertStore.Close()

	// 查询告警
	alerts, err := alertStore.GetAlerts(alertType, severity, bagID, limit, 0)
	if err != nil {
		return fmt.Errorf("查询告警失败: %w", err)
	}

	// 脱敏处理
	masker := getMasker()
	for i := range alerts {
		alerts[i] = masker.DesensitizeAlert(&alerts[i])
	}

	// 按日期过滤
	alerts = filterAlertsByDate(alerts, dateStr)

	// 输出结果
	result := map[string]interface{}{
		"total":  len(alerts),
		"alerts": alerts,
	}

	return outputJSON(result, outputPath)
}

// runCard 执行传导卡查询命令
func runCard(c *cli.Context) error {
	bagID := c.String("bag-id")
	outputPath := c.String("output")

	if bagID == "" {
		return fmt.Errorf("血袋编号不能为空，请使用 --bag-id 指定")
	}

	// 初始化数据库
	alertStore, err := getAlertStore()
	if err != nil {
		return fmt.Errorf("数据库初始化失败: %w", err)
	}
	defer alertStore.Close()

	// 查询传导卡
	card, err := alertStore.GetConveyorCard(bagID)
	if err != nil {
		return fmt.Errorf("查询传导卡失败: %w", err)
	}

	// 脱敏处理
	masker := getMasker()
	card = masker.DesensitizeConveyorCard(card)

	return outputJSON(card, outputPath)
}

// runExport 执行导出命令
func runExport(c *cli.Context) error {
	format := c.String("format")
	alertType := c.String("type")
	severity := c.String("severity")
	startDate := c.String("start-date")
	endDate := c.String("end-date")
	outputPath := c.String("output")

	// 初始化数据库
	alertStore, err := getAlertStore()
	if err != nil {
		return fmt.Errorf("数据库初始化失败: %w", err)
	}
	defer alertStore.Close()

	// 查询告警
	alerts, err := alertStore.GetAlerts(alertType, severity, "", 1000, 0)
	if err != nil {
		return fmt.Errorf("查询告警失败: %w", err)
	}

	// 脱敏处理
	masker := getMasker()
	for i := range alerts {
		alerts[i] = masker.DesensitizeAlert(&alerts[i])
	}

	// 按日期范围过滤
	if startDate != "" || endDate != "" {
		var filtered []models.ColdChainAlert
		start, _ := time.Parse("2006-01-02", startDate)
		end, _ := time.Parse("2006-01-02", endDate)
		if endDate != "" {
			end = end.Add(24*time.Hour - time.Second) // 包含结束日期整天
		}
		for _, alert := range alerts {
			if startDate != "" && alert.TriggeredAt.Before(start) {
				continue
			}
			if endDate != "" && alert.TriggeredAt.After(end) {
				continue
			}
			filtered = append(filtered, alert)
		}
		alerts = filtered
	}

	// 按格式导出
	switch format {
	case "csv":
		return outputCSV(alerts, outputPath)
	case "json":
		result := map[string]interface{}{
			"total":  len(alerts),
			"alerts": alerts,
		}
		return outputJSON(result, outputPath)
	default:
		return fmt.Errorf("不支持的导出格式: %s，支持: json, csv", format)
	}
}

// runStats 执行统计命令
func runStats(c *cli.Context) error {
	outputPath := c.String("output")

	// 初始化数据库
	alertStore, err := getAlertStore()
	if err != nil {
		return fmt.Errorf("数据库初始化失败: %w", err)
	}
	defer alertStore.Close()

	// 获取统计
	stats, err := alertStore.GetAlertStats()
	if err != nil {
		return fmt.Errorf("获取统计失败: %w", err)
	}

	return outputJSON(stats, outputPath)
}