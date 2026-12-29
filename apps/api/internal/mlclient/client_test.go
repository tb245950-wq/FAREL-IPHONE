package mlclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestMockPriorityContract(t *testing.T) {
	var label atomic.Value
	label.Store("P1")
	var mode atomic.Value
	mode.Store("valid")
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		if r.Header.Get("Authorization") != "Bearer synthetic-test-token" {
			w.WriteHeader(401)
			return
		}
		if r.URL.Path == "/ready" {
			if mode.Load() == "unavailable" {
				w.WriteHeader(503)
			} else {
				w.WriteHeader(200)
			}
			return
		}
		if mode.Load() == "timeout" {
			time.Sleep(60 * time.Millisecond)
			return
		}
		if mode.Load() == "unavailable" {
			w.WriteHeader(503)
			return
		}
		if mode.Load() == "invalid-json" {
			fmt.Fprint(w, "{")
			return
		}
		var req Request
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			w.WriteHeader(400)
			return
		}
		version := req.RequestedModelVersion
		if mode.Load() == "missing-version" {
			version = ""
		}
		response := Response{ContractVersion: "v1", RequestID: req.RequestID, FeatureSchemaVersion: req.FeatureSchemaVersion, ModelVersion: version, PredictedPriority: label.Load().(string), PredictedAt: time.Now().UTC()}
		if mode.Load() == "confidence" {
			n := 0.8
			response.Confidence = &n
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()
	client, e := New(server.URL, "synthetic-test-token", 25*time.Millisecond, 1)
	if e != nil {
		t.Fatal(e)
	}
	request := Request{ContractVersion: "v1", RequestID: "550e8400-e29b-41d4-a716-446655440000", FeatureSchemaVersion: "test-only", RequestedModelVersion: "MOCK-P05-TEST", Features: json.RawMessage(`{"test_only":true}`)}
	if !client.Ready(context.Background()) {
		t.Fatal("mock ready failed")
	}
	for _, p := range []string{"P1", "P2", "P3", "P4"} {
		label.Store(p)
		got, e := client.Predict(context.Background(), request)
		if e != nil || got.PredictedPriority != p {
			t.Fatalf("%s: %+v %v", p, got, e)
		}
	}
	for _, tc := range []struct{ mode, label string }{{"valid", "P5"}, {"missing-version", "P1"}, {"confidence", "P1"}, {"invalid-json", "P1"}, {"timeout", "P1"}, {"unavailable", "P1"}} {
		mode.Store(tc.mode)
		label.Store(tc.label)
		if _, e := client.Predict(context.Background(), request); e == nil {
			t.Fatalf("%s accepted", tc.mode)
		}
	}
	mode.Store("unavailable")
	if client.Ready(context.Background()) {
		t.Fatal("unavailable mock ready")
	}
	if attempts.Load() < 10 {
		t.Fatal("mock cases not exercised")
	}
}
