# Aplikasi Pemantau Prakiraan Cuaca BMKG (Go + Docker)

Aplikasi web sederhana untuk mengecek prakiraan cuaca 3 harian (per 3 jam) tingkat kelurahan/desa di Indonesia. Backend-nya dibuat pakai **Go (Golang)** sebagai perantara antara browser dan **API Prakiraan Cuaca Terbuka BMKG**, sedangkan tampilan depannya pakai HTML, CSS, dan JavaScript biasa di folder `web/`.

Semua proses validasi kode wilayah, perhitungan rata-rata suhu, sampai caching 10 menit dikerjakan di server Go, jadi browser tinggal memanggil endpoint JSON lokal saja.

## Identitas & Tautan Pengumpulan

- **Nama:** [Nama Mahasiswa]
- **NIM:** [NIM]
- **Kelas:** [Kelas]
- **Repositori GitHub:** [Link Repositori GitHub]
- **Video Demo (Google Drive):** [Link Video Google Drive]

---

## Fitur Utama

- Pilih wilayah cepat lewat dropdown atau ketik manual kode wilayah tingkat IV (`adm4`, format `XX.XX.XX.XXXX`), misalnya `18.71.13.1001` (Sumber Rejo, Kemiling, Bandar Lampung).
- Hitung otomatis ringkasan suhu (rata-rata, suhu terendah, suhu tertinggi, dan kategori suhu: Panas / Hangat / Sejuk).
- **In-memory cache selama 10 menit** di Go supaya tidak boros memanggil API BMKG (mengingat batas aksesnya 60 request/menit per IP).
- Simpan hingga **10 riwayat pencarian terakhir** selama server berjalan.
- Penanganan error yang jelas dengan respons JSON terstruktur (`400`, `404`, `502`, dan `500` lewat `RecoveryMiddleware`).

---

## Struktur Folder

```text
cuaca-bmkg-go/
├── main.go               # Entry point & menjalankan HTTP server di port 8080
├── models/
│   └── weather.go        # Struct model, Struct Embedding, loop, operator, dan switch
├── services/
│   ├── provider.go       # Interface WeatherProvider (Polymorphism) + MockClient
│   ├── bmkg.go           # Klien HTTP ke API BMKG, validasi adm4, timeout 5 detik
│   └── cache.go          # CacheStore (Encapsulation), map cache & slice riwayat
├── handlers/
│   └── weather.go        # Endpoint /api/* dan RecoveryMiddleware (defer/recover)
├── web/
│   ├── index.html        # Halaman utama & atribusi BMKG
│   ├── style.css         # Tampilan responsif
│   └── app.js            # Fetch API lokal dengan try-catch
├── Dockerfile            # Multi-stage build (golang:1.22-alpine -> alpine:latest)
├── docker-compose.yml    # Konfigurasi Docker Compose
├── go.mod
└── README.md
```

---

## Konsep Pemrograman & OOP yang Dipakai

Beberapa konsep dasar Go dan OOP idiomatik yang diterapkan di kode ini:

- **Variabel, tipe data, operator, loop, dan percabangan:** Bisa dilihat di `models/weather.go` (method `HitungRingkasan()` menghitung rata-rata dan min/max suhu pakai `for`, operator `+`, `/`, `<`, `>`, `>=`, dan `switch`) serta `services/bmkg.go` & `handlers/weather.go` (`if-else` dan operator logika `!`, `||`, `&&`).
- **Map & Slice:** `map[string]cacheEntry` dipakai untuk menyimpan cache per kode `adm4`, sedangkan `slice` dipakai untuk daftar prakiraan 3 harian, pilihan wilayah dropdown, dan 10 riwayat pencarian terakhir.
- **Encapsulation (`services/cache.go`):** Field internal `CacheStore` (`items`, `history`, `ttl`, `mu`) ditulis dengan huruf kecil (unexported) supaya tidak bisa diubah sembarangan dari package lain, hanya bisa diakses lewat `Get()`, `Set()`, dan `GetHistory()`.
- **Polymorphism (`services/provider.go`):** Handler HTTP hanya bergantung pada interface `WeatherProvider`, jadi implementasinya gampang ditukar antara `BMKGClient` (API asli) dan `MockClient` (mode offline dengan `USE_MOCK=true`).
- **Struct Embedding (`models/weather.go`):** `LocationInfo` ditanamkan di dalam `WeatherReport` sehingga field lokasi dan method `LabelWilayah()` bisa langsung dipanggil dari `WeatherReport`.

---

## Endpoint API Lokal

| Endpoint | Fungsi |
| --- | --- |
| `GET /api/weather?adm4=18.71.13.1001` | Ambil prakiraan cuaca 3 harian & ringkasan suhu |
| `GET /api/regions` | Ambil daftar contoh wilayah untuk dropdown |
| `GET /api/history` | Ambil maksimal 10 riwayat pencarian terakhir |

### Skenario Uji Error Handling

- **200 OK:** Pilih wilayah dari dropdown atau masukkan `18.71.13.1001`.
- **400 Bad Request:** Kosongkan input atau ketik format salah seperti `lampung`.
- **404 Not Found:** Masukkan kode wilayah fiktif seperti `99.99.99.9999`.
- **502 Bad Gateway:** Putus koneksi internet atau saat server BMKG timeout (> 5 detik).
- **500 Internal Server Error:** Akses `/api/weather?simulate=panic` untuk melihat `RecoveryMiddleware` menangkap panic tanpa mematikan server.

---

## Cara Menjalankan

### 1. Pakai Docker (Disarankan)

Pastikan Docker Engine sudah aktif (`sudo systemctl enable --now docker.service`), lalu jalankan dari folder proyek:

```bash
docker build -t cuaca-bmkg-go .
docker run --rm -p 8080:8080 cuaca-bmkg-go
```

Atau langsung pakai Docker Compose:

```bash
docker compose up --build
```

Setelah berjalan, buka browser ke: **http://localhost:8080**

### 2. Jalankan Langsung dengan Go (Lokal)

```bash
go run .
```

Jika ingin mencoba mode offline tanpa koneksi ke BMKG (menggunakan `MockClient`):

```bash
USE_MOCK=true go run .
```

---

## Sumber Data & Atribusi

Seluruh data prakiraan cuaca pada aplikasi ini bersumber dari **BMKG (Badan Meteorologi, Klimatologi, dan Geofisika)** melalui [Data Prakiraan Cuaca Terbuka BMKG](https://data.bmkg.go.id/prakiraan-cuaca/).
