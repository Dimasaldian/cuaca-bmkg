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

type ErrorResponse struct {
	Status  int    `json:"status"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

type WeatherHandler struct {
	provider services.WeatherProvider
	cache    *services.CacheStore
}

func NewWeatherHandler(provider services.WeatherProvider, cache *services.CacheStore) *WeatherHandler {
	return &WeatherHandler{
		provider: provider,
		cache:    cache,
	}
}

// RecoveryMiddleware menangkap panic agar server tetap hidup dan membalas JSON 500.
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("[RECOVERY] Panic pada %s %s: %v", r.Method, r.URL.Path, rec)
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

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Gunakan metode HTTP GET.")
		return
	}

	if r.URL.Query().Get("simulate") == "panic" {
		panic("simulasi error internal untuk menguji RecoveryMiddleware")
	}

	adm4 := strings.TrimSpace(r.URL.Query().Get("adm4"))
	if !services.ValidateADM4(adm4) {
		writeError(
			w,
			http.StatusBadRequest,
			"INVALID_ADM4",
			"Format kode wilayah adm4 tidak valid. Contoh yang benar: 18.71.13.1001 (pola XX.XX.XX.XXXX).",
		)
		return
	}

	if h.cache != nil {
		if cachedReport, ada := h.cache.Get(adm4); ada {
			writeJSON(w, http.StatusOK, cachedReport)
			return
		}
	}

	report, err := h.provider.GetForecast(adm4)
	if err != nil {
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

	if h.cache != nil {
		h.cache.Set(adm4, report)
	}

	writeJSON(w, http.StatusOK, report)
}

func (h *WeatherHandler) GetRegions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Gunakan metode HTTP GET.")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"regions": models.DaftarWilayahDefault(),
	})
}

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

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("[ERROR] Gagal encode JSON: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, kode string, pesan string) {
	writeJSON(w, status, ErrorResponse{
		Status:  status,
		Error:   kode,
		Message: pesan,
	})
}
