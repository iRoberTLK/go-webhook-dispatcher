package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/iRoberTLK/go-webhook-dispatcher/internal/dispatcher"
	"github.com/iRoberTLK/go-webhook-dispatcher/internal/http/handlers"
)

func main() {
	// 1. Configurações via variáveis de ambiente, com defaults sensatos
	workerCount := envInt("WORKER_COUNT", 50)
	queueSize := envInt("QUEUE_SIZE", 10000)
	port := ":" + envOr("PORT", "8080")
	log.Printf("Config: workers=%d queue=%d port=%s", workerCount, queueSize, port)

	// 2. Inicializa o Core Dispatcher
	disp := dispatcher.New(workerCount, queueSize)

	// Define o que o Worker fará com cada Webhook (A injeção de dependência)
	disp.Processor = func(ctx context.Context, event dispatcher.WebhookEvent) error {
		// Aqui entraria a lógica de negócio (ex: processar split de pagamento Stone/Bradesco)
		fmt.Printf("[Processor] Processando evento %s do tipo %s...\n", event.ID, event.EventType)
		time.Sleep(50 * time.Millisecond) // Simula persistência no BD
		return nil
	}

	// Inicia o pool de workers em background
	ctx := context.Background()
	disp.Start(ctx)

	// 3. Configura o Roteador HTTP (Usando os novos recursos do Go 1.22+)
	mux := http.NewServeMux()

	// Inicializa o handler injetando o dispatcher
	whHandler := handlers.NewWebhookHandler(disp)

	// Rota que os Gateways de Pagamento irão chamar (POST)
	mux.HandleFunc("POST /webhooks/gateway", whHandler.HandleIncomingWebhook)

	// Rota de Healthcheck (importante para o Docker Compose / Kubernetes saber que o app subiu)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"up"}`))
	})

	// 4. Configura o Servidor HTTP
	srv := &http.Server{
		Addr:         port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 5. Inicia o servidor HTTP em uma goroutine para não bloquear a thread principal
	go func() {
		log.Printf("Servidor HTTP rodando na porta %s\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro crítico no servidor HTTP: %v\n", err)
		}
	}()

	// 6. Configura o Graceful Shutdown para o Servidor HTTP E o Dispatcher
	// Criamos um canal que ouve sinais do Sistema Operacional (ex: CTRL+C ou Docker Stop)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit // Bloqueia aqui até receber o sinal
	log.Println("Sinal de desligamento recebido. Encerrando o sistema graciosamente...")

	// Dá 10 segundos para o servidor web terminar as requisições ativas
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Erro ao forçar desligamento do servidor HTTP: %v", err)
	}

	// Para a fila de webhooks e aguarda os workers terminarem o processamento pendente
	disp.Stop()

	log.Println("Sistema encerrado com sucesso. Fila drenada antes do desligamento.")
}

// envOr retorna a variável de ambiente ou o default se ela estiver vazia.
func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// envInt lê um inteiro positivo do ambiente; valor inválido cai no default.
func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Printf("Valor inválido para %s=%q, usando default %d", key, v, fallback)
		return fallback
	}
	return n
}
