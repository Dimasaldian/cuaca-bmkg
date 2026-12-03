package services

import (
	"errors"
	"time"

	"cuaca-bmkg-go/models"
)

var (
	ErrInvalidADM4    = errors.New("format kode adm4 tidak valid, gunakan pola XX.XX.XX.XXXX")
	ErrRegionNotFound = errors.New("data prakiraan cuaca untuk kode wilayah adm4 tersebut tidak ditemukan")
	ErrUpstreamFailed = errors.New("gagal mengambil data dari server BMKG")
)

// WeatherProvider kontrak untuk mengambil prakiraan cuaca (bisa BMKGClient atau MockClient).
type WeatherProvider interface {
	GetForecast(adm4 string) (models.WeatherReport, error)
}

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (m *MockClient) GetForecast(adm4 string) (models.WeatherReport, error) {
	if adm4 == "" {
		return models.WeatherReport{}, ErrInvalidADM4
	}
	if adm4 == "99.99.99.9999" {
		return models.WeatherReport{}, ErrRegionNotFound
	}

	report := models.WeatherReport{
		LocationInfo: models.LocationInfo{
			ADM4:      adm4,
			Desa:      "Sumber Rejo (Mock)",
			Kecamatan: "Kemiling",
			Kotkab:    "Kota Bandar Lampung",
			Provinsi:  "Lampung",
			Timezone:  "Asia/Jakarta",
		},
		Prakiraan: []models.ForecastItem{
			{
				LocalDatetime: "2026-01-01 07:00:00",
				T:             26.0,
				HU:            80,
				WeatherDesc:   "Cerah Berawan",
				WS:            8.5,
				WD:            "Timur",
				TCC:           40,
				VSText:        "> 10 km",
			},
			{
				LocalDatetime: "2026-01-01 13:00:00",
				T:             31.0,
				HU:            65,
				WeatherDesc:   "Cerah",
				WS:            12.0,
				WD:            "Tenggara",
				TCC:           20,
				VSText:        "> 10 km",
			},
			{
				LocalDatetime: "2026-01-01 19:00:00",
				T:             25.0,
				HU:            85,
				WeatherDesc:   "Hujan Ringan",
				WS:            6.0,
				WD:            "Selatan",
				TCC:           75,
				VSText:        "8 km",
			},
		},
		FromCache:   false,
		DiambilPada: time.Now().Format("2006-01-02 15:04:05 WIB"),
		SumberData:  "Mock Data (Simulasi Offline BMKG)",
	}

	report.HitungRingkasan()
	return report, nil
}
