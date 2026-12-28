package client

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// hub is a stand-in Scutum API over TLS that, like Scutum, only accepts an
// API key in X-API-Key (a Bearer token must be a session JWT).
func hub(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "k1" || r.Header.Get("Authorization") != "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{"id":"n1","name":"edge","type":"remote","address":"10.0.0.2:8080","public_key":"pk="}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func caFile(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "ca.crt")
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	if err := os.WriteFile(p, pemBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSendsAPIKeyHeader(t *testing.T) {
	srv := hub(t)
	c, err := New(srv.URL, "k1", TLSOptions{CAFile: caFile(t, srv)})
	if err != nil {
		t.Fatal(err)
	}
	n, err := c.GetNode(context.Background(), "n1")
	if err != nil || n.Name != "edge" {
		t.Fatalf("GetNode = %+v, %v", n, err)
	}
}

func TestTLSVerification(t *testing.T) {
	srv := hub(t)
	// The hub's self-signed certificate isn't trusted by default.
	c, _ := New(srv.URL, "k1", TLSOptions{})
	if _, err := c.GetNode(context.Background(), "n1"); err == nil {
		t.Error("connected to a self-signed hub without trusting its certificate")
	}
	c, _ = New(srv.URL, "k1", TLSOptions{Insecure: true})
	if _, err := c.GetNode(context.Background(), "n1"); err != nil {
		t.Errorf("insecure: %v", err)
	}
	if _, err := New(srv.URL, "k1", TLSOptions{CAFile: filepath.Join(t.TempDir(), "missing.crt")}); err == nil {
		t.Error("missing CA file accepted")
	}
}

func TestReportsAPIErrors(t *testing.T) {
	srv := hub(t)
	c, _ := New(srv.URL, "wrong", TLSOptions{Insecure: true})
	if _, err := c.GetNode(context.Background(), "n1"); err == nil {
		t.Error("401 not reported as an error")
	}
}
