package services

import (
	"sync"
	"time"

	"cuaca-bmkg-go/models"
)

const maxHistoryItems = 10

type cacheEntry struct {
	report    models.WeatherReport
	expiresAt time.Time
}

// CacheStore menyimpan cache cuaca dan riwayat pencarian (field unexported untuk enkapsulasi).
type CacheStore struct {
	items   map[string]cacheEntry
	history []models.HistoryItem
	ttl     time.Duration
	mu      sync.RWMutex
}

func NewCacheStore(ttl time.Duration) *CacheStore {
	if ttl <= 0 {
		ttl = 10 * time.Minute
	}
	return &CacheStore{
		items:   make(map[string]cacheEntry),
		history: make([]models.HistoryItem, 0, maxHistoryItems),
		ttl:     ttl,
	}
}

func (c *CacheStore) Get(adm4 string) (models.WeatherReport, bool) {
	if adm4 == "" {
		return models.WeatherReport{}, false
	}

	c.mu.RLock()
	entry, ada := c.items[adm4]
	c.mu.RUnlock()

	if !ada || time.Now().After(entry.expiresAt) {
		return models.WeatherReport{}, false
	}

	hasil := entry.report
	hasil.FromCache = true
	return hasil, true
}

func (c *CacheStore) Set(adm4 string, report models.WeatherReport) {
	if adm4 == "" || len(report.Prakiraan) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[adm4] = cacheEntry{
		report:    report,
		expiresAt: time.Now().Add(c.ttl),
	}

	itemBaru := models.HistoryItem{
		ADM4:        adm4,
		Label:       report.LabelWilayah(),
		DiaksesPada: time.Now().Format("15:04:05"),
	}

	riwayatBaru := make([]models.HistoryItem, 0, maxHistoryItems)
	riwayatBaru = append(riwayatBaru, itemBaru)

	for _, item := range c.history {
		if item.ADM4 != adm4 && len(riwayatBaru) < maxHistoryItems {
			riwayatBaru = append(riwayatBaru, item)
		}
	}

	c.history = riwayatBaru
}

func (c *CacheStore) GetHistory() []models.HistoryItem {
	c.mu.RLock()
	defer c.mu.RUnlock()

	salinan := make([]models.HistoryItem, len(c.history))
	copy(salinan, c.history)
	return salinan
}
