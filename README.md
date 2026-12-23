# Go Webhook Dispatcher

[![CI](https://github.com/iRoberTLK/go-webhook-dispatcher/actions/workflows/test.yml/badge.svg)](https://github.com/iRoberTLK/go-webhook-dispatcher/actions/workflows/test.yml)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> **EN:** Async webhook dispatcher in pure Go stdlib — worker pool over a buffered
> channel, backpressure (HTTP 429 when the queue is full) and graceful shutdown
> that drains the queue. No Redis, no RabbitMQ, no dependencies. Built for
> payment-gateway webhooks; race-detector tested.

Microsserviço para recebimento e processamento assíncrono de webhooks, com foco em gateways de pagamento (Stone, Pagar.me, Bradesco). Só Standard Library do Go: concorrência idiomática sem Redis/RabbitMQ para filas simples em memória.

## Quickstart

```bash
docker compose up -d --build

curl -i -X POST http://localhost:8080/webhooks/gateway \
  -H "Content-Type: application/json" \
  -d '{"event_id":"stone_tx_12345","type":"payment.approved"}'
# HTTP/1.1 202 Accepted
# {"status": "queued"}

curl http://localhost:8080/health
# {"status":"up"}
```

Sem Docker: `go run ./cmd/server`

## Configuração

| Variável       | Default | Descrição                     |
| -------------- | ------- | ----------------------------- |
| `WORKER_COUNT` | `50`    | Workers consumindo a fila     |
| `QUEUE_SIZE`   | `10000` | Capacidade da fila em memória |
| `PORT`         | `8080`  | Porta HTTP                    |

Payload acima de **1 MiB** = `413`. Fila cheia = `429` (backpressure), para o gateway reenviar depois.

## Decisões de arquitetura

Vindo de PHP/Laravel (Redis + Horizon para async), aqui o Go resolve nativamente com **Worker Pool**:

* ⚡ **Fast HTTP Response:** handler valida, enfileira num *Buffered Channel* e retorna `202` em milissegundos.
* 🛡️ **Backpressure:** fila cheia = `429`, protegendo a memória (OOM).
* 🛑 **Graceful Shutdown:** `SIGTERM`/`SIGINT` para de aceitar requisições, drena a fila e aguarda os workers.

```mermaid
graph TD
    A[Gateway de Pagamento] -->|POST /webhooks/gateway| B(HTTP Handler)
    B -->|Parse & Validação| C{Fila Cheia?}
    C -->|Sim| D[Retorna HTTP 429]
    C -->|Não| E[(Buffered Channel)]
    E --> F[Worker 1]
    E --> G[Worker 2]
    E --> H[Worker N...]
    F --> I[Processa Regra de Negócio/Split]
    G --> I
    H --> I
```

## Funcionalidades

- [x] Goroutines + channels, `Stop` idempotente e protegido contra `Dispatch` concorrente
- [x] Testes de dispatcher e handler (202/400/413/429) com `-race` no CI
- [x] Docker multi-stage, imagem final `scratch`
- [x] Roteador nativo `net/http` (Go 1.22+)
- [x] Configuração por variáveis de ambiente

## Testes

```bash
go vet ./...
go test -v -race ./...
```

## ⚠️ Limitações conhecidas

Ponto de partida, não fila durável:

- Fila **em memória**: crash perde eventos enfileirados. Graceful shutdown drena num desligamento normal, mas não substitui persistência.
- Sem validação de assinatura **HMAC** ainda — não exponha publicamente sem isso ou um proxy que valide.
- Sem retry/DLQ: erro no `Processor` é logado e o evento, descartado.

## Roadmap

- [ ] Validação de assinatura HMAC
- [ ] Persistência opcional (PostgreSQL via `pgx`)
- [ ] DLQ com retry e backoff

## Licença

[MIT](LICENSE) © Roberval Molina
