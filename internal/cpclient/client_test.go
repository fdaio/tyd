package cpclient

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResponseBodyIsBounded(t *testing.T) {
	big := strings.Repeat(" ", maxResponseBody) + `{"daemon_id":"d1"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(big))
	}))
	defer srv.Close()
	if _, err := New(srv.URL).GetEndpointFull("d1"); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Fatalf("oversized response error = %v, want a size limit error", err)
	}
}

func TestResponseUnderLimitWorks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"daemon_id":"d1","addr":"127.0.0.1:1"}`))
	}))
	defer srv.Close()
	ep, err := New(srv.URL).GetEndpointFull("d1")
	if err != nil {
		t.Fatal(err)
	}
	if ep.DaemonID != "d1" {
		t.Fatalf("daemon_id = %q", ep.DaemonID)
	}
}
