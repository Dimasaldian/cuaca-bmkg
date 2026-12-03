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
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}

	var provider services.WeatherProvider
	if strings.EqualFold(os.Getenv("USE_MOCK"), "true") {
		log.Println("[INFO] Mode offline aktif (MockClient)")
		provider = services.NewMockClient()
	} else {
		bmkgURL := strings.TrimSpace(os.Getenv("BMKG_API_URL"))
		provider = services.NewBMKGClientWithURL(bmkgURL, services.DefaultBMKGTimeout)
	}

	cache := services.NewCacheStore(10 * time.Minute)
	weatherHandler := handlers.NewWeatherHandler(provider, cache)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/weather", weatherHandler.GetWeather)
	mux.HandleFunc("/api/regions", weatherHandler.GetRegions)
	mux.HandleFunc("/api/history", weatherHandler.GetHistory)
	mux.Handle("/", http.FileServer(http.Dir("web")))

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
