package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPlan(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara1148" || h["porta"] != float64(11480) {
		t.Fatalf("health=%v", h)
	}
	resp, err = http.Post(srv.URL+"/api/plan", "application/json",
		strings.NewReader(`{"minutesPerDay":8,"owned":["floss"]}`))
	if err != nil {
		t.Fatal(err)
	}
	var p Plan
	_ = json.NewDecoder(resp.Body).Decode(&p)
	if len(p.KitMissing) != 5 {
		t.Fatalf("missing=%v", p.KitMissing)
	}
}
