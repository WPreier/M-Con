// Copyright 2026 Wolfgang Preier
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
package webhook

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"mcon/internal/store"
)

func TestSignedDeliveryAndRetry(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "mcon.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	var hits atomic.Int32
	var sig, eventID string
	secret := "test-only-webhook-secret-32-bytes"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		sig = r.Header.Get("X-MCon-Signature")
		body, err := io.ReadAll(r.Body)
		if err != nil || r.Header.Get("X-MCon-Signature-Version") != "2" || r.Header.Get("X-MCon-Event-ID") == "" {
			t.Error("invalid webhook metadata")
		}
		currentID := r.Header.Get("X-MCon-Event-ID")
		if eventID != "" && eventID != currentID {
			t.Error("retry changed event identity")
		}
		eventID = currentID
		want := SignV2(secret, r.Header.Get("X-MCon-Client"), r.Header.Get("X-MCon-Event"), currentID, r.Header.Get("X-MCon-Timestamp"), "http://"+r.Host, body)
		if sig != want {
			t.Error("webhook signature mismatch")
		}
		if hits.Load() == 1 {
			http.Error(w, "no", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	d := &Dispatcher{
		Store: st,
		HTTP:  srv.Client(),
		Endpoint: func(client string) (string, string, bool) {
			return srv.URL, secret, true
		},
	}
	now := time.Date(2026, 11, 22, 12, 0, 0, 0, time.UTC)
	if err := d.Emit(context.Background(), "website", "m1", "sent", "sent", "discard", now); err != nil {
		t.Fatal(err)
	}
	if err := d.Drain(context.Background(), now, 10); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 || len(sig) < 10 {
		t.Fatalf("hits %d sig %s", hits.Load(), sig)
	}
	body := []byte{}
	_ = body
	rows, err := st.ClaimWebhooks(context.Background(), 10, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		// The failed row is scheduled in the future, so the same timestamp must not claim it.
		t.Fatalf("expected no due rows, got %d", len(rows))
	}
	if err := d.Drain(context.Background(), now.Add(time.Hour), 10); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 2 {
		t.Fatalf("hits %d", hits.Load())
	}
	if sig == "" || eventID == "" {
		t.Fatal("missing signature")
	}
}

func mustPayload(t *testing.T, st *store.Store) []byte {
	t.Helper()
	var payload string
	if err := st.DB().QueryRow(`SELECT payload FROM webhooks`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	return []byte(payload)
}
