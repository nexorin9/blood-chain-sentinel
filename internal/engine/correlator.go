package engine

import (
	"fmt"
	"time"

	"blood-chain-sentinel/internal/models"
)

// DefaultChainBreakThresholdHours 默认断裂阈值小时数
const DefaultChainBreakThresholdHours = 2

// AnomalyEvent 温度异常事件
type AnomalyEvent struct {
	BagID        string
	StartTime    time.Time
	EndTime      time.Time
	TempC        float64
	Location     string
	BreakNode    string
	DurationMin  int
}

// Correlator 冷链关联推理引擎
type Correlator struct {
	ChainBreakThresholdHours int
}

// NewCorrelator 创建关联推理引擎
// thresholdHours: 断裂阈值小时数，传0或负数使用默认值 DefaultChainBreakThresholdHours
func NewCorrelator(thresholdHours ...int) *Correlator {
	hours := DefaultChainBreakThresholdHours
	if len(thresholdHours) > 0 && thresholdHours[0] > 0 {
		hours = thresholdHours[0]
	}
	return &Correlator{
		ChainBreakThresholdHours: hours,
	}
}

// MatchBloodBagToTransfusion 根据 BagID 匹配血袋和输注记录
// 返回：匹配的血袋信息、输注执行记录、匹配是否成功
func (c *Correlator) MatchBloodBagToTransfusion(
	bloodProducts []models.BloodProduct,
	transfusions []models.TransfusionExecution,
) map[string]struct {
	BloodProduct   *models.BloodProduct
	Transfusions   []models.TransfusionExecution
}{
	result := make(map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	})

	// 构建血袋ID到血袋信息的映射
	bpMap := make(map[string]*models.BloodProduct)
	for i := range bloodProducts {
		bpMap[bloodProducts[i].BagID] = &bloodProducts[i]
	}

	// 按 BagID 分组输注记录
	transMap := make(map[string][]models.TransfusionExecution)
	for i := range transfusions {
		bagID := transfusions[i].BagID
		transMap[bagID] = append(transMap[bagID], transfusions[i])
	}

	// 匹配血袋和输注记录
	for bagID, bp := range bpMap {
		trans, exists := transMap[bagID]
		if !exists {
			trans = []models.TransfusionExecution{}
		}
		result[bagID] = struct {
			BloodProduct *models.BloodProduct
			Transfusions []models.TransfusionExecution
		}{
			BloodProduct: bp,
			Transfusions: trans,
		}
	}

	return result
}

// DetectTemperatureAnomaly 根据血液成分阈值检测温度异常时段
// temperatureRecords: 温度记录列表（应按血袋和时间排序）
// bloodProducts: 血袋信息列表（用于获取成分类型和温度阈值）
// 返回：AnomalyEvent 列表
func (c *Correlator) DetectTemperatureAnomaly(
	temperatureRecords []models.TemperatureRecord,
	bloodProducts []models.BloodProduct,
) []AnomalyEvent {
	// 构建血袋ID到血袋信息的映射
	bpMap := make(map[string]*models.BloodProduct)
	for i := range bloodProducts {
		bpMap[bloodProducts[i].BagID] = &bloodProducts[i]
	}

	var anomalies []AnomalyEvent

	// 按血袋分组温度记录
	bagTempMap := make(map[string][]models.TemperatureRecord)
	for _, rec := range temperatureRecords {
		bagTempMap[rec.BagID] = append(bagTempMap[rec.BagID], rec)
	}

	for bagID, records := range bagTempMap {
		bp, ok := bpMap[bagID]
		if !ok {
			continue
		}

		threshold := bp.GetTemperatureThreshold()

		// 检测连续异常时段
		var anomalyStart *time.Time
		var anomalyTemp float64
		var anomalyLocation string

		for i, rec := range records {
			isAbnormal := rec.TempC < threshold.MinTemp || rec.TempC > threshold.MaxTemp

			if isAbnormal && anomalyStart == nil {
				// 开始新的异常时段
				anomalyStart = &rec.Timestamp
				anomalyTemp = rec.TempC
				anomalyLocation = rec.Location
			} else if isAbnormal && anomalyStart != nil {
				// 继续异常时段，不做任何事（等待结束或下一个检查点）
				continue
			} else if !isAbnormal && anomalyStart != nil {
				// 异常时段结束
				anomalyEnd := &rec.Timestamp
				durationMin := int(anomalyEnd.Sub(*anomalyStart).Minutes())

				anomalies = append(anomalies, AnomalyEvent{
					BagID:       bagID,
					StartTime:   *anomalyStart,
					EndTime:     *anomalyEnd,
					TempC:       anomalyTemp,
					Location:    anomalyLocation,
					BreakNode:   models.GetBreakNodeByLocation(anomalyLocation),
					DurationMin: durationMin,
				})

				anomalyStart = nil
			}

			// 如果是最后一条记录且处于异常状态，也算作结束
			if i == len(records)-1 && anomalyStart != nil {
				anomalyEnd := &rec.Timestamp
				durationMin := int(anomalyEnd.Sub(*anomalyStart).Minutes())

				anomalies = append(anomalies, AnomalyEvent{
					BagID:       bagID,
					StartTime:   *anomalyStart,
					EndTime:     *anomalyEnd,
					TempC:       anomalyTemp,
					Location:    anomalyLocation,
					BreakNode:   models.GetBreakNodeByLocation(anomalyLocation),
					DurationMin: durationMin,
				})
			}
		}
	}

	return anomalies
}

