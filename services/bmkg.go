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
	DefaultBMKGBaseURL = "https://api.bmkg.go.id/publik/prakiraan-cuaca"
	DefaultBMKGTimeout = 5 * time.Second
	BMKGAttribution    = "BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)"
)

var adm4Pattern = regexp.MustCompile(`^\d{2}\.\d{2}\.\d{2}\.\d{4}$`)

func ValidateADM4(adm4 string) bool {
	kode := strings.TrimSpace(adm4)
	if kode == "" {
		return false
	}
	return adm4Pattern.MatchString(kode)
}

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
	Cuaca  [][]bmkgWeatherSlot `json:"cuaca"`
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

type BMKGClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewBMKGClient(timeout time.Duration) *BMKGClient {
	return NewBMKGClientWithURL(DefaultBMKGBaseURL, timeout)
}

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

func (b *BMKGClient) GetForecast(adm4 string) (models.WeatherReport, error) {
	kode := strings.TrimSpace(adm4)
	if !ValidateADM4(kode) {
		return models.WeatherReport{}, ErrInvalidADM4
	}

	endpoint := fmt.Sprintf("%s?adm4=%s", b.baseURL, url.QueryEscape(kode))
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return models.WeatherReport{}, fmt.Errorf("%w: %v", ErrUpstreamFailed, err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "cuaca-bmkg-go/1.0")

	resp, err := b.httpClient.Do(req)
	if err != nil {
		return models.WeatherReport{}, fmt.Errorf("%w: %v", ErrUpstreamFailed, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return models.WeatherReport{}, ErrRegionNotFound
	} else if resp.StatusCode != http.StatusOK {
		return models.WeatherReport{}, fmt.Errorf("%w: status HTTP %d", ErrUpstreamFailed, resp.StatusCode)
	}

	var payload bmkgAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return models.WeatherReport{}, fmt.Errorf("%w: %v", ErrUpstreamFailed, err)
	}

	if len(payload.Data) == 0 {
		return models.WeatherReport{}, ErrRegionNotFound
	}

	loc := payload.Lokasi
	if loc.Desa == "" && loc.ADM4 == "" {
		loc = payload.Data[0].Lokasi
	}
	if loc.ADM4 == "" {
		loc.ADM4 = kode
	}

	// Data cuaca dari BMKG berbentuk array 2D (per hari -> per 3 jam), ratakan ke satu slice.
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
