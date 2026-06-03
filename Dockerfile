# ---------------------------------------------------------
# Stage 1: Build (Ambiente pesado com ferramentas de compilação)
# ---------------------------------------------------------
FROM golang:1.22-alpine AS builder

# Habilita CGO se necessário e adiciona dependências base
RUN apk update && apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Otimização de cache do Docker: copiamos apenas arquivos de módulos primeiro
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Agora copiamos o código fonte
COPY . .

# Compila o binário otimizado, sem debug tables (-s -w) para ficar menor
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /go/bin/webhook-dispatcher ./cmd/server/main.go

# ---------------------------------------------------------
# Stage 2: Produção (Imagem scratch minúscula e segura)
# ---------------------------------------------------------
FROM scratch

# Copia os certificados SSL raiz (necessário para APIs de pagamento como Stone/Bradesco)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copia a timezone correta
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
ENV TZ=America/Sao_Paulo

# Copia o binário
COPY --from=builder /go/bin/webhook-dispatcher /webhook-dispatcher

# Expõe a porta do servidor HTTP (que você criará no main.go futuramente)
EXPOSE 8080

ENTRYPOINT ["/webhook-dispatcher"]