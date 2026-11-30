package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"go.mau.fi/whatsmeow"
)

type eventHandlers interface {
	AddEventHandler(whatsmeow.EventHandler) uint32
	AddEventHandlerWithSuccessStatus(whatsmeow.EventHandlerWithSuccessStatus) uint32
	RemoveEventHandler(uint32) bool
}

// eventResultTimeout bounds how long upstream dispatch waits for a .NET handler result.
var eventResultTimeout = 2 * time.Minute

// handlerFrame is one NDJSON frame: the handler ID first, then events with sequence numbers.
type handlerFrame struct {
	HandlerID     uint32          `json:"handlerId,omitempty"`
	Sequence      uint64          `json:"sequence,omitempty"`
	Type          string          `json:"type,omitempty"`
	Data          json.RawMessage `json:"data,omitempty"`
	EncodingError string          `json:"encodingError,omitempty"`
}

// eventSubscription is an upstream event handler whose events are streamed to one .NET registration.
type eventSubscription struct {
	device   bridgeDevice
	id       uint32
	frames   chan handlerFrame
	done     chan struct{}
	once     sync.Once
	sequence atomic.Uint64
	mu       sync.Mutex
	pending  map[uint64]chan bool
}

func newEventSubscription(device bridgeDevice) *eventSubscription {
	return &eventSubscription{
		device: device, frames: make(chan handlerFrame, textStreamBuffer), done: make(chan struct{}),
		pending: make(map[uint64]chan bool),
	}
}

func (s *eventSubscription) close() { s.once.Do(func() { close(s.done) }) }

func (s *eventSubscription) frame(event any) handlerFrame {
	encoded := encodeClientEvent(event)
	return handlerFrame{Sequence: s.sequence.Add(1), Type: encoded.Type, Data: encoded.Data, EncodingError: encoded.EncodingError}
}

// offer queues an event without blocking upstream dispatch. A consumer that falls behind loses its subscription.
func (s *eventSubscription) offer(event any) {
	select {
	case <-s.done:
		return
	default:
	}
	select {
	case s.frames <- s.frame(event):
	default:
		s.close()
	}
}

// deliver blocks upstream dispatch until the .NET handler reports a result, like a Go handler would.
func (s *eventSubscription) deliver(event any) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	frame := s.frame(event)
	result := make(chan bool, 1)
	s.mu.Lock()
	s.pending[frame.Sequence] = result
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.pending, frame.Sequence)
		s.mu.Unlock()
	}()
	timeout := time.NewTimer(eventResultTimeout)
	defer timeout.Stop()
	select {
	case s.frames <- frame:
	case <-s.done:
		return false
	case <-timeout.C:
		return false
	}
	select {
	case success := <-result:
		return success
	case <-s.done:
		return false
	case <-timeout.C:
		return false
	}
}

func (s *eventSubscription) complete(sequence uint64, success bool) bool {
	s.mu.Lock()
	result, ok := s.pending[sequence]
	s.mu.Unlock()
	if ok {
		select {
		case result <- success:
		default:
		}
	}
	return ok
}

func (b *bridge) registerEventHandlers(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/events/handlers", b.watchEventHandler)
	mux.HandleFunc("POST /v1/events/handlers/result", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			HandlerID uint32 `json:"handlerId"`
			Sequence  uint64 `json:"sequence"`
			Success   bool   `json:"success"`
		}
		if !decodeOptionalRequest(w, r, &request) {
			return
		}
		subscription := b.subscription(request.HandlerID)
		if subscription == nil || !subscription.complete(request.Sequence, request.Success) {
			http.Error(w, "The event is not waiting for a result.", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /v1/events/handlers/remove", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			HandlerID uint32 `json:"handlerId"`
		}
		if !decodeOptionalRequest(w, r, &request) {
			return
		}
		subscription := b.subscription(request.HandlerID)
		writeJSON(w, subscription != nil && b.removeSubscription(subscription))
	})
	mux.HandleFunc("POST /v1/events/handlers/remove-all", func(w http.ResponseWriter, _ *http.Request) {
		b.removeAllSubscriptions()
		w.WriteHeader(http.StatusNoContent)
	})
}

// watchEventHandler adds an upstream handler and streams its events until the caller or the bridge ends it.
func (b *bridge) watchEventHandler(w http.ResponseWriter, r *http.Request) {
	acknowledge := r.URL.Query().Get("ack") == "true"
	if !b.mu.TryLock() {
		http.Error(w, "Another bridge operation is in progress.", http.StatusConflict)
		return
	}
	if b.client == nil {
		b.mu.Unlock()
		http.Error(w, "The device is unavailable.", http.StatusServiceUnavailable)
		return
	}
	subscription := newEventSubscription(b.client)
	if acknowledge {
		subscription.id = b.client.AddEventHandlerWithSuccessStatus(subscription.deliver)
	} else {
		subscription.id = b.client.AddEventHandler(subscription.offer)
	}
	b.subscriptionsMu.Lock()
	if b.subscriptions == nil {
		b.subscriptions = make(map[uint32]*eventSubscription)
	}
	b.subscriptions[subscription.id] = subscription
	b.subscriptionsMu.Unlock()
	b.mu.Unlock()
	defer b.removeSubscription(subscription)

	w.Header().Set("Content-Type", "application/x-ndjson")
	controller, encoder := http.NewResponseController(w), json.NewEncoder(w)
	if !writeStreamFrame(controller, encoder, handlerFrame{HandlerID: subscription.id}) {
		return
	}
	for {
		select {
		case <-r.Context().Done():
			return
		case <-subscription.done:
			return
		case frame := <-subscription.frames:
			if !writeStreamFrame(controller, encoder, frame) {
				return
			}
		}
	}
}

func (b *bridge) subscription(id uint32) *eventSubscription {
	b.subscriptionsMu.Lock()
	defer b.subscriptionsMu.Unlock()
	return b.subscriptions[id]
}

// removeSubscription ends the stream before removing the upstream handler, because upstream holds its handler
// lock while a handler waits for a result.
func (b *bridge) removeSubscription(subscription *eventSubscription) bool {
	subscription.close()
	b.subscriptionsMu.Lock()
	current := b.subscriptions[subscription.id] == subscription
	if current {
		delete(b.subscriptions, subscription.id)
	}
	b.subscriptionsMu.Unlock()
	return current && subscription.device.RemoveEventHandler(subscription.id)
}

func (b *bridge) removeAllSubscriptions() {
	b.subscriptionsMu.Lock()
	subscriptions := make([]*eventSubscription, 0, len(b.subscriptions))
	for _, subscription := range b.subscriptions {
		subscriptions = append(subscriptions, subscription)
	}
	b.subscriptionsMu.Unlock()
	for _, subscription := range subscriptions {
		b.removeSubscription(subscription)
	}
}
