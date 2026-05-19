package engine

import (
	"fmt"
	"time"

	"blood-chain-sentinel/internal/models"
)

// CardGenerator 冷链传导卡生成器
type CardGenerator struct {
	// 可以扩展配置项，如默认责任人映射等
}

// NewCardGenerator 创建传导卡生成器
func NewCardGenerator() *CardGenerator {
	return &CardGenerator{}
}

// GenerateConveyorCard 根据冷链告警生成完整的冷链传导卡
func (cg *CardGenerator) GenerateConveyorCard(
	alert models.ColdChainAlert,
	bloodProduct *models.BloodProduct,
	transfusion *models.TransfusionExecution,
	temperatureRecords []models.TemperatureRecord,
) models.ConveyorCard {
	anomalyPeriods := cg.buildAnomalyPeriods(alert, temperatureRecords)
	breakNode := cg.DetermineResponsibilityNode(alert.Details.BreakNode)
	responsibility := cg.buildResponsibility(alert.Details.BreakNode, alert.AlertType)
	suggestion := cg.GenerateSuggestion(alert.Details.BreakNode, alert.AlertType)

	status := "正常"
	if alert.AlertType == models.AlertTypeChainBreak {
		status = "断裂"
	} else if alert.AlertType == models.AlertTypeStockpileRisk {
		status = "积压"
	}

	var transfusionTime *time.Time
	var patientID, patientName, department string

	if transfusion != nil {
		transfusionTime = &transfusion.StartTime
		patientID = transfusion.PatientID
		// 从输注记录获取科室信息
		if transfusion.DeptName != "" {
			department = transfusion.DeptName
		} else {
			department = transfusion.DeptCode
		}
		// PatientName may not be available in HIS transfusion records
		// Will be masked later in sensitive layer
	}

	card := models.ConveyorCard{
		BagID:           alert.BagID,
		BloodType:       bloodProduct.BloodType + bloodProduct.RhType,
		ComponentType:   bloodProduct.ComponentType,
		PatientID:       patientID,
		PatientName:     patientName, // Will be masked
		Department:      department,
		OutboundTime:    bloodProduct.CollectionTime, // Using collection as proxy for outbound
		TransfusionTime: transfusionTime,
		AnomalyPeriods:  anomalyPeriods,
		BreakNode:       breakNode,
		Responsibility:  responsibility,
		Suggestion:      suggestion,
		Status:          status,
		GeneratedAt:     time.Now(),
	}

	return card
}

// buildAnomalyPeriods 根据告警和温度记录构建异常时段列表
func (cg *CardGenerator) buildAnomalyPeriods(
	alert models.ColdChainAlert,
	temperatureRecords []models.TemperatureRecord,
) []models.AnomalyPeriod {
	var periods []models.AnomalyPeriod

	// 如果有异常时间信息，直接使用
	if alert.Details.AnomalyStartTime != nil && alert.Details.AnomalyEndTime != nil {
		durationMin := int(alert.Details.AnomalyEndTime.Sub(*alert.Details.AnomalyStartTime).Minutes())
		tempC := 0.0
		if alert.Details.AnomalyTempC != nil {
			tempC = *alert.Details.AnomalyTempC
		}

		period := models.AnomalyPeriod{
			StartTime:   *alert.Details.AnomalyStartTime,
			EndTime:     *alert.Details.AnomalyEndTime,
			DurationMin: durationMin,
			TempC:       tempC,
			Location:    alert.Details.AnomalyLocation,
			BreakNode:   cg.DetermineResponsibilityNode(alert.Details.BreakNode),
		}
		periods = append(periods, period)
		return periods
	}

	// 否则从温度记录中提取异常时段
	var anomalyStart *time.Time
	var anomalyTemp float64
	var anomalyLocation string
	var anomalyNode string

	for _, rec := range temperatureRecords {
		// 检查是否在异常范围内（需要根据血袋类型判断）
		isAbnormal := false
		for _, r := range temperatureRecords {
			if r.BagID == alert.BagID {
				threshold := models.BloodComponentThresholds[bloodProductComponent(temperatureRecords, alert.BagID)]
				if threshold.MinTemp != 0 || threshold.MaxTemp != 0 {
					isAbnormal = rec.TempC < threshold.MinTemp || rec.TempC > threshold.MaxTemp
				}
				break
			}
		}

		if isAbnormal && anomalyStart == nil {
			anomalyStart = &rec.Timestamp
			anomalyTemp = rec.TempC
			anomalyLocation = rec.Location
			anomalyNode = models.GetBreakNodeByLocation(rec.Location)
		} else if !isAbnormal && anomalyStart != nil {
			durationMin := int(rec.Timestamp.Sub(*anomalyStart).Minutes())
			periods = append(periods, models.AnomalyPeriod{
				StartTime:   *anomalyStart,
				EndTime:     rec.Timestamp,
				DurationMin: durationMin,
				TempC:       anomalyTemp,
				Location:    anomalyLocation,
				BreakNode:   cg.DetermineResponsibilityNode(anomalyNode),
			})
			anomalyStart = nil
		}
	}

	return periods
}

