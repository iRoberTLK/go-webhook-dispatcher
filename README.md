# 🚀 Go Webhook Dispatcher

Um microsserviço de alta performance para recebimento e processamento assíncrono de Webhooks, com foco em integrações com gateways de pagamento (como Stone, Bradesco, etc.).

Construído puramente com a Standard Library do Go para demonstrar o uso avançado de concorrência idiomática, entregando alta performance sem a necessidade de dependências externas pesadas (como Redis ou RabbitMQ) para filas simples em memória.

---

## 🧠 Decisões de Arquitetura

Vindo de ecossistemas como PHP/Laravel — onde o processamento assíncrono geralmente exige a configuração de um Redis aliado a um daemon como o Horizon ou Workers —, este projeto demonstra o poder do Go para lidar com I/O intensivo de forma totalmente nativa.

A arquitetura utiliza o padrão **Worker Pool**:

* ⚡ **Fast HTTP Response:** O servidor web apenas valida o payload e o coloca em um *Buffered Channel* seguro para concorrência, retornando `202 Accepted` em milissegundos.
* 🛡️ **Backpressure:** Se o limite da fila for atingido, o sistema rejeita novas requisições com `429 Too Many Requests`, protegendo a memória de estourar (OOM).
* 🛑 **Graceful Shutdown:** Intercepta sinais do sistema operacional (`SIGTERM`/`SIGINT`) para parar de aceitar novas requisições e aguardar o término do processamento dos workers ativos, garantindo zero perda de dados.

### 📊 Diagrama de Fluxo

```mermaid
graph TD
    A[Gateway de Pagamento] -->|POST /webhooks/gateway| B(HTTP Handler)
    B -->|Parse & Validação| C{Canal/Fila Cheia?}
    C -->|Sim| D[Retorna HTTP 429]
    C -->|Não| E[(Buffered Channel)]
    E --> F[Worker 1]
    E --> G[Worker 2]
    E --> H[Worker N...]
    F --> I[Processa Regra de Negócio/Split]
    G --> I
    H --> I
```

---

## ⚙️ Funcionalidades Principais

- [x] **Concorrência Segura:** Uso extensivo de *Goroutines* e *Channels*.
- [x] **Testes Rigorosos:** Cobertura de testes unitários com o detector `-race` ativo para garantir a ausência de *Race Conditions*.
- [x] **Multi-stage Docker Build:** Imagem final `scratch` ultra leve e segura (contendo apenas o binário compilado e certificados SSL).
- [x] **Standard Router Go 1.22+:** Utiliza as novas capacidades de roteamento nativo do pacote `net/http`.

---

## 🚀 Como Executar

### Opção 1: Usando Docker (Recomendado)

O projeto já conta com um `Dockerfile` otimizado e um `docker-compose.yml` para facilitar o ambiente.

```bash
# Subir o microsserviço em background
docker-compose up -d --build

# Acompanhar os logs
docker-compose logs -f app
```

### Opção 2: Localmente via Go

```bash
# Baixar dependências
go mod tidy

# Iniciar o servidor
go run cmd/server/main.go
```

---

## 🧪 Como Testar

Para enviar um evento simulando um webhook de um gateway de pagamento, utilize um dos comandos abaixo de acordo com seu terminal:

**No Windows (PowerShell):**
```powershell
Invoke-RestMethod -Uri http://localhost:8080/webhooks/gateway -Method POST -Headers @{"Content-Type"="application/json"} -Body '{"event_id": "stone_tx_12345", "type": "payment.approved"}'
```

**No Linux / Mac / Git Bash:**
```bash
curl -X POST http://localhost:8080/webhooks/gateway \
     -H "Content-Type: application/json" \
     -d '{"event_id": "stone_tx_12345", "type": "payment.approved"}'
```

### Rodando a Suíte de QA (Testes)

Para rodar os testes unitários do motor de concorrência garantindo a varredura contra falhas de memória e condições de corrida:

```bash
go test -v -race ./...
```

---

## 🗺️ Roadmap e Próximos Passos

- [ ] Implementar validação de assinatura HMAC (Segurança padrão de Gateways).
- [ ] Adicionar persistência de dados em banco (PostgreSQL via `pgx`).
- [ ] Criação de uma *Dead Letter Queue* (DLQ) para reprocessamento de eventos com falha.

---

<p align="center">
  Criado por <b>[Seu Nome/iRoberTLK]</b><br>
  Desenvolvedor Full Stack & QA | Especializando-se em Go
</p>