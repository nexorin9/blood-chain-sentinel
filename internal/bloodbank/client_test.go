package bloodbank

import (
	"os"
	"testing"
	"time"
)

func TestJSONFileReader(t *testing.T) {
	content := `[
		{
			"bag_id": "BAG001",
			"blood_type": "A",
			"rh_factor": "positive",
			"component_type": "red_blood_cell",
			"expiry_time": "2026-12-31T23:59:59Z",
			"storage_temp_min": 2.0,
			"storage_temp_max": 6.0,
			"outbound_time": "2026-05-01T10:00:00Z",
			"destination": "3号病房"
		}
	]`
	tmpFile, err := os.CreateTemp("", "blood_products_*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	reader := NewJSONFileReader(tmpFile.Name())
	products, err := reader.ReadBloodProducts()
	if err != nil {
		t.Fatalf("ReadBloodProducts failed: %v", err)
	}

	if len(products) != 1 {
		t.Fatalf("expected 1 product, got %d", len(products))
	}
	if products[0].BagID != "BAG001" {
		t.Errorf("expected BagID BAG001, got %s", products[0].BagID)
	}
	if products[0].BloodType != "A" {
		t.Errorf("expected BloodType A, got %s", products[0].BloodType)
	}
}

func TestValidateBloodProduct(t *testing.T) {
	validProduct := &BloodProduct{
		BagID:          "BAG001",
		BloodType:      "A",
		RhFactor:       "positive",
		ComponentType:  "red_blood_cell",
		StorageTempMin: 2.0,
		StorageTempMax: 6.0,
	}
	if err := ValidateBloodProduct(validProduct); err != nil {
		t.Errorf("expected no error for valid product, got %v", err)
	}

	emptyBagID := &BloodProduct{
		BagID:          "",
		BloodType:      "A",
		RhFactor:       "positive",
		ComponentType:  "red_blood_cell",
		StorageTempMin: 2.0,
		StorageTempMax: 6.0,
	}
	if err := ValidateBloodProduct(emptyBagID); err == nil {
		t.Error("expected error for empty bag_id")
	}

	invalidBloodType := &BloodProduct{
		BagID:          "BAG001",
		BloodType:      "X",
		RhFactor:       "positive",
		ComponentType:  "red_blood_cell",
		StorageTempMin: 2.0,
		StorageTempMax: 6.0,
	}
	if err := ValidateBloodProduct(invalidBloodType); err == nil {
		t.Error("expected error for invalid blood_type")
	}

	invalidTemp := &BloodProduct{
		BagID:          "BAG001",
		BloodType:      "A",
		RhFactor:       "positive",
		ComponentType:  "red_blood_cell",
		StorageTempMin: 6.0,
		StorageTempMax: 2.0,
	}
	if err := ValidateBloodProduct(invalidTemp); err == nil {
		t.Error("expected error when temp_min >= temp_max")
	}
}

func TestBloodProductIsExpired(t *testing.T) {
	expired := &BloodProduct{
		BagID:      "BAG001",
		ExpiryTime: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if !expired.IsExpired() {
		t.Error("expected expired product to be expired")
	}

	notExpired := &BloodProduct{
		BagID:      "BAG002",
		ExpiryTime: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	if notExpired.IsExpired() {
		t.Error("expected non-expired product to not be expired")
	}
}

func TestBloodBankClientGetBloodProductByBagID(t *testing.T) {
	client := NewBloodBankClient("", nil)
	client.products = map[string]*BloodProduct{
		"BAG001": {
			BagID:         "BAG001",
			BloodType:     "A",
			RhFactor:      "positive",
			ComponentType: "red_blood_cell",
		},
	}

	product, ok := client.GetBloodProductByBagID("BAG001")
	if !ok {
		t.Error("expected to find BAG001")
	}
	if product.BloodType != "A" {
		t.Errorf("expected BloodType A, got %s", product.BloodType)
	}

	_, ok = client.GetBloodProductByBagID("NOTEXIST")
	if ok {
		t.Error("expected NOTEXIST to not be found")
	}
}

func TestBloodBankClientGetBloodProductsByType(t *testing.T) {
	client := NewBloodBankClient("", nil)
	client.products = map[string]*BloodProduct{
		"BAG001": {BagID: "BAG001", BloodType: "A"},
		"BAG002": {BagID: "BAG002", BloodType: "B"},
		"BAG003": {BagID: "BAG003", BloodType: "A"},
	}

	products := client.GetBloodProductsByType("A")
	if len(products) != 2 {
		t.Errorf("expected 2 products of type A, got %d", len(products))
	}
}

func TestBloodBankClientGetExpiredProducts(t *testing.T) {
	client := NewBloodBankClient("", nil)
	client.products = map[string]*BloodProduct{
		"BAG001": {BagID: "BAG001", ExpiryTime: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)},
		"BAG002": {BagID: "BAG002", ExpiryTime: time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)},
	}

	expired := client.GetExpiredProducts()
	if len(expired) != 1 {
		t.Errorf("expected 1 expired product, got %d", len(expired))
	}
	if expired[0].BagID != "BAG001" {
		t.Errorf("expected expired product BAG001, got %s", expired[0].BagID)
	}
}

func TestMockHttpApiReader(t *testing.T) {
	mock := &MockHttpApiReader{
		Products: []BloodProduct{
			{BagID: "BAG001", BloodType: "A"},
		},
	}

	products, err := mock.ReadBloodProducts()
	if err != nil {
		t.Fatalf("MockHttpApiReader failed: %v", err)
	}
	if len(products) != 1 {
		t.Errorf("expected 1 product, got %d", len(products))
	}

	mock.Err = os.ErrNotExist
	_, err = mock.ReadBloodProducts()
	if err == nil {
		t.Error("expected error when MockHttpApiReader has Err set")
	}
}

func TestBufferBloodBankReader(t *testing.T) {
	products := []BloodProduct{
		{BagID: "BAG001"},
		{BagID: "BAG002"},
	}

	reader := NewBufferBloodBankReader(products)

	result1, err := reader.ReadBloodProducts()
	if err != nil {
		t.Fatalf("first read failed: %v", err)
	}
	if len(result1) != 2 {
		t.Errorf("expected 2 products on first read, got %d", len(result1))
	}

	result2, err := reader.ReadBloodProducts()
	if err != nil {
		t.Fatalf("second read failed: %v", err)
	}
	if len(result2) != 0 {
		t.Errorf("expected 0 products on second read, got %d", len(result2))
	}
}

func TestNewBloodBankClientFromEnvOrFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "blood_products_*.json")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	content := `[{"bag_id": "BAG001", "blood_type": "A", "rh_factor": "positive", "component_type": "red_blood_cell", "storage_temp_min": 2.0, "storage_temp_max": 6.0}]`
	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	client, err := NewBloodBankClientFromEnvOrFile(tmpFile.Name(), "")
	if err != nil {
		t.Fatalf("NewBloodBankClientFromEnvOrFile failed: %v", err)
	}

	product, ok := client.GetBloodProductByBagID("BAG001")
	if !ok {
		t.Fatal("expected to find BAG001")
	}
	if product.BloodType != "A" {
		t.Errorf("expected BloodType A, got %s", product.BloodType)
	}
}