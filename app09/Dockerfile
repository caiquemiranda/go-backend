FROM golang:1.23-alpine AS builder

WORKDIR /app

# O driver do SQLite é escrito em C
RUN apk --no-cache add gcc musl-dev

# Copiar apenas go.mod e go.sum primeiro para aproveitar o cache do Docker
COPY go.* ./
RUN go mod download

# Agora copiar o restante dos fontes
COPY . .

# Compilar o aplicativo
RUN CGO_ENABLED=1 GOOS=linux go build -o app09 .

# Imagem final, usando alpine mínimo
FROM alpine:3.20

WORKDIR /app

# Instalar certificados e fuso horário
RUN apk --no-cache add ca-certificates tzdata

# Copiar o binário compilado
COPY --from=builder /app/app09 .

# Expor porta
EXPOSE 8080

# Comando para executar o aplicativo
CMD ["./app09"]
