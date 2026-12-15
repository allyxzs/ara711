package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["status"] != "ok" || corpo["agente"] != float64(711) {
		t.Errorf("health inesperado: %v", corpo)
	}
}

func TestPaginaEstufa(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("página status %d", rec.Code)
	}
	for _, trecho := range []string{"Documentação Viva", "estufa", "prateleiras", "etiqueta", "/api/analisar", "Bancada de plantio"} {
		if !strings.Contains(rec.Body.String(), trecho) {
			t.Errorf("página sem o trecho %q", trecho)
		}
	}
}

func TestAPIDemo(t *testing.T) {
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("demo status %d", rec.Code)
	}
	var resp respostaAnalise
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Relatorio.Total != 15 || resp.Relatorio.Documentados != 10 {
		t.Errorf("demo via API inesperada: %+v", resp.Relatorio)
	}
	if !strings.Contains(resp.Markdown, "NovoPedido") {
		t.Error("markdown da demo sem NovoPedido")
	}
}

func TestAPIAnalisar(t *testing.T) {
	corpo := `{"nome":"ola.go","linguagem":"go","codigo":"package ola\n\n// Oi devolve um olá.\nfunc Oi() string { return \"olá\" }\n\nfunc tchau() string { return \"tchau\" }\n"}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar", strings.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("analisar status %d: %s", rec.Code, rec.Body.String())
	}
	var resp respostaAnalise
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Relatorio.Total != 2 || resp.Relatorio.Documentados != 1 || resp.Relatorio.Cobertura != 50 {
		t.Errorf("análise inesperada: %+v", resp.Relatorio)
	}
}

func TestAPIAnalisarErros(t *testing.T) {
	// GET não pode
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/analisar", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/analisar status %d, esperado 405", rec.Code)
	}
	// linguagem desconhecida
	rec = httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"linguagem":"rust","codigo":"fn main() {}"}`))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("linguagem rust status %d, esperado 400", rec.Code)
	}
	// código vazio
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/analisar",
		strings.NewReader(`{"linguagem":"go","codigo":"  "}`))
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("código vazio status %d, esperado 400", rec.Code)
	}
}
