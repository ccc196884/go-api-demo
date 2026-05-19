package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/stripe/stripe-go/v76"
	"github.com/stripe/stripe-go/v76/webhook"
)

var (
	processedEvents sync.Map
)

// WebhookRouter returns a chi.Router for /api/v1/webhook
func WebhookRouter() http.Handler {
	r := chi.NewRouter()
	r.Post("/stripe", handleStripeWebhook)
	return r
}

func handleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	const maxBodyBytes = int64(65536)
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Unable to read request body", http.StatusServiceUnavailable)
		return
	}

	sigHeader := r.Header.Get("Stripe-Signature")
	secret := os.Getenv("STRIPE_WEBHOOK_SECRET")

	event, err := webhook.ConstructEvent(payload, sigHeader, secret)
	if err != nil {
		log.Printf("Webhook signature verification failed: %v", err)
		http.Error(w, "Invalid signature", http.StatusBadRequest)
		return
	}

	// Idempotency check: skip already-processed events
	if _, loaded := processedEvents.LoadOrStore(event.ID, true); loaded {
		log.Printf("Duplicate event received, skipping: %s", event.ID)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "duplicate"})
		return
	}

	switch event.Type {
	case stripe.EventTypeChargeSucceeded:
		log.Printf("Charge succeeded: event_id=%s", event.ID)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "charge.succeeded handled"})

	case stripe.EventTypePaymentIntentSucceeded:
		log.Printf("PaymentIntent succeeded: event_id=%s", event.ID)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "payment_intent.succeeded handled"})

	default:
		log.Printf("Unhandled event type: %s", event.Type)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "unhandled"})
	}
}
