package services

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"cuaca-bmkg-go/models"
)

const (
	// Endpoint resmi Data Prakiraan Cuaca Terbuka BMKG
	DefaultBMKGBaseURL = "https://api.bmkg.go.id/publik/prakiraan-cuaca"
	// Batas waktu tunggu permintaan ke server eksternal BMKG (5 detik sesuai panduan)
	DefaultBMKGTimeout = 5 * time.Second
	// Teks atribusi resmi BMKG
	BMKGAttribution = "BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)"
)

// Pola validasi kode wilayah administratif tingkat IV: XX.XX.XX.XXXX
var adm4Pattern = regexp.MustCompile(`^\d{2}\.\d{2}\.\d{2}\.\d{4}$`)

// ValidateADM4 memeriksa apakah kode wilayah sesuai format XX.XX.XX.XXXX.
// Menggunakan operator logika (!) untuk menolak input kosong atau format salah.
func ValidateADM4(adm4 string) bool {
	kode := strings.TrimSpace(adm4)
	if kode == "" {
		return false
	}
	return adm4Pattern.MatchString(kode)
}

// Struktur internal untuk parsing JSON mentah dari API Publik BMKG.
type bmkgAPIResponse struct {
	Lokasi bmkgLokasi     `json:"lokasi"`
	Data   []bmkgDataItem `json:"data"`
}

type bmkgLokasi struct {
	ADM4      string `json:"adm4"`
	Desa      string `json:"desa"`
	Kecamatan string `json:"kecamatan"`
	Kotkab    string `json:"kotkab"`
	Provinsi  string `json:"provinsi"`
	Timezone  string `json:"timezone"`
}

type bmkgDataItem struct {
	Lokasi bmkgLokasi          `json:"lokasi"`
	Cuaca  [][]bmkgWeatherSlot `json:"cuaca"` // Slice 2 dimensi: per hari -> per 3 jam
}

type bmkgWeatherSlot struct {
	LocalDatetime string  `json:"local_datetime"`
	T             float64 `json:"t"`
	HU            float64 `json:"hu"`
	WeatherDesc   string  `json:"weather_desc"`
	WS            float64 `json:"ws"`
	WD            string  `json:"wd"`
	TCC           float64 `json:"tcc"`
	VSText        string  `json:"vs_text"`
	Image         string  `json:"image"`
}

// BMKGClient adalah implementasi asli dari interface WeatherProvider.
// Menggunakan http.Client dengan timeout 5 detik agar server lokal tidak menggantung saat BMKG bermasalah.
type BMKGClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewBMKGClient membuat klien API BMKG dengan URL resmi dan timeout bawaan 5 detik.
func NewBMKGClient(timeout time.Duration) *BMKGClient {
	return NewBMKGClientWithURL(DefaultBMKGBaseURL, timeout)
}

// NewBMKGClientWithURL memungkinkan pengaturan URL khusus (berguna untuk pengujian atau simulasi 502).
func NewBMKGClientWithURL(baseURL string, timeout time.Duration) *BMKGClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = DefaultBMKGBaseURL
	}
	if timeout <= 0 {
		timeout = DefaultBMKGTimeout
	}

	return &BMKGClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// GetForecast memenuhi kontrak interface WeatherProvider (Polymorphism).
// Alur: validasi adm4 -> panggil API BMKG -> cek status HTTP -> parsing JSON -> hitung ringkasan suhu.
func (b *BMKGClient) GetForecast(adm4 string) (models.WeatherReport, error) {
	kode := strings.TrimSpace(adm4)

	// 1. Validasi format kode adm4 sebelum memanggil API BMKG (HTTP 400)
	if !ValidateADM4(kode) {
		return models.WeatherReport{}, ErrInvalidADM4
	}

	// 2. Bangun URL endpoint dengan query parameter adm4 secara aman
	endpoint := fmt.Sprintf("%s?adm4=%s", b.baseURL, url.QueryEscape(kode))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return models.WeatherReport{}, fmt.Errorf("%w: gagal membuat request HTTP (%v)", ErrUpstreamFailed, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cuaca-bmkg-go/1.0")

	// 3. Eksekusi request HTTPS ke BMKG dengan batas waktu 5 detik
	resp, err := b.httpClient.Do(req)
	if err != nil {
		// Timeout atau gagal koneksi internet dipetakan menjadi ErrUpstreamFailed (HTTP 502)
		return models.WeatherReport{}, fmt.Errorf("%w: koneksi ke BMKG gagal atau timeout (%v)", ErrUpstreamFailed, err)
	}
	defer resp.Body.Close()

	// 4. Evaluasi status HTTP dari server BMKG menggunakan percabangan if-else
	if resp.StatusCode == http.StatusNotFound {
		return models.WeatherReport{}, ErrRegionNotFound
	} else if resp.StatusCode != http.StatusOK {
		return models.WeatherReport{}, fmt.Errorf("%w: BMKG mengembalikan status HTTP %d", ErrUpstreamFailed, resp.StatusCode)
	}

	// 5. Decode JSON respons BMKG
	var payload bmkgAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return models.WeatherReport{}, fmt.Errorf("%w: gagal membaca format JSON BMKG (%v)", ErrUpstreamFailed, err)
	}

	// Jika data kosong (misalnya kode wilayah fiktif 99.99.99.9999), kembalikan ErrRegionNotFound (HTTP 404)
	if len(payload.Data) == 0 {
		return models.WeatherReport{}, ErrRegionNotFound
	}

	// Ambil informasi lokasi dari top-level, atau fallback ke data[0].lokasi
	loc := payload.Lokasi
	if loc.Desa == "" && loc.ADM4 == "" {
		loc = payload.Data[0].Lokasi
	}
	if loc.ADM4 == "" {
		loc.ADM4 = kode
	}

	// 6. Ratakan (flatten) slice 2 dimensi cuaca BMKG menjadi slice []models.ForecastItem
	prakiraan := make([]models.ForecastItem, 0, 24)
	for _, blok := range payload.Data {
		for _, harian := range blok.Cuaca {
			for _, slot := range harian {
				prakiraan = append(prakiraan, models.ForecastItem{
					LocalDatetime: slot.LocalDatetime,
					T:             slot.T,
					HU:            int(math.Round(slot.HU)),
					WeatherDesc:   slot.WeatherDesc,
					WS:            slot.WS,
					WD:            slot.WD,
					TCC:           int(math.Round(slot.TCC)),
					VSText:        slot.VSText,
					Image:         slot.Image,
				})
			}
		}
	}

	if len(prakiraan) == 0 {
		return models.WeatherReport{}, ErrRegionNotFound
	}

	// 7. Susun WeatherReport (dengan Struct Embedding LocationInfo) dan hitung ringkasan suhu
	report := models.WeatherReport{
		LocationInfo: models.LocationInfo{
			ADM4:      loc.ADM4,
			Desa:      loc.Desa,
			Kecamatan: loc.Kecamatan,
			Kotkab:    loc.Kotkab,
			Provinsi:  loc.Provinsi,
			Timezone:  loc.Timezone,
		},
		Prakiraan:   prakiraan,
		FromCache:   false,
		DiambilPada: time.Now().Format("2006-01-02 15:04:05 WIB"),
		SumberData:  BMKGAttribution,
	}
	report.HitungRingkasan()

	return report, nil
}
