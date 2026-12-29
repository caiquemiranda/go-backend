FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copiar apenas go.mod e go.sum primeiro para aproveitar o cache do Docker
COPY go.* ./
RUN go mod download

# Agora copiar o restante dos fontes
COPY . .

# Compilar o aplicativo
RUN CGO_ENABLED=0 GOOS=linux go build -o app15 ./cmd/api

# Imagem final, usando alpine mínimo
FROM alpine:3.20

WORKDIR /app

# Instalar certificados e fuso horário
RUN apk --no-cache add ca-certificates tzdata

# Copiar o binário compilado e arquivos de configuração
COPY --from=builder /app/app15 .

# Expor porta
EXPOSE 8080

# Comando para executar o aplicativo
CMD ["./app15"]