// bloodProductComponent 辅助函数，从温度记录推断血袋成分类型
func bloodProductComponent(records []models.TemperatureRecord, bagID string) string {
	// 简单实现，实际应从血袋主数据获取
	return "红细胞" // 默认值
}

// DetermineResponsibilityNode 根据断裂节点字符串确定责任节点文本
func (cg *CardGenerator) DetermineResponsibilityNode(breakNode string) string {
	switch breakNode {
	case "血库":
		return "血库"
	case "运输":
		return "运输"
	case "病区":
		return "病区"
	case "库存":
		return "库存管理"
	default:
		return "未知环节"
	}
}

// buildResponsibility 构建责任提示文本
func (cg *CardGenerator) buildResponsibility(breakNode string, alertType models.AlertType) string {
	if alertType == models.AlertTypeStockpileRisk {
		return "库存管理责任：血袋出库后未及时使用，需确认使用计划或退回血库"
	}

	switch breakNode {
	case "血库":
		return "血库责任：存储设备温度异常或监控记录缺失，请检查冰箱制冷系统和温控设备"
	case "运输":
		return "运输责任：运输过程温度控制不当，请检查运输箱和物流环节的温度记录"
	case "病区":
		return "病区责任：病区存储或使用环节温度异常，请检查病区冰箱温度管理和护士操作规范"
	default:
		return "各环节需自查冷链温度记录，确认血袋安全可用性"
	}
}

// GenerateSuggestion 根据断裂节点和告警类型生成建议动作文本
func (cg *CardGenerator) GenerateSuggestion(breakNode string, alertType models.AlertType) string {
	if alertType == models.AlertTypeStockpileRisk {
		return "建议：确认该血袋是否仍需使用，如无需使用请尽快退回血库；如需使用请加快执行进度，避免超时浪费"
	}

	switch breakNode {
	case "血库":
		return "建议：血库立即复查存储设备温度记录，确认冰箱制冷系统是否正常，联系设备科维修；同时评估该血袋是否可用，必要时作报废处理"
	case "运输":
		return "建议：运输质控部门复查运输箱温度记录，确认运输过程中是否发生温度超标；评估血袋是否可继续使用，如不能使用请联系血库更换"
	case "病区":
		return "建议：病区护士立即拦截该血袋，停止输注，勿再使用；联系输血科退回处理；同时检查病区冰箱温度，如异常则报修"
	default:
		return "建议：联系输血科确认血袋状态，评估是否可继续使用；必要时作报废处理"
	}
}

// FormatTemperatureAnomaly 格式化异常温度时段为可读文本
func (cg *CardGenerator) FormatTemperatureAnomaly(period models.AnomalyPeriod) string {
	return fmt.Sprintf(
		"[%s] %s 温度异常：%.1f°C（超出阈值），持续 %d 分钟",
		period.StartTime.Format("2006-01-02 15:04"),
		period.Location,
		period.TempC,
		period.DurationMin,
	)
}

// FormatConveyorCardSummary 生成传导卡摘要文本
func (cg *CardGenerator) FormatConveyorCardSummary(card models.ConveyorCard) string {
	summary := fmt.Sprintf("血袋 %s（%s %s）传导卡\n", card.BagID, card.BloodType, card.ComponentType)
	summary += fmt.Sprintf("状态：%s | 断裂节点：%s\n", card.Status, card.BreakNode)
	summary += fmt.Sprintf("出库时间：%s\n", card.OutboundTime.Format("2006-01-02 15:04"))

	if card.TransfusionTime != nil {
		summary += fmt.Sprintf("输注时间：%s\n", card.TransfusionTime.Format("2006-01-02 15:04"))
	}

	if len(card.AnomalyPeriods) > 0 {
		summary += "异常记录：\n"
		for i, p := range card.AnomalyPeriods {
			summary += fmt.Sprintf("  %d. %s\n", i+1, cg.FormatTemperatureAnomaly(p))
		}
	}

	summary += fmt.Sprintf("\n责任提示：%s\n", card.Responsibility)
	summary += fmt.Sprintf("处理建议：%s", card.Suggestion)

	return summary
}