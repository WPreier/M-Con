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
package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalValidates(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	if err := Validate(cfg, sec); err != nil {
		t.Fatal(err)
	}
}

func TestPlaintextSMTPOnlyLoopback(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	cfg.Providers.Items["remote"] = Provider{
		Type: "smtp", Host: "203.0.113.10", Port: 25, TLSMode: "none", Timeout: cfg.Queue.Lease,
	}
	err := Validate(cfg, sec)
	if err == nil || !strings.Contains(err.Error(), "plaintext SMTP") {
		t.Fatalf("expected plaintext rejection, got %v", err)
	}

	cfg, sec = Local(dir)
	cfg.Providers.Items["local-smtp"] = Provider{
		Type: "smtp", Host: "127.0.0.1", Port: 25, TLSMode: "none", Timeout: cfg.Queue.Lease,
	}
	if err := Validate(cfg, sec); err != nil {
		t.Fatal(err)
	}
}

func TestAllowExpiredDoesNotBlockStartup(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	cfg.Providers.Items["relay"] = Provider{
		Type: "smtp", Host: "smtp.example", Port: 587, TLSMode: "starttls", TLSAllowExpired: true, Timeout: cfg.Queue.Lease,
	}
	if err := Validate(cfg, sec); err != nil {
		t.Fatal(err)
	}
	cfg.Providers.Items["relay"] = Provider{
		Type: "smtp", Host: "smtp.example", Port: 587, TLSMode: "starttls", TLSInsecureSkipVerify: true, Timeout: cfg.Queue.Lease,
	}
	err := Validate(cfg, sec)
	if err == nil || !strings.Contains(err.Error(), "cannot disable certificate verification") {
		t.Fatalf("got %v", err)
	}
}

func TestRejectsBadTimeoutPolicy(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	cfg.Spam.OnTimeout = "drop"
	if err := Validate(cfg, sec); err == nil || !strings.Contains(err.Error(), "on_timeout") {
		t.Fatalf("got %v", err)
	}
}

func TestPublicTLSRequiredOffLoopback(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	cfg.Server.PublicAddr = ":8687"
	cfg.Server.TLS.Enabled = false
	if err := Validate(cfg, sec); err == nil || !strings.Contains(err.Error(), "tls") {
		t.Fatalf("got %v", err)
	}
}

func TestExampleFilesValidate(t *testing.T) {
	root := moduleRoot(t)
	cfg, err := Load(filepath.Join(root, "configs", "mcon.yaml.example"))
	if err != nil {
		t.Fatal(err)
	}
	sec, err := LoadSecrets(filepath.Join(root, "configs", "secrets.yaml.example"))
	if err != nil {
		t.Fatal(err)
	}
	// Example secrets are deliberately invalid placeholders; use a synthetic key
	// only for the configuration validation test.
	sec.Clients["website"] = ClientSecret{HMACSecret: "test-only-hmac-secret-value-32-bytes"}
	if err := Validate(cfg, sec); err != nil {
		t.Fatal(err)
	}
}

func TestMissingSecretRejected(t *testing.T) {
	dir := t.TempDir()
	cfg, sec := Local(dir)
	delete(sec.Clients, "website")
	if err := Validate(cfg, sec); err == nil {
		t.Fatal("expected missing hmac secret")
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
