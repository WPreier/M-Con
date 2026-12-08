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
package mailgun

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"mcon/internal/message"
)

func TestSend(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "api" || pass != "key" || r.URL.Path != "/v3/mg.example.com/messages" {
			t.Errorf("auth/path %s %v", r.URL.Path, ok)
		}
		if _, err := io.ReadAll(r.Body); err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"<mg-1>","message":"Queued"}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Domain: "mg.example.com", APIKey: "key", HTTP: srv.Client()}
	res, err := c.Send(context.Background(), message.Outbound{From: "a@b.c", To: []string{"c@d.e"}, Subject: "s", Text: "t"})
	if err != nil || res.ProviderMessageID != "<mg-1>" {
		t.Fatal(err, res)
	}
}
