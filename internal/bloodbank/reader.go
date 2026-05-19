package bloodbank

import (
	"fmt"
	"time"
)

type BloodProduct struct {
	BagID          string    `json:"bag_id"`
	BloodType      string    `json:"blood_type"`
	RhFactor       string    `json:"rh_factor"`
	ComponentType  string    `json:"component_type"`
	ExpiryTime     time.Time `json:"expiry_time"`
	StorageTempMin float64   `json:"storage_temp_min"`
	StorageTempMax float64   `json:"storage_temp_max"`
	OutboundTime   time.Time `json:"outbound_time"`
	Destination    string    `json:"destination"`
}

func (bp *BloodProduct) IsExpired() bool {
	return time.Now().After(bp.ExpiryTime)
}

func (bp *BloodProduct) GetTemperatureThreshold() (min, max float64) {
	return bp.StorageTempMin, bp.StorageTempMax
}

type BloodBankReader interface {
	ReadBloodProducts() ([]BloodProduct, error)
	Close() error
}

type ValidationError struct {
	Field   string
	Message string
}

func (ve *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", ve.Field, ve.Message)
}

func ValidateBloodProduct(bp *BloodProduct) error {
	if bp.BagID == "" {
		return &ValidationError{Field: "bag_id", Message: "bag_id cannot be empty"}
	}
	if bp.BloodType == "" {
		return &ValidationError{Field: "blood_type", Message: "blood_type cannot be empty"}
	}
	validBloodTypes := map[string]bool{"A": true, "B": true, "AB": true, "O": true}
	if !validBloodTypes[bp.BloodType] {
		return &ValidationError{Field: "blood_type", Message: "blood_type must be A, B, AB, or O"}
	}
	if bp.RhFactor != "positive" && bp.RhFactor != "negative" {
		return &ValidationError{Field: "rh_factor", Message: "rh_factor must be positive or negative"}
	}
	if bp.ComponentType == "" {
		return &ValidationError{Field: "component_type", Message: "component_type cannot be empty"}
	}
	if bp.StorageTempMin >= bp.StorageTempMax {
		return &ValidationError{Field: "storage_temp", Message: "storage_temp_min must be less than storage_temp_max"}
	}
	return nil
}