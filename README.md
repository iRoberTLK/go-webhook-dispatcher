🚀 Go Webhook Dispatcher

Um microsserviço de alta performance para recebimento e processamento assíncrono de Webhooks (focado em gateways de pagamento como Stone, Bradesco, etc.).

Construído puramente com a Standard Library do Go para demonstrar o uso avançado de concorrência idiomática, sem a necessidade de dependências pesadas externas (como Redis ou RabbitMQ) para filas simples em memória.

🧠 Decisões de Arquitetura

Vindo de ecossistemas como PHP/Laravel (onde o processamento assíncrono geralmente exige o setup de um Redis + Horizon/Worker daemon), este projeto demonstra o poder do Go para lidar com I/O intensivo nativamente.

A arquitetura utiliza o padrão Worker Pool:

Fast HTTP Response: O servidor web apenas valida o payload e o coloca em um Buffered Channel seguro para concorrência, retornando 202 Accepted em milissegundos.

Backpressure: Se o limite da fila for atingido, o sistema rejeita requisições com 429 Too Many Requests, protegendo a memória (OOM).

Graceful Shutdown: Intercepta sinais do S.O. (SIGTERM/SIGINT) para parar de aceitar requisições e aguardar o término do processamento dos workers ativos, garantindo zero perda de dados.

Diagrama de Fluxo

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


⚙️ Funcionalidades Principais

✅ Concorrência Segura: Uso extensivo de Goroutines e Channels.

✅ Testes Rigorosos: Cobertura de testes unitários com o -race detector ativo para garantir a ausência de Race Conditions.

✅ Multi-stage Docker Build: Imagem final scratch ultra leve e segura (apenas o binário e certificados SSL).

✅ Standard Router Go 1.22+: Utiliza as novas capacidades de roteamento nativo do net/http.

🚀 Como Executar

Opção 1: Usando Docker (Recomendado)

O projeto já conta com um Dockerfile otimizado e um docker-compose.yml.

# Subir o microsserviço em background
docker-compose up -d --build

# Acompanhar os logs
docker-compose logs -f app


Opção 2: Localmente via Go

# Baixar dependências
go mod tidy

# Iniciar o servidor
go run cmd/server/main.go


🧪 Como Testar

Para enviar um evento simulando um gateway de pagamento (no Windows, use o PowerShell):

Invoke-RestMethod -Uri http://localhost:8080/webhooks/gateway -Method POST -Headers @{"Content-Type"="application/json"} -Body '{"event_id": "stone_tx_12345", "type": "payment.approved"}'


No Linux/Mac/Git Bash:

curl -X POST http://localhost:8080/webhooks/gateway \
     -H "Content-Type: application/json" \
     -d '{"event_id": "stone_tx_12345", "type": "payment.approved"}'


Rodando a Suíte de QA (Testes)

Para rodar os testes unitários do motor de concorrência com o detector de falhas de memória:

go test -v -race ./...


🗺️ Roadmap e Próximos Passos

[ ] Implementar validação de assinatura HMAC (Segurança de Gateways).

[ ] Adicionar persistência em banco de dados (PostgreSQL via pgx).

[ ] Criação de uma Dead Letter Queue (DLQ) para eventos com falha.

Criado por [Seu Nome/iRoberTLK] - Desenvolvedor Full Stack & QA / Especializando-se em Go.