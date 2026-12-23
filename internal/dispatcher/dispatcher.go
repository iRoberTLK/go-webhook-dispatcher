package dispatcher

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// WebhookEvent simula a estrutura do payload que chega do gateway de pagamento (ex: Stone, Bradesco)
type WebhookEvent struct {
	ID        string
	EventType string
	Payload   []byte
}

// Dispatcher é o motor central. Gerencia a fila e os workers.
type Dispatcher struct {
	workerCount int
	jobQueue    chan WebhookEvent
	wg          sync.WaitGroup
	stopped     atomic.Bool
	mu          sync.RWMutex // protege o fechamento do canal contra Dispatch concorrente
	stopOnce    sync.Once
	// Processor é uma função injetável para facilitar mocks nos testes de QA
	Processor func(ctx context.Context, event WebhookEvent) error
}

// New cria uma nova instância do Dispatcher.
// maxQueueSize define o limite da nossa fila em memória antes de aplicar backpressure.
func New(workerCount int, maxQueueSize int) *Dispatcher {
	if workerCount <= 0 {
		workerCount = 1
	}
	if maxQueueSize < 0 {
		maxQueueSize = 0
	}
	return &Dispatcher{
		workerCount: workerCount,
		jobQueue:    make(chan WebhookEvent, maxQueueSize),
	}
}

// Start inicializa o pool de workers e os deixa bloqueados aguardando jobs no canal.
func (d *Dispatcher) Start(ctx context.Context) {
	fmt.Printf("[Dispatcher] Iniciando %d workers...\n", d.workerCount)

	for i := 1; i <= d.workerCount; i++ {
		d.wg.Add(1)
		go d.worker(ctx, i)
	}
}

// Dispatch tenta colocar um evento na fila. Retorna erro se a fila estiver cheia (Backpressure).
func (d *Dispatcher) Dispatch(event WebhookEvent) error {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.stopped.Load() {
		return errors.New("dispatcher encerrado")
	}
	select {
	case d.jobQueue <- event:
		return nil
	default:
		// Backpressure: A fila encheu. No mundo real, o handler HTTP deve retornar um HTTP 429 ou 503.
		return errors.New("fila de processamento cheia")
	}
}

// Stop aciona o Graceful Shutdown.
// Bloqueia a execução até que todos os workers terminem suas tarefas atuais.
func (d *Dispatcher) Stop() {
	fmt.Println("[Dispatcher] Sinal de parada recebido. Fechando fila e aguardando workers...")

	// Fechar o canal faz com que o loop 'range d.jobQueue' dos workers termine
	// assim que o canal esvaziar. sync.Once torna Stop idempotente.
	d.stopOnce.Do(func() {
		d.mu.Lock()
		d.stopped.Store(true)
		close(d.jobQueue)
		d.mu.Unlock()
	})

	// Aguarda todos os workers chamarem d.wg.Done()
	d.wg.Wait()
	fmt.Println("[Dispatcher] Todos os workers finalizaram graciosamente.")
}

// worker é a rotina concorrente que consome a fila indefinidamente.
func (d *Dispatcher) worker(ctx context.Context, id int) {
	defer d.wg.Done() // Garante que avisaremos o WaitGroup quando o worker morrer

	// Range itera até que o canal seja FECHADO E ESVAZIADO.
	for job := range d.jobQueue {
		// Simula um timeout de processamento individual por job (importante para chamadas externas)
		jobCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

		if d.Processor != nil {
			err := d.Processor(jobCtx, job)
			if err != nil {
				// Num ambiente real, enviaríamos para uma DLQ (Dead Letter Queue) ou log de erro.
				fmt.Printf("[Worker %d] Erro ao processar job %s: %v\n", id, job.ID, err)
			}
		} else {
			// Fallback caso não haja processor injetado
			time.Sleep(10 * time.Millisecond) // Simulando IO
		}

		cancel() // Previne leak de contexto
	}
	fmt.Printf("[Worker %d] Encerrado.\n", id)
}
