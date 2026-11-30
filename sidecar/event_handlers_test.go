package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/types/events"
	"google.golang.org/protobuf/proto"
)

// fakeEventHandlers keeps registered handlers so that tests can dispatch events like upstream.
type fakeEventHandlers struct {
	handlerMu sync.Mutex
	next      uint32
	handlers  map[uint32]whatsmeow.EventHandlerWithSuccessStatus
	removed   []uint32
}

func (f *fakeEventHandlers) add(handler whatsmeow.EventHandlerWithSuccessStatus) uint32 {
	f.handlerMu.Lock()
	defer f.handlerMu.Unlock()
	if f.handlers == nil {
		f.handlers = make(map[uint32]whatsmeow.EventHandlerWithSuccessStatus)
	}
	f.next++
	f.handlers[f.next] = handler
	return f.next
}

func (f *fakeEventHandlers) AddEventHandler(handler whatsmeow.EventHandler) uint32 {
	return f.add(func(event any) bool {
		handler(event)
		return true
	})
}

func (f *fakeEventHandlers) AddEventHandlerWithSuccessStatus(handler whatsmeow.EventHandlerWithSuccessStatus) uint32 {
	return f.add(handler)
}

func (f *fakeEventHandlers) RemoveEventHandler(id uint32) bool {
	f.handlerMu.Lock()
	defer f.handlerMu.Unlock()
	_, ok := f.handlers[id]
	delete(f.handlers, id)
	f.removed = append(f.removed, id)
	return ok
}

func (f *fakeEventHandlers) dispatch(event any) []bool {
	f.handlerMu.Lock()
	handlers := make([]whatsmeow.EventHandlerWithSuccessStatus, 0, len(f.handlers))
	for _, handler := range f.handlers {
		handlers = append(handlers, handler)
	}
	f.handlerMu.Unlock()
	results := make([]bool, 0, len(handlers))
	for _, handler := range handlers {
		results = append(results, handler(event))
	}
	return results
}

type handlerStream struct {
	response *http.Response
	frames   *bufio.Scanner
	id       uint32
}

func openHandlerStream(t *testing.T, ctx context.Context, server *httptest.Server, query string) *handlerStream {
	t.Helper()
	response := openStream(t, ctx, server, http.MethodGet, "/v1/events/handlers"+query)
	stream := &handlerStream{response: response, frames: bufio.NewScanner(response.Body)}
	stream.id = stream.next(t).HandlerID
	if stream.id == 0 {
		t.Fatal("the first frame must carry the handler ID")
	}
	return stream
}

func (s *handlerStream) next(t *testing.T) handlerFrame {
	t.Helper()
	if !s.frames.Scan() {
		t.Fatalf("the stream ended: %v", s.frames.Err())
	}
	var frame handlerFrame
	if err := json.Unmarshal(s.frames.Bytes(), &frame); err != nil {
		t.Fatal(err)
	}
	return frame
}

func postJSON(t *testing.T, server *httptest.Server, path, body string) *http.Response {
	t.Helper()
	r, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+testToken)
	response, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	return response
}

func TestEventHandlerStreamsEventsAndRemovesTheUpstreamHandler(t *testing.T) {
	device := &fakeDevice{}
	server := httptest.NewServer(stubBridge(t, device, true).routes(testToken))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	stream := openHandlerStream(t, ctx, server, "")
	defer stream.response.Body.Close()

	device.dispatch(incomingTestMessage(&waE2E.Message{Conversation: proto.String("Hello")}))
	device.dispatch(&events.Connected{})

	first, second := stream.next(t), stream.next(t)
	if first.Type != "Message" || first.Sequence != 1 || !strings.Contains(string(first.Data), `"Chat":"12001@g.us"`) ||
		second.Type != "Connected" || second.Sequence != 2 {
		t.Fatalf("unexpected frames: %+v %+v", first, second)
	}
	removed := postJSON(t, server, "/v1/events/handlers/remove", `{"handlerId":`+jsonNumber(stream.id)+`}`)
	var result bool
	if err := json.NewDecoder(removed.Body).Decode(&result); err != nil || !result {
		t.Fatalf("expected the handler to be removed, got %v (%v)", result, err)
	}
	if _, err := io.ReadAll(stream.response.Body); err != nil {
		t.Fatal(err)
	}
	again := postJSON(t, server, "/v1/events/handlers/remove", `{"handlerId":`+jsonNumber(stream.id)+`}`)
	if err := json.NewDecoder(again.Body).Decode(&result); err != nil || result {
		t.Fatalf("a removed handler cannot be removed again, got %v (%v)", result, err)
	}
}

