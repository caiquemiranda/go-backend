package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpAdapter "app15/internal/adapters/http"
)

func main() {
	// Inicializar o router
	router := httpAdapter.SetupRouter(jwtSecret(), jwtExpiration())
	
	// Definir porta do servidor
	port := "8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	// Configurar o servidor HTTP
	server := &http.Server{
		Addr:    ":" + port,
		Handler: router,
	}

	// Iniciar o servidor em uma goroutine
	go func() {
		fmt.Printf("Servidor iniciado na porta %s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro ao iniciar servidor: %v\n", err)
		}
	}()

	// Configurar canal para capturar sinais de término
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Desligando o servidor...")
	
	// Criar contexto com timeout para desligamento gracioso
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	// Tentar desligar o servidor de forma graciosa
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Erro ao desligar o servidor: %v\n", err)
	}
	
	fmt.Println("Servidor encerrado com sucesso")
}

// jwtSecret lê a chave do ambiente. Sem ela, gera uma chave aleatória,
// e os tokens deixam de valer quando o servidor reinicia.
func jwtSecret() string {
	if value := os.Getenv("JWT_SECRET"); value != "" {
		return value
	}
	log.Println("JWT_SECRET não definida: usando uma chave temporária")

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		log.Fatalf("Erro ao gerar chave temporária: %v", err)
	}
	return hex.EncodeToString(key)
}

// jwtExpiration lê a validade do token, como "24h". O padrão é 24 horas.
func jwtExpiration() time.Duration {
	value := os.Getenv("JWT_EXPIRATION")
	if value == "" {
		return 24 * time.Hour
	}
	expiration, err := time.ParseDuration(value)
	if err != nil || expiration <= 0 {
		log.Fatalf("JWT_EXPIRATION inválida: %q", value)
	}
	return expiration
}
