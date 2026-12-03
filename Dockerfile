# ==============================================================================
# Stage 1: Builder — Mengompilasi kode sumber Go menjadi binary statis Linux
# ==============================================================================
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Salin file modul terlebih dahulu untuk memanfaatkan layer cache Docker
COPY go.mod ./

# Salin seluruh kode sumber proyek
COPY . .

# Kompilasi binary statis (CGO_ENABLED=0) agar bisa berjalan langsung di Alpine
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o cuaca-bmkg-go .

# ==============================================================================
# Stage 2: Runtime — Image akhir yang sangat ringan berbasis Alpine Linux
# ==============================================================================
FROM alpine:latest

# Wajib memasang ca-certificates agar panggilan HTTPS ke api.bmkg.go.id valid,
# serta tzdata agar zona waktu WIB (Asia/Jakarta) akurat di dalam container.
RUN apk add --no-cache ca-certificates tzdata

ENV TZ=Asia/Jakarta
ENV PORT=8080

WORKDIR /app

# Salin hanya binary hasil kompilasi dan folder frontend web/ dari stage builder
COPY --from=builder /app/cuaca-bmkg-go .
COPY --from=builder /app/web ./web

# Dokumentasikan port HTTP server Go
EXPOSE 8080

# Jalankan server Go saat container dimulai
CMD ["./cuaca-bmkg-go"]
