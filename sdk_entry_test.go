package main

import (
	"encoding/json"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSDKEntryPoints(t *testing.T) {
	info := sdk.ConnectorInfo{ServiceIdentifier: "test", InstanceID: "fixture"}
	s := sdk.NewServer(info, newHandler(info))
	for _, p := range []string{"/health", "/api/v1/form/config?form_type=SVCR", "/api/v1/form/config?form_type=CFG"} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatalf("%s: %d %s", p, w.Code, w.Body.String())
		}
		if p == "/health" && !strings.Contains(w.Body.String(), `"status":"ok"`) {
			t.Fatal(w.Body.String())
		}
		if strings.Contains(p, "SVCR") && !strings.Contains(w.Body.String(), "source_id") {
			t.Fatal("missing namespace control")
		}
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/device/command", strings.NewReader(`{}`)))
	if w.Code < 400 && !strings.Contains(w.Body.String(), "unsupported") {
		t.Fatal("read-only connector accepted command")
	}
}

func assertDiscoveryEntry(t *testing.T, config map[string]any, remote string) {
	t.Helper()
	info := sdk.ConnectorInfo{ServiceIdentifier: "test", InstanceID: "fixture"}
	s := sdk.NewServer(info, newHandler(info))
	q := url.Values{"voucher": {marshal(config)}, "page": {"1"}, "page_size": {"10"}}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/plugin/device/list?"+q.Encode(), nil))
	var out struct {
		Code int
		Data sdk.DeviceListResponse
	}
	if e := json.Unmarshal(w.Body.Bytes(), &out); e != nil || w.Code != 200 || out.Code != 200 || len(out.Data.List) == 0 {
		t.Fatalf("SDK device list failed: %d %s (%v)", w.Code, w.Body.String(), e)
	}
	for _, d := range out.Data.List {
		if d.ProtocolConfig == marshal(map[string]any{"remote_id": remote}) && d.DeviceNumber != "" {
			return
		}
	}
	t.Fatalf("remote ID %q missing from SDK response: %s", remote, w.Body.String())
}
