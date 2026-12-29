FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copiar apenas go.mod e go.sum primeiro para aproveitar o cache do Docker
COPY go.* ./
RUN go mod download

# Agora copiar o restante dos fontes
COPY . .

# Compilar o aplicativo
RUN CGO_ENABLED=0 GOOS=linux go build -o app12 .

# Imagem final, usando alpine mínimo
FROM alpine:3.20

WORKDIR /app

# Instalar certificados e fuso horário
RUN apk --no-cache add ca-certificates tzdata

# Copiar o binário compilado
COPY --from=builder /app/app12 .

# Criar diretório de uploads e garantir permissões
RUN mkdir -p /app/uploads && chmod 777 /app/uploads

# Expor porta
EXPOSE 8080

# Comando para executar o aplicativo
CMD ["./app12"]
