package services

import (
	"sync"
	"time"

	"cuaca-bmkg-go/models"
)

const maxHistoryItems = 10

// cacheEntry menyimpan laporan cuaca beserta waktu kedaluwarsanya (unexported).
type cacheEntry struct {
	report    models.WeatherReport
	expiresAt time.Time
}

// CacheStore menerapkan Encapsulation (OOP di Go):
// Seluruh field internal (items, history, ttl, mu) ditulis dengan huruf kecil (unexported)
// sehingga tidak bisa diubah langsung dari package lain, dan hanya diakses lewat method publik.
type CacheStore struct {
	items   map[string]cacheEntry // Map untuk menyimpan cache prakiraan cuaca per kode adm4
	history []models.HistoryItem  // Slice untuk menyimpan maksimal 10 riwayat pencarian terakhir
	ttl     time.Duration         // Masa berlaku cache (misalnya 10 menit)
	mu      sync.RWMutex          // Mutex agar aman diakses bersamaan oleh banyak request HTTP
}

// NewCacheStore membuat instance CacheStore baru dengan TTL tertentu.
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

// Get mengambil data cuaca dari cache jika kode adm4 ada dan belum kedaluwarsa.
// Menggunakan operator logika (! dan ||) untuk memeriksa validitas input dan masa berlaku cache.
func (c *CacheStore) Get(adm4 string) (models.WeatherReport, bool) {
	if adm4 == "" {
		return models.WeatherReport{}, false
	}

	c.mu.RLock()
	entry, ada := c.items[adm4]
	c.mu.RUnlock()

	// Operator logika (! dan ||): jika tidak ada di map atau sudah lewat waktu TTL, anggap cache miss
	if !ada || time.Now().After(entry.expiresAt) {
		return models.WeatherReport{}, false
	}

	// Tandai bahwa data berasal dari cache (bool)
	hasil := entry.report
	hasil.FromCache = true
	return hasil, true
}

// Set menyimpan hasil prakiraan cuaca ke dalam map cache dan memperbarui slice riwayat pencarian.
func (c *CacheStore) Set(adm4 string, report models.WeatherReport) {
	// Operator logika (||): tolak penyimpanan jika kode adm4 kosong atau data prakiraan kosong
	if adm4 == "" || len(report.Prakiraan) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Simpan ke map dengan masa berlaku TTL
	c.items[adm4] = cacheEntry{
		report:    report,
		expiresAt: time.Now().Add(c.ttl),
	}

	// Catat ke riwayat pencarian menggunakan method LabelWilayah() hasil Struct Embedding
	itemBaru := models.HistoryItem{
		ADM4:        adm4,
		Label:       report.LabelWilayah(),
		DiaksesPada: time.Now().Format("15:04:05"),
	}

	// Hapus entri lama dengan adm4 yang sama agar tidak duplikat di daftar riwayat
	riwayatBaru := make([]models.HistoryItem, 0, maxHistoryItems)
	riwayatBaru = append(riwayatBaru, itemBaru)

	for _, item := range c.history {
		if item.ADM4 != adm4 && len(riwayatBaru) < maxHistoryItems {
			riwayatBaru = append(riwayatBaru, item)
		}
	}

	c.history = riwayatBaru
}

// GetHistory mengembalikan salinan slice riwayat pencarian (maksimal 10 terakhir)
// agar slice internal tetap terlindungi oleh prinsip Encapsulation.
func (c *CacheStore) GetHistory() []models.HistoryItem {
	c.mu.RLock()
	defer c.mu.RUnlock()

	salinan := make([]models.HistoryItem, len(c.history))
	copy(salinan, c.history)
	return salinan
}
