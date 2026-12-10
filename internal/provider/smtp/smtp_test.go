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
package smtp

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"mcon/internal/message"
	"mcon/internal/provider"
)

func TestSinkCodes(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go serveSink(ln)

	client := &Client{Host: "127.0.0.1", Port: ln.Addr().(*net.TCPAddr).Port, TLSMode: "none", Timeout: 2 * time.Second, HELO: "mcon.test"}
	raw := []byte("Subject: hi\r\n\r\nhello\r\n")
	cases := []struct {
		to   string
		perm bool
		temp bool
	}{
		{"ok@example.com", false, false},
		{"temp@example.com", false, true},
		{"perm@example.com", true, false},
	}
	for _, tc := range cases {
		_, err := client.Send(context.Background(), message.Outbound{From: "noreply@example.com", To: []string{tc.to}, Raw: raw, MessageID: "<1@example.com>"})
		if tc.perm {
			if !provider.IsPermanent(err) {
				t.Fatalf("%s want permanent, got %v", tc.to, err)
			}
			continue
		}
		if tc.temp {
			if !provider.IsTransient(err) {
				t.Fatalf("%s want transient, got %v", tc.to, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s %v", tc.to, err)
		}
	}
}

func TestPlaintextRemoteRejected(t *testing.T) {
	c := &Client{Host: "203.0.113.10", Port: 25, TLSMode: "none"}
	_, err := c.Send(context.Background(), message.Outbound{From: "a@b.c", To: []string{"c@d.e"}, Raw: []byte("x\r\n")})
	if !provider.IsPermanent(err) {
		t.Fatalf("got %v", err)
	}
}

func TestTLSConfigInsecureSkipVerify(t *testing.T) {
	c := &Client{Host: "smtp.internal.example", InsecureSkipVerify: true}
	cfg, err := c.tlsConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InsecureSkipVerify || cfg.ServerName != "smtp.internal.example" || cfg.VerifyPeerCertificate != nil {
		t.Fatalf("%+v", cfg)
	}
	c2 := &Client{Host: "smtp.example.com"}
	cfg2, err := c2.tlsConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.InsecureSkipVerify {
		t.Fatal("default must verify certificates")
	}
}

func TestAllowExpiredAcceptsOnlyExpiredTrustedName(t *testing.T) {
	now := time.Now()
	ca, caKey := testCA(t)
	expired := testLeaf(t, ca, caKey, "smtp.example", now.Add(-48*time.Hour), now.Add(-time.Hour))
	future := testLeaf(t, ca, caKey, "smtp.example", now.Add(time.Hour), now.Add(48*time.Hour))
	other := testLeaf(t, ca, caKey, "other.example", now.Add(-48*time.Hour), now.Add(-time.Hour))
	caFile := writePEM(t, "ca.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw}))

	if err := dialTLS(t, expired, &Client{Host: "smtp.example", AllowExpired: true, CABundle: caFile}); err != nil {
		t.Fatalf("expired trusted name: %v", err)
	}
	if err := dialTLS(t, expired, &Client{Host: "smtp.example", CABundle: caFile}); err == nil {
		t.Fatal("expired certificate accepted without tls_allow_expired")
	}
	if err := dialTLS(t, future, &Client{Host: "smtp.example", AllowExpired: true, CABundle: caFile}); err == nil {
		t.Fatal("not-yet-valid certificate accepted")
	}
	if err := dialTLS(t, other, &Client{Host: "smtp.example", AllowExpired: true, CABundle: caFile}); err == nil {
		t.Fatal("wrong name accepted")
	}
	if err := dialTLS(t, expired, &Client{Host: "smtp.example", AllowExpired: true}); err == nil {
		t.Fatal("untrusted certificate accepted")
	}

	now = time.Now()
	pinnedName := "relay.example"
	pinnedCert, pinnedDER := selfSigned(t, pinnedName, now.Add(-48*time.Hour), now.Add(-time.Hour))
	pinFile := writePEM(t, "pin.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: pinnedDER}))
	if err := dialTLS(t, pinnedCert, &Client{Host: "192.0.2.10", ServerName: pinnedName, AllowExpired: true, CABundle: pinFile}); err != nil {
		t.Fatalf("pinned expired common name: %v", err)
	}
	if err := dialTLS(t, pinnedCert, &Client{Host: "192.0.2.10", ServerName: "other.example", AllowExpired: true, CABundle: pinFile}); err == nil {
		t.Fatal("pinned certificate accepted for a different name")
	}
	futurePin, futureDER := selfSigned(t, pinnedName, now.Add(time.Hour), now.Add(48*time.Hour))
	futureFile := writePEM(t, "future.pem", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: futureDER}))
	if err := dialTLS(t, futurePin, &Client{Host: "192.0.2.10", ServerName: pinnedName, AllowExpired: true, CABundle: futureFile}); err == nil {
		t.Fatal("not-yet-valid pinned certificate accepted")
	}
}

func serveSink(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go func(conn net.Conn) {
			defer conn.Close()
			r := bufio.NewReader(conn)
			w := bufio.NewWriter(conn)
			_, _ = w.WriteString("220 sink ready\r\n")
			_ = w.Flush()
			var badCode int
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				line = strings.TrimRight(line, "\r\n")
				upper := strings.ToUpper(line)
				switch {
				case strings.HasPrefix(upper, "EHLO"), strings.HasPrefix(upper, "HELO"):
					_, _ = w.WriteString("250-sink\r\n250 OK\r\n")
				case strings.HasPrefix(upper, "MAIL"):
					_, _ = w.WriteString("250 OK\r\n")
				case strings.HasPrefix(upper, "RCPT"):
					code := 250
					if strings.Contains(line, "temp@") {
						code = 450
						badCode = 450
					}
					if strings.Contains(line, "perm@") {
						code = 550
						badCode = 550
					}
					_, _ = w.WriteString(itoa(code) + " OK\r\n")
				case strings.HasPrefix(upper, "DATA"):
					_, _ = w.WriteString("354 go ahead\r\n")
					_ = w.Flush()
					for {
						l, err := r.ReadString('\n')
						if err != nil {
							return
						}
						if strings.TrimRight(l, "\r\n") == "." {
							break
						}
					}
					code := 250
					if badCode != 0 {
						code = badCode
					}
					_, _ = w.WriteString(itoa(code) + " done\r\n")
				case strings.HasPrefix(upper, "QUIT"):
					_, _ = w.WriteString("221 bye\r\n")
					_ = w.Flush()
					return
				default:
					_, _ = w.WriteString("250 OK\r\n")
				}
				_ = w.Flush()
			}
		}(conn)
	}
}

func itoa(n int) string {
	return strconvItoa(n)
}

func dialTLS(t *testing.T, cert tls.Certificate, client *Client) error {
	t.Helper()
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, _ = conn.Read(make([]byte, 1))
	}()
	cfg, err := client.tlsConfig()
	if err != nil {
		return err
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 2 * time.Second}, "tcp", ln.Addr().String(), cfg)
	if conn != nil {
		_ = conn.Close()
	}
	<-done
	return err
}

func testCA(t *testing.T) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-72 * time.Hour),
		NotAfter:              time.Now().Add(72 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}

func selfSigned(t *testing.T, name string, notBefore, notAfter time.Time) (tls.Certificate, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, der
}

func testLeaf(t *testing.T, ca *x509.Certificate, caKey *ecdsa.PrivateKey, name string, notBefore, notAfter time.Time) tls.Certificate {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: name},
		DNSNames:     []string{name},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der, ca.Raw}, PrivateKey: key}
}

func writePEM(t *testing.T, name string, pemBytes []byte) string {
	t.Helper()
	path := t.TempDir() + string(os.PathSeparator) + name
	if err := os.WriteFile(path, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func strconvItoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
