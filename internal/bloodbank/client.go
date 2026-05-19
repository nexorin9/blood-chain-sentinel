package bloodbank

import (
	"fmt"
	"os"
	"sync"
)

type BloodBankClient struct {
	apiUrl    string
	reader    BloodBankReader
	products  map[string]*BloodProduct
	mu        sync.RWMutex
	useRemote bool
}

func NewBloodBankClient(apiUrl string, reader BloodBankReader) *BloodBankClient {
	return &BloodBankClient{
		apiUrl:   apiUrl,
		reader:   reader,
		products: make(map[string]*BloodProduct),
		useRemote: apiUrl != "",
	}
}

func (c *BloodBankClient) FetchBloodProducts() error {
	records, err := c.reader.ReadBloodProducts()
	if err != nil {
		return fmt.Errorf("failed to fetch blood products: %w", err)
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.products = make(map[string]*BloodProduct, len(records))
	for i := range records {
		c.products[records[i].BagID] = &records[i]
	}

	return nil
}

func (c *BloodBankClient) FetchWithFallback(filePath string) error {
	if c.useRemote && c.reader != nil {
		if err := c.FetchBloodProducts(); err == nil {
			return nil
		}
	}

	jsonReader := NewJSONFileReader(filePath)
	c.reader = jsonReader
	return c.FetchBloodProducts()
}

func (c *BloodBankClient) GetBloodProductByBagID(bagID string) (*BloodProduct, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	product, ok := c.products[bagID]
	return product, ok
}

func (c *BloodBankClient) GetAllBloodProducts() []*BloodProduct {
	c.mu.RLock()
	defer c.mu.RUnlock()

	products := make([]*BloodProduct, 0, len(c.products))
	for _, p := range c.products {
		products = append(products, p)
	}
	return products
}

func (c *BloodBankClient) GetBloodProductsByType(bloodType string) []*BloodProduct {
	c.mu.RLock()
	defer c.mu.RUnlock()

	products := make([]*BloodProduct, 0)
	for _, p := range c.products {
		if p.BloodType == bloodType {
			products = append(products, p)
		}
	}
	return products
}

func (c *BloodBankClient) GetBloodProductsByComponent(componentType string) []*BloodProduct {
	c.mu.RLock()
	defer c.mu.RUnlock()

	products := make([]*BloodProduct, 0)
	for _, p := range c.products {
		if p.ComponentType == componentType {
			products = append(products, p)
		}
	}
	return products
}

func (c *BloodBankClient) GetExpiredProducts() []*BloodProduct {
	c.mu.RLock()
	defer c.mu.RUnlock()

	products := make([]*BloodProduct, 0)
	for _, p := range c.products {
		if p.IsExpired() {
			products = append(products, p)
		}
	}
	return products
}

func (c *BloodBankClient) GetProductsByDestination(destination string) []*BloodProduct {
	c.mu.RLock()
	defer c.mu.RUnlock()

	products := make([]*BloodProduct, 0)
	for _, p := range c.products {
		if p.Destination == destination {
			products = append(products, p)
		}
	}
	return products
}

func (c *BloodBankClient) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}

func (c *BloodBankClient) ReloadFromFile(filePath string) error {
	jsonReader := NewJSONFileReader(filePath)
	c.reader = jsonReader
	return c.FetchBloodProducts()
}

func NewBloodBankClientFromFile(filePath string) (*BloodBankClient, error) {
	client := NewBloodBankClient("", nil)
	if err := client.ReloadFromFile(filePath); err != nil {
		return nil, err
	}
	return client, nil
}

func NewBloodBankClientFromEnvOrFile(filePath string, apiUrl string) (*BloodBankClient, error) {
	client := NewBloodBankClient(apiUrl, nil)
	if apiUrl != "" {
		httpReader := NewHttpApiReader(apiUrl)
		client.reader = httpReader
		if err := client.FetchBloodProducts(); err != nil {
			return nil, fmt.Errorf("failed to fetch from API, falling back to file: %w", err)
		}
		return client, nil
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, fmt.Errorf("file not found: %s", filePath)
	}
	if err := client.ReloadFromFile(filePath); err != nil {
		return nil, err
	}
	return client, nil
}