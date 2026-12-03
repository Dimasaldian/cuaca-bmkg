package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"cuaca-bmkg-go/handlers"
	"cuaca-bmkg-go/services"
)

func main() {
	// Baca konfigurasi port dari environment variable (default 8080)
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	// Contoh penerapan Polymorphism:
	// Variabel provider bertipe interface WeatherProvider, bisa diisi BMKGClient (asli) atau MockClient (offline).
	var provider services.WeatherProvider
	if strings.EqualFold(os.Getenv("USE_MOCK"), "true") {
		log.Println("[INFO] Mode offline aktif: menggunakan MockClient")
		provider = services.NewMockClient()
	} else {
		bmkgURL := strings.TrimSpace(os.Getenv("BMKG_API_URL"))
		provider = services.NewBMKGClientWithURL(bmkgURL, services.DefaultBMKGTimeout)
	}

	// Inisialisasi in-memory cache dengan TTL 10 menit (mengamankan batas 60 req/menit BMKG)
	cache := services.NewCacheStore(10 * time.Minute)

	// Inisialisasi handler HTTP
	weatherHandler := handlers.NewWeatherHandler(provider, cache)

	// Daftarkan seluruh endpoint API JSON dan file statis frontend (folder web/)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/weather", weatherHandler.GetWeather)
	mux.HandleFunc("/api/regions", weatherHandler.GetRegions)
	mux.HandleFunc("/api/history", weatherHandler.GetHistory)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	// Bungkus seluruh router dengan RecoveryMiddleware (defer/recover)
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handlers.RecoveryMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server cuaca-bmkg-go berjalan di http://localhost:%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Gagal menjalankan server HTTP: %v", err)
	}
}
