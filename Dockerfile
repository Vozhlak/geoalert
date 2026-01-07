# Dockerfile
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o geoalert ./cmd/server

# Финальный образ
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Копируем бинарник
COPY --from=builder /app/geoalert .

# Создаём пользователя без root-прав
RUN adduser -D -s /bin/sh appuser
USER appuser

EXPOSE 8080

CMD ["./geoalert"]