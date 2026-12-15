package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func pedir(t *testing.T, metodo, rota, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if corpo == "" {
		req = httptest.NewRequest(metodo, rota, nil)
	} else {
		req = httptest.NewRequest(metodo, rota, strings.NewReader(corpo))
	}
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	rec := pedir(t, "GET", "/api/health", "")
	if rec.Code != 200 {
		t.Fatalf("health = %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara688" || corpo["porta"] != float64(6880) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestPagina(t *testing.T) {
	rec := pedir(t, "GET", "/", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "estação meteorológica") {
		t.Fatalf("página = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "https://") {
		t.Fatal("página não devia referenciar rede externa")
	}
}

func TestApiDemoEAvaliar(t *testing.T) {
	rec := pedir(t, "GET", "/api/demo", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "guarda-chuva") {
		t.Fatalf("demo = %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "POST", "/api/avaliar", string(exemploJSON))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "\"disparadas\"") {
		t.Fatalf("avaliar = %d %s", rec.Code, rec.Body.String())
	}
	rec = pedir(t, "POST", "/api/simular", string(exemploJSON))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "momentos") {
		t.Fatalf("simular = %d %s", rec.Code, rec.Body.String())
	}
}

func TestApiErros(t *testing.T) {
	if rec := pedir(t, "POST", "/api/avaliar", "{quebrado"); rec.Code != 400 {
		t.Fatalf("JSON quebrado = %d, esperava 400", rec.Code)
	}
	if rec := pedir(t, "GET", "/api/avaliar", ""); rec.Code != 405 {
		t.Fatalf("GET em avaliar = %d, esperava 405", rec.Code)
	}
	if rec := pedir(t, "GET", "/nada", ""); rec.Code != 404 {
		t.Fatalf("rota desconhecida = %d, esperava 404", rec.Code)
	}
}
