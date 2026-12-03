package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"cuaca-bmkg-go/models"
	"cuaca-bmkg-go/services"
)

// ErrorResponse adalah format respons JSON terstruktur untuk semua status error (400, 404, 500, 502).
type ErrorResponse struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// WeatherHandler mengelola endpoint HTTP JSON untuk data cuaca, daftar wilayah, dan riwayat.
// Menerapkan Polymorphism: field provider bertipe interface services.WeatherProvider,
// sehingga handler tidak bergantung langsung pada BMKGClient maupun MockClient.
type WeatherHandler struct {
	provider services.WeatherProvider
	cache    *services.CacheStore
}

// NewWeatherHandler membuat instance handler baru dengan provider cuaca dan cache store.
func NewWeatherHandler(provider services.WeatherProvider, cache *services.CacheStore) *WeatherHandler {
	return &WeatherHandler{
		provider: provider,
		cache:    cache,
	}
}

// RecoveryMiddleware membungkus handler HTTP dengan defer dan recover().
// Jika terjadi panic tak terduga, server tetap hidup dan membalas JSON 500 Internal Server Error.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[RECOVERY] Panic tertangkap pada %s %s: %v", r.Method, r.URL.Path, rec)
				writeError(
					w,
					http.StatusInternalServerError,
					"INTERNAL_SERVER_ERROR",
					"Terjadi kesalahan internal pada server. Server tetap berjalan aman.",
				)
			}
		}()

		next.ServeHTTP(w, r)
	})
}

// GetWeather menangani endpoint GET /api/weather?adm4=XX.XX.XX.XXXX
func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Gunakan metode HTTP GET.")
		return
	}

	// Parameter opsional khusus untuk demo pengujian RecoveryMiddleware (HTTP 500)
	if r.URL.Query().Get("simulate") == "panic" {
		panic("simulasi error internal untuk menguji RecoveryMiddleware")
	}

	adm4 := strings.TrimSpace(r.URL.Query().Get("adm4"))

	// 1. Validasi format kode adm4 sebelum memanggil API eksternal BMKG (HTTP 400)
	if !services.ValidateADM4(adm4) {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_ADM4",
			"Format kode wilayah adm4 tidak valid. Contoh yang benar: 18.71.13.1001 (pola XX.XX.XX.XXXX).",
		)
		return
	}

	// 2. Cek in-memory cache terlebih dahulu untuk menghemat kuota 60 req/menit BMKG
	if h.cache != nil {
		if cachedReport, ada := h.cache.Get(adm4); ada {
			writeJSON(w, http.StatusOK, cachedReport)
			return
		}
	}

	// 3. Cache miss: ambil data terbaru lewat interface WeatherProvider
	report, err := h.provider.GetForecast(adm4)
	if err != nil {
		// Percabangan if-else untuk memetakan custom error ke status HTTP yang sesuai
		if errors.Is(err, services.ErrInvalidADM4) {
			writeError(w, http.StatusBadRequest, "INVALID_ADM4", err.Error())
		} else if errors.Is(err, services.ErrRegionNotFound) {
			writeError(
				w,
				http.StatusNotFound,
				"REGION_NOT_FOUND",
				"Kode wilayah adm4 tidak ditemukan atau belum memiliki data prakiraan di BMKG.",
			)
		} else if errors.Is(err, services.ErrUpstreamFailed) {
			writeError(
				w,
				http.StatusBadGateway,
				"UPSTREAM_FAILED",
				"Gagal terhubung ke API Publik BMKG (timeout 5 detik atau koneksi bermasalah). Silakan coba lagi.",
			)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Terjadi kesalahan saat memproses data cuaca.")
		}
		return
	}

	// 4. Simpan ke cache (TTL 10 menit) dan catat riwayat pencarian
	if h.cache != nil {
		h.cache.Set(adm4, report)
	}

	writeJSON(w, http.StatusOK, report)
}

// GetRegions menangani endpoint GET /api/regions untuk mengisi dropdown wilayah frontend.
func (h *WeatherHandler) GetRegions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Gunakan metode HTTP GET.")
		return
	}

	wilayah := models.DaftarWilayahDefault()
	writeJSON(w, http.StatusOK, map[string]any{
		"regions": wilayah,
	})
}

// GetHistory menangani endpoint GET /api/history untuk menampilkan maksimal 10 pencarian terakhir.
func (h *WeatherHandler) GetHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Gunakan metode HTTP GET.")
		return
	}

	riwayat := []models.HistoryItem{}
	if h.cache != nil {
		riwayat = h.cache.GetHistory()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"history": riwayat,
	})
}

// writeJSON mengirim respons JSON dengan header Content-Type dan kode status HTTP tertentu.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] Gagal encode JSON respons: %v", err)
	}
}

// writeError menyusun respons error JSON yang seragam agar mudah ditangani oleh frontend.
func writeError(w http.ResponseWriter, status int, kode string, pesan string) {
	writeJSON(w, status, ErrorResponse{
		Status:  status,
		Error:   kode,
		Message: pesan,
	})
}
