package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidor(t *testing.T) {
	mux := novoMux()
	pegar := func(rota string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, rota, nil))
		return rec
	}
	if rec := pegar("/api/health"); !strings.Contains(rec.Body.String(), `"porta":2140`) {
		t.Fatalf("health: %s", rec.Body.String())
	}
	if rec := pegar("/"); !strings.Contains(rec.Body.String(), "Eventos") || !strings.Contains(rec.Body.String(), "Agenda em blocos") {
		t.Fatal("página sem agenda")
	}
	var rel Relatorio
	if err := json.Unmarshal(pegar("/api/demo").Body.Bytes(), &rel); err != nil || rel.TotalConfirmados != 248 {
		t.Fatalf("demo api: %v %+v", err, rel)
	}
	corpo := `{"comunidade":"Teste","referencia":"2026-12-16","eventos":[{"id":"A","titulo":"Roda de conversa","formato":"online","quando":"2026-12-17T19:00","duracao_min":60,"capacidade":10,"confirmados":3,"local":"sala?token=segredo1"}]}`
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/planejar", strings.NewReader(corpo)))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "segredo1") {
		t.Fatalf("POST planejar: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/planejar", strings.NewReader("{quebrado")))
	if rec.Code != 400 {
		t.Fatalf("POST inválido deveria dar 400, deu %d", rec.Code)
	}
}
