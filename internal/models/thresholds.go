package models

// TemperatureThreshold 温度阈值
type TemperatureThreshold struct {
	MinTemp float64 // 最低温度（°C）
	MaxTemp float64 // 最高温度（°C）
}

// ComponentType 血液成分类型
type ComponentType string

const (
	ComponentTypeRedBloodCell  ComponentType = "红细胞"  // 红细胞
	ComponentTypePlasma        ComponentType = "血浆"    // 血浆
	ComponentTypePlatelet      ComponentType = "血小板" // 血小板
	ComponentTypeCryoprecipitate ComponentType = "冷沉淀" // 冷沉淀
	ComponentTypeWholeBlood    ComponentType = "全血"   // 全血
)

// BloodComponentThresholds 血液成分温度阈值常量
// 参考国家卫健委《临床输血技术规范》和血站相关标准
var BloodComponentThresholds = map[string]TemperatureThreshold{
	"红细胞":   {MinTemp: 2.0, MaxTemp: 6.0},   // 红细胞悬液：2-6°C
	"血浆":     {MinTemp: -25.0, MaxTemp: -18.0}, // 新鲜冰冻血浆：-25°C以下
	"血小板":   {MinTemp: 20.0, MaxTemp: 24.0}, // 血小板：20-24°C，轻微震荡
	"冷沉淀":   {MinTemp: -25.0, MaxTemp: -18.0}, // 冷沉淀：-25°C以下
	"全血":     {MinTemp: 2.0, MaxTemp: 6.0},   // 全血：2-6°C
}

// LocationBreakPoint 位置对应的断裂责任节点
var LocationBreakPoint = map[string]string{
	"血库冰箱":   "血库",
	"血库暂存":   "血库",
	"运输箱":    "运输",
	"运输车":    "运输",
	"病区冰箱":   "病区",
	"病区暂存":   "病区",
	"护士站":    "病区",
	"输血科":    "血库",
}

// GetBreakNodeByLocation 根据位置获取断裂责任节点
func GetBreakNodeByLocation(location string) string {
	if node, ok := LocationBreakPoint[location]; ok {
		return node
	}
	return "未知"
}