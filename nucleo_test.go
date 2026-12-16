package main

import (
	"strings"
	"testing"
)

func TestDemoTotaisEOrdem(t *testing.T) {
	r := Demo()
	if r.TotalEventos != 6 || r.TotalConfirmados != 248 || r.TotalEspera != 12 {
		t.Fatalf("totais inesperados: %+v", r)
	}
	if r.Eventos[0].ID != "E1" || r.Eventos[5].ID != "E6" {
		t.Fatalf("agenda fora de ordem: %s..%s", r.Eventos[0].ID, r.Eventos[5].ID)
	}
	if !strings.Contains(r.Proximo, "Mutirão") {
		t.Fatalf("próximo evento errado: %s", r.Proximo)
	}
}

func TestStatusLotacao(t *testing.T) {
	r := Demo()
	porID := map[string]Evento{}
	for _, e := range r.Eventos {
		porID[e.ID] = e
	}
	if porID["E1"].Status != "quase-cheio" || porID["E1"].OcupacaoPct != 85 {
		t.Fatalf("E1: %+v", porID["E1"])
	}
	if porID["E2"].Status != "lotado" || porID["E5"].Status != "excedido" || porID["E6"].Status != "aberto" {
		t.Fatalf("status: E2=%s E5=%s E6=%s", porID["E2"].Status, porID["E5"].Status, porID["E6"].Status)
	}
}

func TestConflitoEAlertas(t *testing.T) {
	r := Demo()
	if len(r.Conflitos) != 1 || !strings.Contains(r.Conflitos[0], "Feira") {
		t.Fatalf("conflitos: %v", r.Conflitos)
	}
	texto := RelatorioTexto(r)
	for _, trecho := range []string{"acima da capacidade", "sem local definido", "promova para confirmados"} {
		if !strings.Contains(texto, trecho) {
			t.Fatalf("alerta ausente %q em:\n%s", trecho, texto)
		}
	}
}

func TestMascararToken(t *testing.T) {
	if got := Mascarar("https://sala.exemplo/j?token=abc123&x=1"); strings.Contains(got, "abc123") {
		t.Fatalf("token vazou: %s", got)
	}
}

func TestErrosEDeterminismo(t *testing.T) {
	if _, err := Analisar(Entrada{}); err == nil {
		t.Fatal("sem eventos deveria falhar")
	}
	ruim := Entrada{Eventos: []EventoEntrada{{ID: "X", Formato: "telepatia", Quando: "2026-12-20T10:00"}}}
	if _, err := Analisar(ruim); err == nil || !strings.Contains(err.Error(), "formato") {
		t.Fatalf("formato inválido: %v", err)
	}
	ruim.Eventos[0].Formato = "online"
	ruim.Eventos[0].Quando = "amanhã"
	if _, err := Analisar(ruim); err == nil {
		t.Fatal("quando inválido deveria falhar")
	}
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) || RelatorioTexto(Demo()) != RelatorioTexto(Demo()) {
		t.Fatal("demo/gráfico não determinísticos")
	}
}
