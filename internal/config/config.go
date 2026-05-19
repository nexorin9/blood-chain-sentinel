package config

import (
	"os"
	"strconv"
)

// Config 系统配置
type Config struct {
	Port                    string // 监听端口
	HisApiUrl               string // HIS API 地址
	IotApiUrl               string // IoT API 地址
	BloodBankApiUrl         string // 血库 API 地址
	WxWebhookUrl            string // 企业微信 Webhook 地址
	PollingIntervalSeconds int    // 轮询间隔（秒）
	ChainBreakThresholdHours int   // 断裂阈值（小时）
	AlertRetryTimes         int    // 告警重试次数
}

// LoadConfigFromEnv 从环境变量加载配置
func LoadConfigFromEnv() (*Config, error) {
	cfg := &Config{
		Port:                    getEnv("PORT", "8080"),
		HisApiUrl:               getEnv("HIS_API_URL", ""),
		IotApiUrl:               getEnv("IOT_API_URL", ""),
		BloodBankApiUrl:         getEnv("BLOODBANK_API_URL", ""),
		WxWebhookUrl:            getEnv("WX_WEBHOOK_URL", ""),
		PollingIntervalSeconds:  getEnvInt("POLLING_INTERVAL_SECONDS", 300),
		ChainBreakThresholdHours: getEnvInt("CHAIN_BREAK_THRESHOLD_HOURS", 24),
		AlertRetryTimes:         getEnvInt("ALERT_RETRY_TIMES", 3),
	}
	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if intVal, err := strconv.Atoi(val); err == nil {
			return intVal
		}
	}
	return defaultVal
}