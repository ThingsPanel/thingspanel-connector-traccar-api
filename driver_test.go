package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFixture(t *testing.T) {
	// Test uses an isolated TLS server. Production TLS never skips validation.
	now := time.Now().UTC().Format(time.RFC3339)
	mode := "valid"
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.Header.Get("Authorization") != "Bearer test" {
			t.Error("wrong auth")
			w.WriteHeader(401)
			return
		}
		switch r.URL.Path {
		case "/api/devices":
			fmt.Fprint(w, `[{"id":1,"name":"Tracker","positionId":7,"status":"online"},{"id":2,"name":"Disabled","disabled":true}]`)
		case "/api/positions":
			fmt.Fprintf(w, `[{"id":7,"deviceId":%d,"valid":true,"fixTime":%q,"latitude":12,"longitude":32,"speed":10,"altitude":2}]`, map[string]int{"valid": 1, "wrong": 2}[mode], now)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	rt := http.DefaultTransport
	http.DefaultTransport = srv.Client().Transport
	defer func() { http.DefaultTransport = rt }()
	cfg := map[string]any{"base_url": srv.URL, "token": "test", "source_id": "fleet"}
	assertDiscoveryEntry(t, cfg, "1")
	d, e := Discover(context.Background(), cfg)
	if e != nil || len(d) != 1 || d[0].ID != "1" {
		t.Fatalf("%v %v", d, e)
	}
	m, e := Collect(context.Background(), cfg)
	if e != nil || m["1"]["latitude"] != float64(12) || m["1"]["position_valid"] != true || m["1"]["speed_kmh"].(float64) < 18.51 {
		t.Fatalf("%v %v", m, e)
	}
	mode = "wrong"
	m, e = Collect(context.Background(), cfg)
	if e != nil || m["1"]["position_valid"] != false {
		t.Fatalf("cross-device fix: %v %v", m, e)
	}
	if _, ok := m["1"]["latitude"]; ok {
		t.Fatal("cross-device position published")
	}
	cfg["base_url"] = "http://localhost"
	if _, e := Collect(context.Background(), cfg); e == nil {
		t.Fatal("unencrypted bearer allowed")
	}
}
