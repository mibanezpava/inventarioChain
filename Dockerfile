FROM golang:alpine

# Instalar dependencias necesarias para desarrollo
RUN apk add --no-cache git build-base

# Instalar herramientas: Air (hot-reload) y Wire (inyección de deps)
RUN go install github.com/air-verse/air@latest
RUN go install github.com/google/wire/cmd/wire@latest
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# El comando se define en docker-compose.yml como 'air'
