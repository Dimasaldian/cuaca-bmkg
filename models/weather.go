package models

import (
	"math"
	"strings"
)

// LocationInfo menyimpan metadata wilayah administratif tingkat IV (kelurahan/desa).
// Struct ini akan di-embed ke dalam WeatherReport sebagai penerapan Struct Embedding (OOP di Go).
type LocationInfo struct {
	ADM4      string `json:"adm4"`
	Desa      string `json:"desa"`
	Kecamatan string `json:"kecamatan"`
	Kotkab    string `json:"kotkab"`
	Provinsi  string `json:"provinsi"`
	Timezone  string `json:"timezone"`
}

// LabelWilayah memformat alamat lengkap wilayah menjadi satu teks yang rapi.
// Karena LocationInfo di-embed di WeatherReport, method ini otomatis dapat dipanggil langsung dari WeatherReport.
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

// ForecastItem merepresentasikan satu slot prakiraan cuaca per 3 jam dari API BMKG.
// Menggunakan berbagai tipe data dasar: string, float64, dan int.
type ForecastItem struct {
	LocalDatetime string  `json:"local_datetime"` // Waktu lokal (string)
	T             float64 `json:"t"`              // Suhu udara dalam °C (float64)
	HU            int     `json:"hu"`             // Kelembapan udara dalam % (int)
	WeatherDesc   string  `json:"weather_desc"`   // Deskripsi cuaca berbahasa Indonesia (string)
	WS            float64 `json:"ws"`             // Kecepatan angin dalam km/jam (float64)
	WD            string  `json:"wd"`             // Arah angin (string)
	TCC           int     `json:"tcc"`            // Tutupan awan dalam % (int)
	VSText        string  `json:"vs_text"`        // Jarak pandang dalam km (string)
	Image         string  `json:"image"`          // URL ikon cuaca dari BMKG (string)
}

// WeatherSummary menyimpan hasil perhitungan statistik suhu dari seluruh slot prakiraan.
type WeatherSummary struct {
	SuhuRataRata float64 `json:"suhu_rata_rata"`
	SuhuMin      float64 `json:"suhu_min"`
	SuhuMax      float64 `json:"suhu_max"`
	KategoriSuhu string  `json:"kategori_suhu"`
	TotalSlot    int     `json:"total_slot"`
}

// WeatherReport adalah struktur respons utama yang dikirim server Go ke browser.
// Menerapkan Struct Embedding dengan menanamkan LocationInfo secara langsung.
type WeatherReport struct {
	LocationInfo                // Struct Embedding: field & method LabelWilayah() langsung mewarisi ke WeatherReport
	Ringkasan    WeatherSummary `json:"ringkasan"`
	Prakiraan    []ForecastItem `json:"prakiraan"` // Slice daftar slot prakiraan 3 harian
	FromCache    bool           `json:"from_cache"` // Tipe data bool penanda sumber data dari cache
	DiambilPada  string         `json:"diambil_pada"`
	SumberData   string         `json:"sumber_data"`
}

// RegionOption merepresentasikan satu pilihan wilayah pada dropdown frontend.
type RegionOption struct {
	ADM4    string `json:"adm4"`
	Nama    string `json:"nama"`
	Wilayah string `json:"wilayah"`
}

// HistoryItem menyimpan satu catatan riwayat pencarian wilayah.
type HistoryItem struct {
	ADM4        string `json:"adm4"`
	Label       string `json:"label"`
	DiaksesPada string `json:"diakses_pada"`
}

// HitungRingkasan mengolah seluruh slot prakiraan menggunakan perulangan for,
// operator aritmatika (+, /), operator perbandingan (<, >, >=), dan percabangan switch.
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

	// Perulangan for untuk menelusuri seluruh slot prakiraan 3 harian
	for _, item := range r.Prakiraan {
		// Operator aritmatika (+) untuk menjumlahkan seluruh suhu
		totalSuhu = totalSuhu + item.T

		// Operator perbandingan (< dan >) untuk mencari suhu terendah dan tertinggi
		if item.T < suhuMin {
			suhuMin = item.T
		}
		if item.T > suhuMax {
			suhuMax = item.T
		}
	}

	// Operator aritmatika (/) untuk menghitung rata-rata suhu, dibulatkan 1 angka di belakang koma
	rataRata := totalSuhu / float64(jumlahSlot)
	rataRata = math.Round(rataRata*10) / 10

	// Percabangan switch dengan operator perbandingan (>=) untuk menentukan kategori suhu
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

// DaftarWilayahDefault mengembalikan slice berisi kode adm4 terverifikasi untuk dropdown frontend.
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
