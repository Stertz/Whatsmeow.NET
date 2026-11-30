package main

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

// fakeUpstream records each upstream call with its non-context arguments and returns configured results.
type fakeUpstream struct {
	calls   map[string][]any
	results map[string]any
	err     error
}

func (f *fakeUpstream) record(name string, args ...any) {
	if f.calls == nil {
		f.calls = make(map[string][]any)
	}
	f.calls[name] = append([]any{}, args...)
}

func fakeReturn[T any](f *fakeUpstream, name string, args ...any) (T, error) {
	f.record(name, args...)
	value, _ := f.results[name].(T)
	return value, f.err
}

// upstreamCase describes one route that forwards to a single upstream method.
type upstreamCase struct {
	name      string
	method    string
	path      string
	body      string
	upstream  string
	arguments []any
	result    any
	status    int
	response  string
}

func runUpstreamCases(t *testing.T, cases []upstreamCase) {
	t.Helper()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			device := &fakeDevice{connected: true}
			device.results = map[string]any{test.upstream: test.result}
			response := request(stubBridge(t, device, true).routes(testToken), test.method, test.path, test.body, testToken)
			status := test.status
			if status == 0 {
				status = http.StatusOK
			}
			if response.Code != status {
				t.Fatalf("expected %d, got %d: %s", status, response.Code, response.Body.String())
			}
			if test.response != "" && !jsonContains(t, response.Body.String(), test.response) {
				t.Fatalf("expected the response to contain %s, got %s", test.response, response.Body.String())
			}
			arguments, called := device.calls[test.upstream]
			if !called {
				t.Fatalf("%s was not called", test.upstream)
			}
			if test.arguments != nil && !reflect.DeepEqual(arguments, test.arguments) {
				t.Fatalf("unexpected %s arguments:\n got  %#v\n want %#v", test.upstream, arguments, test.arguments)
			}
		})
	}
}

// jsonContains compares compact JSON so that expectations ignore whitespace.
func jsonContains(t *testing.T, body, expected string) bool {
	t.Helper()
	var compact strings.Builder
	decoder := json.NewDecoder(strings.NewReader(body))
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("invalid JSON response %q: %v", body, err)
	}
	encoded, _ := json.Marshal(value)
	compact.Write(encoded)
	return strings.Contains(compact.String(), expected)
}

func runRejectedCases(t *testing.T, connected bool, cases map[string][3]string) {
	t.Helper()
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			device := &fakeDevice{connected: connected}
			response := request(stubBridge(t, device, true).routes(testToken), test[0], test[1], test[2], testToken)
			expected := http.StatusBadRequest
			if !connected {
				expected = http.StatusConflict
			}
			if response.Code != expected || len(device.calls) != 0 {
				t.Fatalf("expected %d without an upstream call, got %d and %v", expected, response.Code, device.calls)
			}
		})
	}
}
