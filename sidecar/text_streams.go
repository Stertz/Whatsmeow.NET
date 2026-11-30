package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"go.mau.fi/whatsmeow/types/events"
)

const textStreamBuffer = 32

type textMessage struct {
	ID        string    `json:"id"`
	ChatJID   string    `json:"chatJid"`
	SenderJID string    `json:"senderJid"`
	Text      string    `json:"text"`
	IsFromMe  bool      `json:"isFromMe"`
	Timestamp time.Time `json:"timestamp"`
}

type textStreams struct {
	eventStreams[textMessage]
}

type eventStreams[T any] struct {
	mu          sync.Mutex
	subscribers map[chan T]struct{}
}

func (s *eventStreams[T]) subscribe() chan T {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.subscribers == nil {
		s.subscribers = make(map[chan T]struct{})
	}
	stream := make(chan T, textStreamBuffer)
	s.subscribers[stream] = struct{}{}
	return stream
}

func (s *eventStreams[T]) unsubscribe(stream chan T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.subscribers, stream)
}

func (s *eventStreams[T]) active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.subscribers) != 0
}

func (s *textStreams) publish(event *events.Message) {
	if event.SourceWebMsg != nil || event.Info.ID == "" || event.Info.Chat.IsEmpty() {
		return
	}

	text := event.Message.GetConversation()
	if text == "" {
		text = event.Message.GetExtendedTextMessage().GetText()
	}
	if text == "" {
		return
	}

	message := textMessage{
		ID:        event.Info.ID,
		ChatJID:   event.Info.Chat.String(),
		SenderJID: event.Info.Sender.String(),
		Text:      text,
		IsFromMe:  event.Info.IsFromMe,
		Timestamp: event.Info.Timestamp.UTC(),
	}
	s.broadcast(message)
}

func (s *eventStreams[T]) broadcast(message T) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for stream := range s.subscribers {
		select {
		case stream <- message:
		default:
			// End a slow stream rather than blocking Whatsmeow's event callback or hiding an overrun.
			delete(s.subscribers, stream)
			close(stream)
		}
	}
}

func (b *bridge) watchTextMessages(w http.ResponseWriter, r *http.Request) {
	watchStream(w, r, &b.textStreams.eventStreams)
}

func watchStream[T any](w http.ResponseWriter, r *http.Request, source *eventStreams[T]) {
	stream := source.subscribe()
	defer source.unsubscribe(stream)
	w.Header().Set("Content-Type", "application/x-ndjson")
	controller := http.NewResponseController(w)
	if err := controller.Flush(); err != nil {
		return
	}
	encoder := json.NewEncoder(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case message, open := <-stream:
			if !open || !writeStreamFrame(controller, encoder, message) {
				return
			}
		}
	}
}

func writeStreamFrame(controller *http.ResponseController, encoder *json.Encoder, value any) bool {
	_ = controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
	defer func() { _ = controller.SetWriteDeadline(time.Time{}) }()
	return encoder.Encode(value) == nil && controller.Flush() == nil
}
