package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"
	"google.golang.org/protobuf/proto"
)

const maxUpstreamRequestBytes = 16 * 1024 * 1024

// badRequest marks invalid caller input found while preparing an upstream call.
type badRequest string

func (e badRequest) Error() string { return string(e) }

// upstreamCall decodes an optional JSON request, runs one upstream operation, and writes its projected result.
// Results use the upstream Go field names, with JIDs as strings and protobuf messages as encoded bytes.
func upstreamCall[Request any](
	b *bridge, connected bool, call func(context.Context, Request) (any, error),
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request Request
		if !decodeOptionalRequest(w, r, &request) || connected && !b.requireConnected(w) {
			return
		}
		result, err := call(r.Context(), request)
		writeUpstreamResult(w, result, err)
	}
}

func decodeOptionalRequest(w http.ResponseWriter, r *http.Request, result any) bool {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUpstreamRequestBytes))
	if err != nil {
		http.Error(w, "The request body is too large or could not be read.", http.StatusBadRequest)
		return false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return true
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if decoder.Decode(result) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		http.Error(w, "Expected one JSON object.", http.StatusBadRequest)
		return false
	}
	return true
}

func writeUpstreamResult(w http.ResponseWriter, result any, err error) {
	var invalid badRequest
	switch {
	case errors.As(err, &invalid):
		http.Error(w, string(invalid), http.StatusBadRequest)
	case errors.Is(err, whatsmeow.ErrNotConnected), errors.Is(err, whatsmeow.ErrNotLoggedIn):
		http.Error(w, "Connect a paired device before using this operation.", http.StatusConflict)
	case err != nil:
		http.Error(w, "Whatsmeow could not complete the requested operation.", http.StatusBadGateway)
	case result == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		projected, err := projectEventValue(reflect.ValueOf(result), 0)
		if err != nil {
			http.Error(w, "The bridge could not encode the Whatsmeow result.", http.StatusInternalServerError)
			return
		}
		writeJSON(w, projected)
	}
}

// noResult adapts an upstream operation without a result.
func noResult(err error) (any, error) { return nil, err }

func jidArgument(value string) (types.JID, error) {
	jid, err := types.ParseJID(value)
	if err != nil || jid.User == "" || jid.Server == "" {
		return types.JID{}, badRequest("Provide a JID with a user and server.")
	}
	return jid, nil
}

func optionalJIDArgument(value string) (types.JID, error) {
	if value == "" {
		return types.JID{}, nil
	}
	return jidArgument(value)
}

func jidArguments(values []string) ([]types.JID, error) {
	result := make([]types.JID, 0, len(values))
	for _, value := range values {
		jid, err := jidArgument(value)
		if err != nil {
			return nil, err
		}
		result = append(result, jid)
	}
	return result, nil
}

func protobufArgument[T proto.Message](data []byte, message T) (T, error) {
	if data == nil || proto.Unmarshal(data, message) != nil {
		var zero T
		return zero, badRequest("Provide an encoded protobuf message.")
	}
	return message, nil
}