// ChainBreakEvent 冷链断裂事件
type ChainBreakEvent struct {
	BagID          string
	AnomalyEvent   AnomalyEvent
	Transfusion    *models.TransfusionExecution
	BreakNode      string
	Suggestion     string
}

// DetectChainBreak 检测温度异常但血袋仍被执行输注的断裂事件
// anomalies: 温度异常事件列表
// matchedBags: 匹配后的血袋和输注记录映射
// 返回：ChainBreakEvent 列表
func (c *Correlator) DetectChainBreak(
	anomalies []AnomalyEvent,
	matchedBags map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	},
) []ChainBreakEvent {
	var breaks []ChainBreakEvent

	for _, anomaly := range anomalies {
		match, ok := matchedBags[anomaly.BagID]
		if !ok {
			continue
		}

		for _, trans := range match.Transfusions {
			// 只检查已完成的输注
			if !trans.IsCompleted() {
				continue
			}

			// 检查输注时间是否在异常时段内
			// 如果输注开始时间在异常时段结束后仍在异常温度范围内，则为断裂
			if trans.StartTime.After(anomaly.StartTime) || trans.StartTime.Equal(anomaly.StartTime) {
				if trans.StartTime.Before(anomaly.EndTime) || trans.StartTime.Equal(anomaly.EndTime) {
					// 输注在异常时段内开始，判定为断裂
					suggestion := c.generateSuggestion(anomaly.BreakNode)
					breaks = append(breaks, ChainBreakEvent{
						BagID:        anomaly.BagID,
						AnomalyEvent: anomaly,
						Transfusion:  &trans,
						BreakNode:    anomaly.BreakNode,
						Suggestion:   suggestion,
					})
				}
			}
		}
	}

	return breaks
}

// UndeliveredBagEvent 库存积压事件
type UndeliveredBagEvent struct {
	BagID          string
	BloodProduct   *models.BloodProduct
	OutboundTime   time.Time
	HoursElapsed   int
	Suggestion     string
}

// DetectUndeliveredBag 检测血袋出库后超过 N 小时未执行的情况
// matchedBags: 匹配后的血袋和输注记录映射
// now: 当前时间（用于计算超时）
// 返回：UndeliveredBagEvent 列表
func (c *Correlator) DetectUndeliveredBag(
	matchedBags map[string]struct {
		BloodProduct *models.BloodProduct
		Transfusions []models.TransfusionExecution
	},
	now time.Time,
) []UndeliveredBagEvent {
	var events []UndeliveredBagEvent

	for bagID, match := range matchedBags {
		// 如果有已完成的输注记录，跳过（已正常使用）
		hasCompleted := false
		for _, trans := range match.Transfusions {
			if trans.IsCompleted() {
				hasCompleted = true
				break
			}
		}

		if hasCompleted {
			continue
		}

		// 计算从最早输注记录开始到现在的时间差
		// 如果血袋有输注记录但未完成，使用最早的待处理时间
		// 如果血袋完全没有输注记录，标记为潜在积压
		if len(match.Transfusions) > 0 {
			// 找到最早的输注记录开始时间
			var earliestStart time.Time
			for _, trans := range match.Transfusions {
				if earliestStart.IsZero() || trans.StartTime.Before(earliestStart) {
					earliestStart = trans.StartTime
				}
			}

			hoursElapsed := int(now.Sub(earliestStart).Hours())
			if hoursElapsed >= c.ChainBreakThresholdHours {
				events = append(events, UndeliveredBagEvent{
					BagID:        bagID,
					BloodProduct: match.BloodProduct,
					OutboundTime: earliestStart,
					HoursElapsed: hoursElapsed,
					Suggestion:   "血袋已出库超过 " + fmt.Sprintf("%d", hoursElapsed) + " 小时但未执行输注，请确认是否积压或取消",
				})
			}
		}
	}

	return events
}

// GenerateAlertFromBreak 从断裂事件生成冷链告警
func (c *Correlator) GenerateAlertFromBreak(breakEvent ChainBreakEvent) models.ColdChainAlert {
	alertDetail := models.AlertDetail{
		AnomalyStartTime:  &breakEvent.AnomalyEvent.StartTime,
		AnomalyEndTime:    &breakEvent.AnomalyEvent.EndTime,
		AnomalyTempC:      &breakEvent.AnomalyEvent.TempC,
		AnomalyLocation:   breakEvent.AnomalyEvent.Location,
		BreakNode:         breakEvent.BreakNode,
		TransfusionTime:   &breakEvent.Transfusion.StartTime,
		Suggestion:        breakEvent.Suggestion,
	}

	return models.ColdChainAlert{
		AlertID:     fmt.Sprintf("ALERT-%s-%d", breakEvent.BagID, breakEvent.AnomalyEvent.StartTime.Unix()),
		BagID:       breakEvent.BagID,
		AlertType:   models.AlertTypeChainBreak,
		Severity:    models.SeverityCritical,
		TriggeredAt:  time.Now(),
		Details:     alertDetail,
		RawData:     breakEvent,
		Resolved:    false,
		ResolvedAt:  nil,
	}
}

