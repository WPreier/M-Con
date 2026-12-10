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
// Package smtp delivers mail to an SMTP server.
package smtp

import (
	"bufio"
	"context"
	"crypto/tls"
	"crypto/x509"
	"bytes"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"mcon/internal/message"
	"mcon/internal/provider"
)

// Client is an SMTP delivery adapter.
type Client struct {
	Host                  string
	Port                  int
	TLSMode               string
	InsecureSkipVerify    bool // Deprecated: rejected by Send.
	AllowExpired          bool // Verify chain and name; ignore an already expired certificate.
	ServerName            string
	CABundle              string
	Username              string
	Password              string
	HELO                  string
	Timeout               time.Duration
}

func (c *Client) serverName() string {
	if c.ServerName != "" {
		return c.ServerName
	}
	return c.Host
}

func (c *Client) tlsConfig() (*tls.Config, error) {
	name := c.serverName()
	cfg := &tls.Config{
		ServerName: name,
		MinVersion: tls.VersionTLS12,
	}
	var roots *x509.CertPool
	var pinned [][]byte
	if c.CABundle != "" {
		pemBytes, err := os.ReadFile(c.CABundle)
		roots = x509.NewCertPool()
		if err != nil || !roots.AppendCertsFromPEM(pemBytes) {
			return nil, provider.Permanent("smtp", "invalid private CA bundle", 0)
		}
		cfg.RootCAs = roots
		pinned = pemCertificates(pemBytes)
	}
	if c.AllowExpired {
		// The standard verifier rejects expiry before any callback runs.
		// Skip it, then verify the chain and the server name ourselves.
		cfg.InsecureSkipVerify = true
		cfg.VerifyPeerCertificate = func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			return verifyPeerAllowingExpired(rawCerts, name, roots, pinned)
		}
	}
	return cfg, nil
}

func pemCertificates(pemBytes []byte) [][]byte {
	var out [][]byte
	for len(pemBytes) > 0 {
		var block *pem.Block
		block, pemBytes = pem.Decode(pemBytes)
		if block == nil {
			break
		}
		if block.Type == "CERTIFICATE" {
			out = append(out, block.Bytes)
		}
	}
	return out
}

