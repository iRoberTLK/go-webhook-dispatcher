package dispatcher_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/iRoberTLK/go-webhook-dispatcher/internal/dispatcher"
)

// TestDispatcher_Concurrency garante (com a flag -race do Go) que
// milhares de eventos podem ser processados sem corromper memória.
func TestDispatcher_Concurrency(t *testing.T) {
	// Arrange
	workerCount := 10
	queueSize := 1000
	totalJobs := 1000

	d := dispatcher.New(workerCount, queueSize)

	// Usamos atomic.Int32 porque operações normais de soma (count++)
	// não são seguras para concorrência (gerariam race conditions).
	var processedCount atomic.Int32

	d.Processor = func(ctx context.Context, event dispatcher.WebhookEvent) error {
		// Simula um processamento rápido (ex: parsing, validação, envio pra DB)
		time.Sleep(1 * time.Millisecond)
		processedCount.Add(1)
		return nil
	}

	ctx := context.Background()
	d.Start(ctx)

	// Act - Disparamos 1000 webhooks concorrentemente para estressar a fila
	for i := 0; i < totalJobs; i++ {
		event := dispatcher.WebhookEvent{
			ID:        fmt.Sprintf("evt_%d", i),
			EventType: "payment.approved",
		}

		err := d.Dispatch(event)
		if err != nil {
			t.Fatalf("falha inesperada de backpressure no job %d: %v", i, err)
		}
	}

	// Aciona o graceful shutdown e aguarda processamento
	d.Stop()

	// Assert
	if int(processedCount.Load()) != totalJobs {
		t.Errorf("esperava %d jobs processados, mas obteve %d", totalJobs, processedCount.Load())
	}
}

// TestDispatcher_Backpressure testa a rejeição de eventos quando a fila está no limite.
func TestDispatcher_Backpressure(t *testing.T) {
	queueSize := 1 // Fila minúscula para testar o limite rápido
	d := dispatcher.New(1, queueSize)

	// Não chamamos o Start(), então ninguém está consumindo a fila.

	// Primeiro evento enche a fila (sucesso)
	err1 := d.Dispatch(dispatcher.WebhookEvent{ID: "1"})
	if err1 != nil {
		t.Errorf("não esperava erro no primeiro dispatch: %v", err1)
	}

	// Segundo evento excede o canal (deve falhar imediatamente)
	err2 := d.Dispatch(dispatcher.WebhookEvent{ID: "2"})
	if err2 == nil {
		t.Error("esperava um erro de backpressure, mas obteve nil")
	}
}
