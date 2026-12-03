package models

import (
	"math"
	"strings"
)

type LocationInfo struct {
	ADM4      string `json:"adm4"`
	Desa      string `json:"desa"`
	Kecamatan string `json:"kecamatan"`
	Kotkab    string `json:"kotkab"`
	Provinsi  string `json:"provinsi"`
	Timezone  string `json:"timezone"`
}

func (l LocationInfo) LabelWilayah() string {
	bagian := []string{}
	if l.Desa != "" {
		bagian = append(bagian, l.Desa)
	}
	if l.Kecamatan != "" {
		bagian = append(bagian, l.Kecamatan)
	}
	if l.Kotkab != "" {
		bagian = append(bagian, l.Kotkab)
	}
	if l.Provinsi != "" {
		bagian = append(bagian, l.Provinsi)
	}

	if len(bagian) == 0 {
		return l.ADM4
	}
	return strings.Join(bagian, ", ")
}

type ForecastItem struct {
	LocalDatetime string  `json:"local_datetime"`
	T             float64 `json:"t"`
	HU            int     `json:"hu"`
	WeatherDesc   string  `json:"weather_desc"`
	WS            float64 `json:"ws"`
	WD            string  `json:"wd"`
	TCC           int     `json:"tcc"`
	VSText        string  `json:"vs_text"`
	Image         string  `json:"image"`
}

type WeatherSummary struct {
	SuhuRataRata float64 `json:"suhu_rata_rata"`
	SuhuMin      float64 `json:"suhu_min"`
	SuhuMax      float64 `json:"suhu_max"`
	KategoriSuhu string  `json:"kategori_suhu"`
	TotalSlot    int     `json:"total_slot"`
}

// WeatherReport meng-embed LocationInfo supaya field lokasi & LabelWilayah() bisa dipanggil langsung.
type WeatherReport struct {
	LocationInfo
	Ringkasan   WeatherSummary `json:"ringkasan"`
	Prakiraan   []ForecastItem `json:"prakiraan"`
	FromCache   bool           `json:"from_cache"`
	DiambilPada string         `json:"diambil_pada"`
	SumberData  string         `json:"sumber_data"`
}

type RegionOption struct {
	ADM4    string `json:"adm4"`
	Nama    string `json:"nama"`
	Wilayah string `json:"wilayah"`
}

type HistoryItem struct {
	ADM4        string `json:"adm4"`
	Label       string `json:"label"`
	DiaksesPada string `json:"diakses_pada"`
}

func (r *WeatherReport) HitungRingkasan() {
	jumlahSlot := len(r.Prakiraan)
	if jumlahSlot == 0 {
		r.Ringkasan = WeatherSummary{
			KategoriSuhu: "Tidak Tersedia",
			TotalSlot:    0,
		}
		return
	}

	var totalSuhu float64
	suhuMin := r.Prakiraan[0].T
	suhuMax := r.Prakiraan[0].T

	for _, item := range r.Prakiraan {
		totalSuhu = totalSuhu + item.T
		if item.T < suhuMin {
			suhuMin = item.T
		}
		if item.T > suhuMax {
			suhuMax = item.T
		}
	}

	rataRata := math.Round((totalSuhu/float64(jumlahSlot))*10) / 10

	var kategori string
	switch {
	case rataRata >= 30.0:
		kategori = "Panas"
	case rataRata >= 24.0:
		kategori = "Hangat"
	default:
		kategori = "Sejuk"
	}

	r.Ringkasan = WeatherSummary{
		SuhuRataRata: rataRata,
		SuhuMin:      suhuMin,
		SuhuMax:      suhuMax,
		KategoriSuhu: kategori,
		TotalSlot:    jumlahSlot,
	}
}

func DaftarWilayahDefault() []RegionOption {
	return []RegionOption{
		{
			ADM4:    "18.71.13.1001",
			Nama:    "Sumber Rejo",
			Wilayah: "Kemiling, Bandar Lampung",
		},
		{
			ADM4:    "31.71.03.1001",
			Nama:    "Kemayoran",
			Wilayah: "Kemayoran, Jakarta Pusat",
		},
		{
			ADM4:    "31.71.01.1001",
			Nama:    "Gambir",
			Wilayah: "Gambir, Jakarta Pusat",
		},
		{
			ADM4:    "32.73.01.1001",
			Nama:    "Sukarasa",
			Wilayah: "Sukasari, Bandung",
		},
	}
}
