# --- Этап 1: Сборка бинарного файла ---
FROM golang:1.25-alpine AS builder

# Устанавливаем необходимые системные пакеты
# git нужен для загрузки модулей, tzdata для работы с часовыми поясами (UTC)
RUN apk add --no-cache git tzdata ca-certificates

WORKDIR /app

# Сначала копируем файлы зависимостей для кэширования слоев Docker
COPY go.mod go.sum ./
RUN go mod download 

# Копируем весь остальной код
COPY . .

# Собираем статический бинарный файл для Linux
# -ldflags="-s -w" уменьшает размер файла за счет удаления отладочной информации
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/app/main.go

# --- Этап 2: Финальный минимальный образ ---
FROM alpine:latest

# Устанавливаем сертификаты (для HTTPS запросов) и tzdata для корректной работы UTC
RUN apk --no-cache add ca-certificates tzdata
ENV TZ=UTC

WORKDIR /root/

# Копируем только собранный бинарник из первого этапа
COPY --from=builder /app/main .
# Копируем .env если он нужен приложению внутри (хотя лучше прокидывать через compose)
# COPY .env . 

# Безопасность: запускаем приложение от имени обычного пользователя, а не root
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

EXPOSE 8080

CMD ["./main"]