// verifyPeerAllowingExpired checks the peer chain and hostname. If the chain
// is only invalid because the leaf has expired, it is checked again at the
// last second the leaf was valid. A certificate that is present byte-for-byte
// in the CA bundle is trusted as well, including after expiry, when its name
// matches. A certificate that is not yet valid still fails.
func verifyPeerAllowingExpired(rawCerts [][]byte, host string, roots *x509.CertPool, pinned [][]byte) error {
	if len(rawCerts) == 0 {
		return errors.New("smtp: no peer certificate")
	}
	certs := make([]*x509.Certificate, 0, len(rawCerts))
	for _, asn1Data := range rawCerts {
		cert, err := x509.ParseCertificate(asn1Data)
		if err != nil {
			return err
		}
		certs = append(certs, cert)
	}
	leaf := certs[0]
	intermediates := x509.NewCertPool()
	for _, cert := range certs[1:] {
		intermediates.AddCert(cert)
	}
	opts := x509.VerifyOptions{
		Roots:         roots,
		Intermediates: intermediates,
		DNSName:       host,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	now := time.Now()
	opts.CurrentTime = now
	_, err := leaf.Verify(opts)
	if err == nil {
		return nil
	}
	if now.Before(leaf.NotBefore) {
		return err
	}
	if now.After(leaf.NotAfter) && certificateExpired(err) {
		when := leaf.NotAfter.Add(-time.Second)
		if !when.After(leaf.NotBefore) {
			when = leaf.NotBefore
		}
		opts.CurrentTime = when
		if _, err2 := leaf.Verify(opts); err2 == nil {
			return nil
		}
	}
	if pinnedLeaf(leaf.Raw, pinned) && peerNameOK(leaf, host) {
		return nil
	}
	return err
}

func pinnedLeaf(raw []byte, pinned [][]byte) bool {
	for _, der := range pinned {
		if bytes.Equal(raw, der) {
			return true
		}
	}
	return false
}

func peerNameOK(cert *x509.Certificate, name string) bool {
	if err := cert.VerifyHostname(name); err == nil {
		return true
	}
	return len(cert.DNSNames) == 0 && len(cert.IPAddresses) == 0 && strings.EqualFold(cert.Subject.CommonName, name)
}

func certificateExpired(err error) bool {
	var invalid x509.CertificateInvalidError
	return errors.As(err, &invalid) && invalid.Reason == x509.Expired
}

// Send submits the archived RFC822 bytes.
func (c *Client) Send(ctx context.Context, msg message.Outbound) (provider.Result, error) {
	if c.InsecureSkipVerify {
		return provider.Result{}, provider.Permanent("smtp", "certificate verification cannot be disabled", 0)
	}
	cfg, cfgErr := c.tlsConfig()
	if cfgErr != nil {
		return provider.Result{}, cfgErr
	}
	if c.TLSMode != "none" && c.TLSMode != "tls" && c.TLSMode != "starttls" {
		return provider.Result{}, provider.Permanent("smtp", "invalid TLS mode", 0)
	}
	if c.TLSMode == "none" && !loopback(c.Host) {
		return provider.Result{}, provider.Permanent("smtp", "plaintext SMTP is only allowed to a loopback host", 0)
	}
	if len(msg.Raw) == 0 {
		return provider.Result{}, provider.Permanent("smtp", "missing rfc822 body", 0)
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	addr := net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	d := &net.Dialer{}
	var conn net.Conn
	var err error
	if c.TLSMode == "tls" {
		conn, err = tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, cfg)
	} else {
		conn, err = d.DialContext(dialCtx, "tcp", addr)
	}
	if err != nil {
		return provider.Result{}, provider.Transient("smtp", err.Error(), 0)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	if code, line, err := readReply(r); err != nil || code >= 400 {
		return provider.Result{}, classify("smtp", code, line, err)
	}
	helo := c.HELO
	if helo == "" {
		helo = "mcon.local"
	}
	if err := cmd(w, r, "EHLO "+helo); err != nil {
		return provider.Result{}, err
	}
	if c.TLSMode == "starttls" {
		if err := cmd(w, r, "STARTTLS"); err != nil {
			return provider.Result{}, err
		}
		tlsConn := tls.Client(conn, cfg)
		if err := tlsConn.Handshake(); err != nil {
			return provider.Result{}, provider.Transient("smtp", err.Error(), 0)
		}
		_ = tlsConn.SetDeadline(time.Now().Add(timeout))
		conn = tlsConn
		r = bufio.NewReader(conn)
		w = bufio.NewWriter(conn)
		if err := cmd(w, r, "EHLO "+helo); err != nil {
			return provider.Result{}, err
		}
	}
	if c.Username != "" {
		plain := base64.StdEncoding.EncodeToString([]byte("\x00" + c.Username + "\x00" + c.Password))
		if err := cmd(w, r, "AUTH PLAIN "+plain); err != nil {
			return provider.Result{}, err
		}
	}
	if err := cmd(w, r, "MAIL FROM:<"+msg.From+">"); err != nil {
		return provider.Result{}, err
	}
	rcpts := append(append(append([]string{}, msg.To...), msg.Cc...), msg.Bcc...)
	for _, rcpt := range rcpts {
		if err := cmd(w, r, "RCPT TO:<"+rcpt+">"); err != nil {
			return provider.Result{}, err
		}
	}
	if err := writeData(w, r, msg.Raw); err != nil {
		return provider.Result{}, err
	}
	_ = cmd(w, r, "QUIT")
	return provider.Result{ProviderMessageID: msg.MessageID}, nil
}

func cmd(w *bufio.Writer, r *bufio.Reader, line string) error {
	if _, err := w.WriteString(line + "\r\n"); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	if err := w.Flush(); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	code, text, err := readReply(r)
	if err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	return classifyCode(code, text)
}

func writeData(w *bufio.Writer, r *bufio.Reader, raw []byte) error {
	if _, err := w.WriteString("DATA\r\n"); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	if err := w.Flush(); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	code, text, err := readReply(r)
	if err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	if err := classifyCode(code, text); err != nil {
		return err
	}
	if len(raw) < 2 || raw[len(raw)-2] != '\r' || raw[len(raw)-1] != '\n' {
		raw = append(append([]byte{}, raw...), '\r', '\n')
	}
	lines := strings.Split(string(raw), "\r\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		if strings.HasPrefix(line, ".") {
			line = "." + line
		}
		if _, err := w.WriteString(line + "\r\n"); err != nil {
			return provider.Transient("smtp", err.Error(), 0)
		}
	}
	if _, err := w.WriteString(".\r\n"); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	if err := w.Flush(); err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	code, text, err = readReply(r)
	if err != nil {
		return provider.Transient("smtp", err.Error(), 0)
	}
	return classifyCode(code, text)
}

func readReply(r *bufio.Reader) (int, string, error) {
	var code int
	var last string
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return 0, "", err
		}
		line = strings.TrimRight(line, "\r\n")
		if len(line) < 3 {
			return 0, line, fmt.Errorf("short smtp reply %q", line)
		}
		n, err := strconv.Atoi(line[:3])
		if err != nil {
			return 0, line, err
		}
		code = n
		last = line
		if len(line) == 3 || line[3] == ' ' {
			return code, last, nil
		}
	}
}

func classifyCode(code int, text string) error {
	if code >= 200 && code < 400 {
		return nil
	}
	return classify("smtp", code, text, nil)
}

func classify(name string, code int, text string, err error) error {
	if err != nil && code == 0 {
		return provider.Transient(name, err.Error(), 0)
	}
	if code >= 500 {
		return provider.Permanent(name, text, code)
	}
	return provider.Transient(name, text, code)
}

func loopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
