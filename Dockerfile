FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o cuaca-bmkg-go .

FROM alpine:latest

# ca-certificates dibutuhkan agar request HTTPS ke api.bmkg.go.id tidak ditolak
RUN apk add --no-cache ca-certificates tzdata

ENV TZ=Asia/Jakarta
ENV PORT=8080

WORKDIR /app
COPY --from=builder /app/cuaca-bmkg-go .
COPY --from=builder /app/web ./web

EXPOSE 8080
CMD ["./cuaca-bmkg-go"]
