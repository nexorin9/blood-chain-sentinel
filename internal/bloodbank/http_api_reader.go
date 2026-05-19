package bloodbank

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HttpApiReader struct {
	apiUrl    string
	httpClient *http.Client
}

type BloodBankApiResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    []map[string]interface{} `json:"data"`
}

func NewHttpApiReader(apiUrl string) *HttpApiReader {
	return &HttpApiReader{
		apiUrl: apiUrl,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (r *HttpApiReader) ReadBloodProducts() ([]BloodProduct, error) {
	resp, err := r.httpClient.Get(r.apiUrl)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var apiResp BloodBankApiResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse API response: %w", err)
	}

	if apiResp.Code != 0 {
		return nil, fmt.Errorf("API returned error code %d: %s", apiResp.Code, apiResp.Message)
	}

	products := make([]BloodProduct, 0, len(apiResp.Data))
	for i, raw := range apiResp.Data {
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

func (r *HttpApiReader) Close() error {
	return nil
}

func (r *HttpApiReader) SetHttpClient(client *http.Client) {
	r.httpClient = client
}

type MockHttpApiReader struct {
	Products []BloodProduct
	Err      error
}

func (m *MockHttpApiReader) ReadBloodProducts() ([]BloodProduct, error) {
	if m.Err != nil {
		return nil, m.Err
	}
	return m.Products, nil
}

func (m *MockHttpApiReader) Close() error {
	return nil
}

type BufferBloodBankReader struct {
	products []BloodProduct
	idx      int
}

func NewBufferBloodBankReader(products []BloodProduct) *BufferBloodBankReader {
	return &BufferBloodBankReader{products: products, idx: 0}
}

func (b *BufferBloodBankReader) ReadBloodProducts() ([]BloodProduct, error) {
	if b.idx >= len(b.products) {
		return []BloodProduct{}, nil
	}
	result := b.products[b.idx:]
	b.idx = len(b.products)
	return result, nil
}

func (b *BufferBloodBankReader) Close() error {
	return nil
}

func ParseBloodBankResponse(body []byte) (*BloodBankApiResponse, error) {
	var apiResp BloodBankApiResponse
	if err := json.Unmarshal(body, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to parse BloodBank API response: %w", err)
	}
	return &apiResp, nil
}

func BuildBloodBankQueryParams(bagID, bloodType, componentType string, includeExpired bool) string {
	params := fmt.Sprintf("bag_id=%s&blood_type=%s&component_type=%s&include_expired=%v",
		bagID, bloodType, componentType, includeExpired)
	return params
}

func SerializeBloodProducts(products []BloodProduct) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	if err := enc.Encode(products); err != nil {
		return nil, fmt.Errorf("failed to serialize blood products: %w", err)
	}
	return buf.Bytes(), nil
}