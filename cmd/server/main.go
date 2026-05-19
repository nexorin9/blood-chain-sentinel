package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"blood-chain-sentinel/internal/config"
	"blood-chain-sentinel/internal/engine"
	"blood-chain-sentinel/internal/iot"
	"blood-chain-sentinel/internal/his"
	"blood-chain-sentinel/internal/bloodbank"
	"blood-chain-sentinel/internal/store"
	"blood-chain-sentinel/internal/sensitive"
	"blood-chain-sentinel/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfigFromEnv()
	if err != nil {
		log.Printf("配置加载失败，使用默认配置: %v", err)
		cfg = &config.Config{
			Port:                     "8080",
			PollingIntervalSeconds:   300,
			ChainBreakThresholdHours: 24,
			AlertRetryTimes:          3,
		}
	}

	// 初始化数据库
	alertStore, err := store.NewAlertStore("alerts.db")
	if err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer alertStore.Close()

	// 初始化数据读取器（支持降级）
	iotClient := iot.NewIoTClient(cfg.IotApiUrl, 0)
	hisClient := his.NewHisClient(cfg.HisApiUrl, "", "")
	bloodBankClient := bloodbank.NewBloodBankClient(cfg.BloodBankApiUrl, nil)

	// 初始化引擎
	correlator := engine.NewCorrelator(cfg.ChainBreakThresholdHours)
	cardGenerator := engine.NewCardGenerator()

	// 脱敏器
	masker := sensitive.NewMasker()

	// 初始化 Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// CORS 中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	})

	// JSON 响应中间件
	r.Use(func(c *gin.Context) {
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Next()
	})

	// 注册路由
	registerRoutes(r, cfg, alertStore, iotClient, hisClient, bloodBankClient, correlator, cardGenerator, masker)

	// 启动服务
	addr := ":" + cfg.Port
	log.Printf("冷链哨兵 API 服务启动于 %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

// registerRoutes 注册所有路由
func registerRoutes(r *gin.Engine, cfg *config.Config, alertStore *store.AlertStore,
	iotClient *iot.IoTClient, hisClient *his.HisClient, bloodBankClient *bloodbank.BloodBankClient,
	correlator *engine.Correlator, cardGenerator *engine.CardGenerator, masker *sensitive.Masker) {

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		// GET /api/alerts - 返回所有告警列表
		api.GET("/alerts", func(c *gin.Context) {
			alertType := c.Query("alert_type")
			severity := c.Query("severity")
			bagID := c.Query("bag_id")

			alerts, err := alertStore.GetAlerts(alertType, severity, bagID, 100, 0)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// 脱敏处理
			for i := range alerts {
				alerts[i] = masker.DesensitizeAlert(&alerts[i])
			}

			c.JSON(http.StatusOK, gin.H{
				"alerts": alerts,
				"total":  len(alerts),
			})
		})

		// GET /api/alerts/:id - 返回单个告警详情
		api.GET("/alerts/:id", func(c *gin.Context) {
			id := c.Param("id")
			alert, err := alertStore.GetAlertByID(id)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "告警不存在"})
				return
			}

			// 脱敏处理
			desensitized := masker.DesensitizeAlert(alert)

			c.JSON(http.StatusOK, desensitized)
		})

		// GET /api/cards/:bag_id - 返回指定血袋的冷链传导卡
		api.GET("/cards/:bag_id", func(c *gin.Context) {
			bagID := c.Param("bag_id")

			card, err := alertStore.GetConveyorCard(bagID)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "传导卡不存在"})
				return
			}

			// 脱敏处理
			card = masker.DesensitizeConveyorCard(card)

			c.JSON(http.StatusOK, card)
		})

		// GET /api/stats - 返回告警统计数据
		api.GET("/stats", func(c *gin.Context) {
			stats, err := alertStore.GetAlertStats()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			c.JSON(http.StatusOK, stats)
		})

		// POST /api/query - 高级查询接口
		api.POST("/query", func(c *gin.Context) {
			var query struct {
				PatientID string `json:"patient_id"`
				StartTime string `json:"start_time"`
				EndTime   string `json:"end_time"`
				AlertType string `json:"alert_type"`
				Severity  string `json:"severity"`
				Limit     int    `json:"limit"`
				Offset    int    `json:"offset"`
			}

			if err := c.ShouldBindJSON(&query); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求参数"})
				return
			}

			if query.Limit <= 0 {
				query.Limit = 50
			}

			alerts, err := alertStore.QueryAlerts(query.PatientID, query.StartTime, query.EndTime, query.AlertType, query.Severity, query.Limit, query.Offset)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}

			// 脱敏处理
			for i := range alerts {
				alerts[i] = masker.DesensitizeAlert(&alerts[i])
			}

			c.JSON(http.StatusOK, gin.H{
				"alerts": alerts,
				"total":  len(alerts),
			})
		})

		// POST /api/run-correlation - 手动触发关联引擎（用于测试）
		api.POST("/run-correlation", func(c *gin.Context) {
			// 获取所有数据
			tempRecords, err := iotClient.FetchWithFallback(context.Background())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "IoT 数据读取失败: " + err.Error()})
				return
			}

			transfusionRecords, err := hisClient.FetchTransfusionRecords()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "HIS 数据读取失败: " + err.Error()})
				return
			}

			bloodProductsRaw := bloodBankClient.GetAllBloodProducts()

			// 转换为引擎需要的类型
			var bloodProducts []models.BloodProduct
			for _, bp := range bloodProductsRaw {
				bloodProducts = append(bloodProducts, models.BloodProduct{
					BagID:           bp.BagID,
					BloodType:       bp.BloodType,
					RhType:          bp.RhFactor,
					ComponentType:   bp.ComponentType,
					ExpiryTime:      bp.ExpiryTime,
					StorageTempMin:  bp.StorageTempMin,
					StorageTempMax:  bp.StorageTempMax,
					CollectionTime:  bp.OutboundTime, // 使用出库时间作为采集时间
					DonorID:         "",
				})
			}

			var transfusions []models.TransfusionExecution
			for _, tr := range transfusionRecords {
				transfusions = append(transfusions, models.TransfusionExecution{
					BagID:     tr.BagID,
					PatientID: tr.PatientID,
					NurseID:   tr.NurseID,
					DeptCode:  tr.DeptCode,
					DeptName:  tr.DeptName,
					StartTime: tr.StartTime,
					EndTime:   tr.EndTime,
					Status:    models.TransfusionStatus(tr.Status),
					Location:  tr.Location,
					DoctorID:  tr.DoctorID,
					OrderNo:   tr.OrderNo,
				})
			}

			// 执行关联
			correlationResult, err := correlator.Correlate(tempRecords, transfusions, bloodProducts)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "关联引擎执行失败: " + err.Error()})
				return
			}

			// 生成告警并存储
			var savedAlerts []interface{}
			for _, alert := range correlationResult.Alerts {
				savedID, err := alertStore.SaveAlert(&alert)
				if err != nil {
					log.Printf("告警存储失败: %v", err)
					continue
				}
				alert.AlertID = savedID
				savedAlerts = append(savedAlerts, alert)
			}

			c.JSON(http.StatusOK, gin.H{
				"message":            "关联完成",
				"alerts_generated":   len(savedAlerts),
				"correlation_result": correlationResult,
			})
		})

		// GET /api/blood-banks - 获取所有血袋信息
		api.GET("/blood-banks", func(c *gin.Context) {
			products := bloodBankClient.GetAllBloodProducts()
			c.JSON(http.StatusOK, gin.H{"blood_products": products})
		})

		// GET /api/transfusions - 获取输注记录
		api.GET("/transfusions", func(c *gin.Context) {
			transfusions, err := hisClient.FetchTransfusionRecords()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			// 脱敏处理
			for i := range transfusions {
				transfusions[i].PatientID = masker.MaskPatientID(transfusions[i].PatientID)
				transfusions[i].NurseID = masker.MaskNurseID(transfusions[i].NurseID)
			}
			c.JSON(http.StatusOK, gin.H{"transfusions": transfusions})
		})

		// GET /api/temperatures - 获取温度记录
		api.GET("/temperatures", func(c *gin.Context) {
			records, err := iotClient.FetchWithFallback(context.Background())
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"temperatures": records})
		})
	}

	// 信号处理优雅关闭
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan
		log.Println("收到关闭信号，正在停止服务...")
		os.Exit(0)
	}()
}