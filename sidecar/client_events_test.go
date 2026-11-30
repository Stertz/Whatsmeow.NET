package main

import (
	"encoding/json"
	"errors"
	"testing"

	"go.mau.fi/whatsmeow/types"
)

func TestEncodeClientEventProjectsCollectionsAndReportsUnsupportedKeys(t *testing.T) {
	type Base struct{ Failure, Shared string }
	type sample struct {
		Base
		Shared   string
		Failure  error
		Names    map[types.JID]string
		Counts   map[int]uint
		Sizes    map[uint8]int
		Items    []*string
		Fixed    [2]bool
		Raw      json.RawMessage
		Bytes    []byte
		Missing  *string
		Nothing  any
		Empty    map[string]int
		NoSlice  []int
		internal string
	}
	name := "item"
	event := encodeClientEvent(&sample{
		Base:    Base{Failure: "hidden", Shared: "hidden"},
		Shared:  "outer",
		Failure: errors.New("failed"),
		Names:   map[types.JID]string{types.NewJID("15550100", types.DefaultUserServer): "Example"},
		Counts:  map[int]uint{-1: 2},
		Sizes:   map[uint8]int{3: 4},
		Items:   []*string{&name, nil},
		Fixed:   [2]bool{true, false},
		Raw:     json.RawMessage(`{"value":1}`),
		Bytes:   []byte{1, 2},
	})
	if event.Type != "sample" || event.EncodingError != "" {
		t.Fatalf("unexpected event: %+v", event)
	}
	var data map[string]any
	if err := json.Unmarshal(event.Data, &data); err != nil {
		t.Fatal(err)
	}
	if _, nested := data["Base"]; nested || data["Shared"] != "outer" {
		t.Fatalf("expected embedded fields to be flattened under outer fields: %v", data)
	}
	if data["Failure"] != "failed" || data["Names"].(map[string]any)["15550100@s.whatsapp.net"] != "Example" ||
		data["Counts"].(map[string]any)["-1"] != 2.0 || data["Sizes"].(map[string]any)["3"] != 4.0 ||
		data["Items"].([]any)[0] != "item" || data["Items"].([]any)[1] != nil || data["Fixed"].([]any)[0] != true ||
		data["Raw"].(map[string]any)["value"] != 1.0 || data["Bytes"] != "AQI=" || data["Missing"] != nil ||
		data["Nothing"] != nil || data["Empty"] != nil || data["NoSlice"] != nil {
		t.Fatalf("unexpected projection: %v", data)
	}
	if _, ok := data["internal"]; ok {
		t.Fatal("unexported fields must not be projected")
	}

	unsupported := encodeClientEvent(struct{ Values map[float64]string }{map[float64]string{1: "one"}})
	if unsupported.EncodingError == "" || unsupported.Data != nil {
		t.Fatalf("expected an unsupported key error, got %+v", unsupported)
	}
}

func TestEncodeClientEventStopsAtTheProjectionDepth(t *testing.T) {
	type node struct{ Next *node }
	root := &node{}
	for current, i := root, 0; i < 130; i++ {
		current.Next = &node{}
		current = current.Next
	}
	if event := encodeClientEvent(root); event.EncodingError == "" {
		t.Fatal("expected deep events to report an encoding error")
	}
}
