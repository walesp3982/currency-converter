package exchange

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type ExchangeRateCache struct {
	mu        sync.RWMutex
	Rates     ConversionRates
	Timestamp time.Time
}

func newExchangeCache(rates ConversionRates) ExchangeRateCache {
	return ExchangeRateCache{
		mu:        sync.RWMutex{},
		Rates:     rates,
		Timestamp: time.Now(),
	}
}

func (e *ExchangeRateCache) GetRate(to string) *float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()

	rate, ok := e.Rates[to]
	if !ok {
		return nil
	}
	return &rate
}

func (e *ExchangeRateCache) IsValid(duration time.Duration) bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.Timestamp.Add(duration).After(time.Now())
}

func (e *ExchangeRateCache) Update(new ConversionRates) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.Rates = new
	e.Timestamp = time.Now()
}

type Cache struct {
	mu         sync.RWMutex
	Conversion map[string]*ExchangeRateCache
	ttl        time.Duration
}

func NewCache(ttl time.Duration) Cache {
	return Cache{
		mu:         sync.RWMutex{},
		ttl:        ttl,
		Conversion: make(map[string]*ExchangeRateCache),
	}
}

func (c *Cache) IsExistExchange(from string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	_, ok := c.Conversion[from]

	return ok
}

func (c *Cache) IsValidExchange(from string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, ok := c.Conversion[from]

	if !ok {
		panic("")
	}

	if value.IsValid(c.ttl) {
		return true
	}
	return false
}

func (c *Cache) GetExchange(from string) *ConversionRates {
	c.mu.RLock()
	defer c.mu.RUnlock()

	exchange := c.Conversion[from]

	return &exchange.Rates
}

func (c *Cache) UpdateRate(from string, rates ConversionRates) {
	c.mu.Lock()
	defer c.mu.Unlock()

	actual := c.Conversion[from]

	if actual == nil {
		panic("actual cache from rate " + from + "not found")
	}

	actual.Update(rates)
}

func (c *Cache) AddNewRate(from string, rates ConversionRates) {
	if c.IsExistExchange(from) {
		panic("Error: found cache")
	}

	exchangeCache := newExchangeCache(rates)
	c.Conversion[from] = &exchangeCache
}

func (c *Cache) SaveInFile(path string) {
	file, err := os.Create(path)

	if err != nil {
		panic(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.Encode(c)
}

func (c *Cache) GetByFile(path string) {
	_, err := os.Stat(path)

	if err != nil {
		os.Create(path)
	}

	file, err := os.Open(path)

	if err != nil {
		panic(err)
	}

	defer file.Close()

	decoder := json.NewDecoder(file)
	decoder.Decode(c)
}
