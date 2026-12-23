package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iRoberTLK/go-webhook-dispatcher/internal/dispatcher"
)

func newHandler(workers, queue int) *WebhookHandler {
	d := dispatcher.New(workers, queue)
	d.Processor = func(ctx context.Context, event dispatcher.WebhookEvent) error { return nil }
	d.Start(context.Background())
	return NewWebhookHandler(d)
}

func TestHandleIncomingWebhookAccepted(t *testing.T) {
	h := newHandler(1, 10)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gateway",
		strings.NewReader(`{"event_id":"stone_tx_12345","type":"payment.approved"}`))
	rec := httptest.NewRecorder()
	h.HandleIncomingWebhook(rec, req)
	if rec.Code != http.StatusAccepted {
		t.Fatalf("esperado 202, veio %d", rec.Code)
	}
}

func TestHandleIncomingWebhookInvalidJSON(t *testing.T) {
	h := newHandler(1, 10)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gateway", strings.NewReader(`{invalido`))
	rec := httptest.NewRecorder()
	h.HandleIncomingWebhook(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperado 400, veio %d", rec.Code)
	}
}

func TestHandleIncomingWebhookPayloadTooLarge(t *testing.T) {
	h := newHandler(1, 10)
	big := `{"event_id":"x","type":"t","pad":"` + strings.Repeat("a", 1<<20) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gateway", strings.NewReader(big))
	rec := httptest.NewRecorder()
	h.HandleIncomingWebhook(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("esperado 413, veio %d", rec.Code)
	}
}

func TestHandleIncomingWebhookBackpressure(t *testing.T) {
	// Fila de tamanho 0 e nenhum worker consumindo: Dispatch sempre falha.
	d := dispatcher.New(1, 0)
	h := NewWebhookHandler(d)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/gateway",
		strings.NewReader(`{"event_id":"1","type":"payment.approved"}`))
	rec := httptest.NewRecorder()
	h.HandleIncomingWebhook(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("esperado 429, veio %d", rec.Code)
	}
}
