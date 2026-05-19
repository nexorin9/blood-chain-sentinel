package bloodbank

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type JSONFileReader struct {
	filePath string
}

func NewJSONFileReader(filePath string) *JSONFileReader {
	return &JSONFileReader{filePath: filePath}
}

func (r *JSONFileReader) ReadBloodProducts() ([]BloodProduct, error) {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", r.filePath, err)
	}

	var rawRecords []map[string]interface{}
	if err := json.Unmarshal(data, &rawRecords); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	products := make([]BloodProduct, 0, len(rawRecords))
	for i, raw := range rawRecords {
		product, err := parseBloodProductFromMap(raw)
		if err != nil {
			return nil, fmt.Errorf("failed to parse record %d: %w", i, err)
		}
		if err := ValidateBloodProduct(product); err != nil {
			return nil, fmt.Errorf("validation failed for record %d: %w", i, err)
		}
		products = append(products, *product)
	}

	return products, nil
}

func (r *JSONFileReader) Close() error {
	return nil
}

func parseBloodProductFromMap(m map[string]interface{}) (*BloodProduct, error) {
	bp := &BloodProduct{}

	if v, ok := m["bag_id"].(string); ok {
		bp.BagID = v
	}
	if v, ok := m["blood_type"].(string); ok {
		bp.BloodType = v
	}
	if v, ok := m["rh_factor"].(string); ok {
		bp.RhFactor = v
	}
	if v, ok := m["component_type"].(string); ok {
		bp.ComponentType = v
	}
	if v, ok := m["destination"].(string); ok {
		bp.Destination = v
	}

	if v, ok := m["expiry_time"].(string); ok {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return nil, fmt.Errorf("failed to parse expiry_time: %w", err)
		}
		bp.ExpiryTime = t
	}
	if v, ok := m["outbound_time"].(string); ok {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			return nil, fmt.Errorf("failed to parse outbound_time: %w", err)
		}
		bp.OutboundTime = t
	}

	if v, ok := m["storage_temp_min"].(float64); ok {
		bp.StorageTempMin = v
	}
	if v, ok := m["storage_temp_max"].(float64); ok {
		bp.StorageTempMax = v
	}

	return bp, nil
}