func TestAcknowledgedEventHandlerWaitsForTheDotNetResult(t *testing.T) {
	device := &fakeDevice{}
	server := httptest.NewServer(stubBridge(t, device, true).routes(testToken))
	defer server.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	stream := openHandlerStream(t, ctx, server, "?ack=true")
	defer stream.response.Body.Close()

	results := make(chan []bool, 1)
	go func() { results <- device.dispatch(&events.Connected{}) }()
	frame := stream.next(t)
	select {
	case <-results:
		t.Fatal("upstream dispatch must wait for the handler result")
	case <-time.After(50 * time.Millisecond):
	}
	if response := postJSON(t, server, "/v1/events/handlers/result",
		`{"handlerId":`+jsonNumber(stream.id)+`,"sequence":`+jsonNumber(uint32(frame.Sequence))+`,"success":false}`); response.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected result status: %d", response.StatusCode)
	}
	if got := <-results; len(got) != 1 || got[0] {
		t.Fatalf("expected the failed result to reach upstream, got %v", got)
	}
	for _, body := range []string{
		`{"handlerId":` + jsonNumber(stream.id) + `,"sequence":99,"success":true}`,
		`{"handlerId":12345,"sequence":1,"success":true}`,
	} {
		if response := postJSON(t, server, "/v1/events/handlers/result", body); response.StatusCode != http.StatusNotFound {
			t.Fatalf("expected an unknown result to be rejected, got %d", response.StatusCode)
		}
	}
	if response := postJSON(t, server, "/v1/events/handlers/result", `{"x":1}`); response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected invalid input to be rejected, got %d", response.StatusCode)
	}
	if response := postJSON(t, server, "/v1/events/handlers/remove", `{"x":1}`); response.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected invalid input to be rejected, got %d", response.StatusCode)
	}

	if response := postJSON(t, server, "/v1/events/handlers/remove-all", ""); response.StatusCode != http.StatusNoContent {
		t.Fatalf("unexpected remove-all status: %d", response.StatusCode)
	}
	if got := device.dispatch(&events.Connected{}); len(got) != 0 || len(device.removed) != 1 {
		t.Fatalf("remove-all must remove the .NET handlers, got %v and %v", got, device.removed)
	}
}

func TestEventSubscriptionReportsFailureWhenItEndsOrTimesOut(t *testing.T) {
	closed := newEventSubscription(&fakeDevice{})
	closed.close()
	closed.offer(&events.Connected{})
	if closed.deliver(&events.Connected{}) || len(closed.frames) != 0 {
		t.Fatal("a closed subscription must not accept events")
	}

	previous := eventResultTimeout
	eventResultTimeout = 20 * time.Millisecond
	t.Cleanup(func() { eventResultTimeout = previous })
	waiting := newEventSubscription(&fakeDevice{})
	if waiting.deliver(&events.Connected{}) {
		t.Fatal("an unanswered event must report failure")
	}
	full := newEventSubscription(&fakeDevice{})
	for range textStreamBuffer {
		full.frames <- handlerFrame{}
	}
	if full.deliver(&events.Connected{}) {
		t.Fatal("an undeliverable event must report failure")
	}
	ending := newEventSubscription(&fakeDevice{})
	go func() {
		<-ending.frames
		ending.close()
	}()
	eventResultTimeout = time.Second
	if ending.deliver(&events.Connected{}) {
		t.Fatal("an event whose subscription ends must report failure")
	}
	if ending.complete(1, true) {
		t.Fatal("a finished event cannot receive a result")
	}

	slow := newEventSubscription(&fakeDevice{})
	for range textStreamBuffer + 1 {
		slow.offer(&events.Connected{})
	}
	select {
	case <-slow.done:
	default:
		t.Fatal("a slow consumer must lose its subscription")
	}
}

func TestEventHandlerRejectsOverlapsAndMissingDevicesAndEndsOnReload(t *testing.T) {
	b := stubBridge(t, &fakeDevice{}, true)
	b.mu.Lock()
	if response := request(b.routes(testToken), http.MethodGet, "/v1/events/handlers", "", testToken); response.Code != http.StatusConflict {
		t.Fatalf("expected a conflict, got %d", response.Code)
	}
	b.mu.Unlock()
	if response := request((&bridge{}).routes(testToken), http.MethodGet, "/v1/events/handlers", "", testToken); response.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected a missing device, got %d", response.Code)
	}

	database, err := openStore(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	device := &fakeDevice{}
	b = stubBridge(t, device, true)
	b.database = database
	subscription := newEventSubscription(device)
	subscription.id = device.AddEventHandler(subscription.offer)
	b.subscriptions = map[uint32]*eventSubscription{subscription.id: subscription}
	if err := b.loadDevice(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-subscription.done:
	default:
		t.Fatal("reloading the device must end subscriptions to the old client")
	}
	if len(b.subscriptions) != 0 || len(device.removed) != 1 {
		t.Fatalf("expected the old handler to be removed, got %v", device.removed)
	}
}

func jsonNumber(value uint32) string {
	data, _ := json.Marshal(value)
	return string(data)
}
