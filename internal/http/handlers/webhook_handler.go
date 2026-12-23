package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/iRoberTLK/go-webhook-dispatcher/internal/dispatcher"
)

// WebhookHandler lida com as requisições HTTP de webhooks.
type WebhookHandler struct {
	dispatcher *dispatcher.Dispatcher
}

// NewWebhookHandler cria um novo handler com as dependências injetadas.
func NewWebhookHandler(d *dispatcher.Dispatcher) *WebhookHandler {
	return &WebhookHandler{
		dispatcher: d,
	}
}

// HandleIncomingWebhook é o endpoint que recebe POSTs do Gateway de Pagamento.
func (h *WebhookHandler) HandleIncomingWebhook(w http.ResponseWriter, r *http.Request) {
	// Lemos o corpo com teto de 1 MiB: backpressure também vale para o
	// tamanho do payload, não só para a fila.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			http.Error(w, `{"error": "payload excede o limite de 1 MiB"}`, http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, `{"error": "falha ao ler o corpo da requisição"}`, http.StatusBadRequest)
		return
	}

	// Parse rápido (apenas para extrair o ID e Tipo para o nosso Worker)
	// Em um cenário real, você extrairia a assinatura criptográfica (HMAC) do header aqui.
	var eventData struct {
		EventID string `json:"event_id"`
		Type    string `json:"type"`
	}

	if err := json.Unmarshal(body, &eventData); err != nil {
		http.Error(w, `{"error": "payload JSON inválido"}`, http.StatusBadRequest)
		return
	}

	// Monta o evento interno para o Dispatcher
	internalEvent := dispatcher.WebhookEvent{
		ID:        eventData.EventID,
		EventType: eventData.Type,
		Payload:   body, // Guardamos o payload original para processamento posterior
	}

	// Tenta colocar na fila (O motor concorrente assume daqui pra frente)
	err = h.dispatcher.Dispatch(internalEvent)
	if err != nil {
		// Fila cheia (Backpressure). Retornamos 429 Too Many Requests.
		// Gateways bons (Stone/Bradesco) vão tentar reenviar depois se virem um erro 4xx/5xx.
		http.Error(w, `{"error": "serviço temporariamente sobrecarregado"}`, http.StatusTooManyRequests)
		return
	}

	// Retorna sucesso para o Gateway imediatamente (Fast Response Time)
	// O processamento real ocorrerá em background pelos workers.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted) // 202 Accepted é o padrão semântico para processamento assíncrono
	w.Write([]byte(`{"status": "queued"}`))
}
