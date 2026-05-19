package models

import "time"

// BloodProduct 血袋信息
type BloodProduct struct {
	BagID           string    `json:"bag_id"`            // 血袋编号
	BloodType       string    `json:"blood_type"`        // 血型：ABO系统（如A、B、AB、O）
	RhType          string    `json:"rh_type"`           // Rh血型：阳性(+) / 阴性(-)
	ComponentType   string    `json:"component_type"`    // 血液成分类型：红细胞/血浆/血小板/冷沉淀
	ExpiryTime      time.Time `json:"expiry_time"`       // 有效期
	StorageTempMin  float64   `json:"storage_temp_min"`  // 存储温度下限（°C）
	StorageTempMax  float64   `json:"storage_temp_max"`  // 存储温度上限（°C）
	CollectionTime  time.Time `json:"collection_time"`  // 采集时间
	DonorID         string    `json:"donor_id"`          // 献血者编号
}

// GetTemperatureThreshold 获取该血袋的存储温度阈值
func (bp *BloodProduct) GetTemperatureThreshold() TemperatureThreshold {
	return TemperatureThreshold{
		MinTemp: bp.StorageTempMin,
		MaxTemp: bp.StorageTempMax,
	}
}