// GenerateAlertFromAnomaly 从温度异常事件生成告警
func (c *Correlator) GenerateAlertFromAnomaly(anomaly AnomalyEvent) models.ColdChainAlert {
	alertDetail := models.AlertDetail{
		AnomalyStartTime: &anomaly.StartTime,
		AnomalyEndTime:   &anomaly.EndTime,
		AnomalyTempC:     &anomaly.TempC,
		AnomalyLocation:  anomaly.Location,
		BreakNode:        anomaly.BreakNode,
		Suggestion:       c.generateSuggestion(anomaly.BreakNode),
	}

	return models.ColdChainAlert{
		AlertID:     fmt.Sprintf("ALERT-TEMP-%s-%d", anomaly.BagID, anomaly.StartTime.Unix()),
		BagID:       anomaly.BagID,
		AlertType:   models.AlertTypeTemperatureAnomaly,
		Severity:    models.SeverityWarning,
		TriggeredAt: time.Now(),
		Details:     alertDetail,
		RawData:     anomaly,
		Resolved:    false,
		ResolvedAt:  nil,
	}
}

// GenerateAlertFromUndelivered 从库存积压事件生成告警
func (c *Correlator) GenerateAlertFromUndelivered(event UndeliveredBagEvent) models.ColdChainAlert {
	suggestion := fmt.Sprintf("血袋已出库 %d 小时未执行，请确认是否需要继续使用或退回血库", event.HoursElapsed)

	alertDetail := models.AlertDetail{
		AnomalyLocation: "库存",
		BreakNode:       "库存",
		Suggestion:      suggestion,
	}

	return models.ColdChainAlert{
		AlertID:     fmt.Sprintf("ALERT-STOCK-%s-%d", event.BagID, event.OutboundTime.Unix()),
		BagID:       event.BagID,
		AlertType:   models.AlertTypeStockpileRisk,
		Severity:    models.SeverityInfo,
		TriggeredAt: time.Now(),
		Details:     alertDetail,
		RawData:     event,
		Resolved:    false,
		ResolvedAt:  nil,
	}
}

// generateSuggestion 根据断裂节点生成建议动作文本
func (c *Correlator) generateSuggestion(breakNode string) string {
	switch breakNode {
	case "血库":
		return "建议：血库复查存储设备温度记录，确认冰箱制冷系统是否异常，必要时联系设备维修"
	case "运输":
		return "建议：运输质控复查运输箱温度记录，确认运输过程中是否发生温度超标，评估血袋是否可用"
	case "病区":
		return "建议：病区护士拦截该血袋，勿再使用，联系输血科退回处理，同时检查病区冰箱温度"
	default:
		return "建议：联系输血科确认血袋状态，评估是否可继续使用"
	}
}

// CorrelationResult 关联分析结果
type CorrelationResult struct {
	Alerts       []models.ColdChainAlert
	Anomalies    []AnomalyEvent
	ChainBreaks  []ChainBreakEvent
	StockpileRisks []UndeliveredBagEvent
}

// Correlate 执行完整的冷链关联分析
func (c *Correlator) Correlate(
	temperatureRecords []models.TemperatureRecord,
	transfusions []models.TransfusionExecution,
	bloodProducts []models.BloodProduct,
) (*CorrelationResult, error) {
	result := &CorrelationResult{}

	// 匹配血袋和输注记录
	matchedBags := c.MatchBloodBagToTransfusion(bloodProducts, transfusions)

	// 检测温度异常
	anomalies := c.DetectTemperatureAnomaly(temperatureRecords, bloodProducts)
	result.Anomalies = anomalies

	// 检测断裂事件
	chainBreaks := c.DetectChainBreak(anomalies, matchedBags)
	result.ChainBreaks = chainBreaks

	// 检测积压风险
	stockpileRisks := c.DetectUndeliveredBag(matchedBags, time.Now())
	result.StockpileRisks = stockpileRisks

	// 生成告警
	for _, br := range chainBreaks {
		result.Alerts = append(result.Alerts, c.GenerateAlertFromBreak(br))
	}

	for _, anomaly := range anomalies {
		result.Alerts = append(result.Alerts, c.GenerateAlertFromAnomaly(anomaly))
	}

	for _, risk := range stockpileRisks {
		result.Alerts = append(result.Alerts, c.GenerateAlertFromUndelivered(risk))
	}

	return result, nil
}
