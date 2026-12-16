package main

// Núcleo dos Eventos Comunitários: agenda, lotação, conflitos de
// horário e checklist de prontidão — tudo local e determinístico.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

type EventoEntrada struct {
	ID          string `json:"id"`
	Titulo      string `json:"titulo"`
	Formato     string `json:"formato"` // presencial | online | hibrido
	Quando      string `json:"quando"`  // 2026-12-20T19:00
	DuracaoMin  int    `json:"duracao_min"`
	Capacidade  int    `json:"capacidade"`
	Confirmados int    `json:"confirmados"`
	ListaEspera int    `json:"lista_espera"`
	Local       string `json:"local"`
}

type Entrada struct {
	Comunidade string          `json:"comunidade"`
	Referencia string          `json:"referencia"` // data de referência 2026-12-16
	Eventos    []EventoEntrada `json:"eventos"`
}

type Evento struct {
	ID          string   `json:"id"`
	Titulo      string   `json:"titulo"`
	Formato     string   `json:"formato"`
	Quando      string   `json:"quando"`
	Dia         string   `json:"dia"`
	Hora        string   `json:"hora"`
	DuracaoMin  int      `json:"duracao_min"`
	Capacidade  int      `json:"capacidade"`
	Confirmados int      `json:"confirmados"`
	ListaEspera int      `json:"lista_espera"`
	OcupacaoPct int      `json:"ocupacao_pct"`
	Status      string   `json:"status"` // aberto | quase-cheio | lotado | excedido
	Local       string   `json:"local"`
	Alertas     []string `json:"alertas"`
	inicio      time.Time
	fim         time.Time
}

type Relatorio struct {
	Comunidade       string   `json:"comunidade"`
	Referencia       string   `json:"referencia"`
	TotalEventos     int      `json:"total_eventos"`
	TotalConfirmados int      `json:"total_confirmados"`
	TotalEspera      int      `json:"total_lista_espera"`
	Proximo          string   `json:"proximo_evento"`
	Conflitos        []string `json:"conflitos"`
	Eventos          []Evento `json:"eventos"`
}

var reSegredo = regexp.MustCompile(`(?i)(token|senha|secret|api_key|chave)=[^\s&]+`)

// Mascarar esconde segredos em links/locais (ex.: link de reunião com token).
func Mascarar(s string) string {
	return reSegredo.ReplaceAllString(s, "$1=••••")
}

func Analisar(e Entrada) (Relatorio, error) {
	if len(e.Eventos) == 0 {
		return Relatorio{}, fmt.Errorf("informe ao menos um evento")
	}
	ref := e.Referencia
	if ref == "" {
		ref = "2026-12-16"
	}
	r := Relatorio{Comunidade: e.Comunidade, Referencia: ref, Conflitos: []string{}}
	if r.Comunidade == "" {
		r.Comunidade = "comunidade sem nome"
	}
	for _, ev := range e.Eventos {
		inicio, err := time.Parse("2006-01-02T15:04", ev.Quando)
		if err != nil {
			return Relatorio{}, fmt.Errorf("evento %s: 'quando' inválido %q (use 2026-12-20T19:00)", ev.ID, ev.Quando)
		}
		if ev.Formato != "presencial" && ev.Formato != "online" && ev.Formato != "hibrido" {
			return Relatorio{}, fmt.Errorf("evento %s: formato %q inválido (presencial, online ou hibrido)", ev.ID, ev.Formato)
		}
		dur := ev.DuracaoMin
		if dur <= 0 {
			dur = 60
		}
		out := Evento{
			ID: ev.ID, Titulo: ev.Titulo, Formato: ev.Formato, Quando: ev.Quando,
			Dia: inicio.Format("02/01"), Hora: inicio.Format("15:04"), DuracaoMin: dur,
			Capacidade: ev.Capacidade, Confirmados: ev.Confirmados,
			ListaEspera: ev.ListaEspera, Local: Mascarar(ev.Local), Alertas: []string{},
			inicio: inicio, fim: inicio.Add(time.Duration(dur) * time.Minute),
		}
		if ev.Capacidade > 0 {
			out.OcupacaoPct = ev.Confirmados * 100 / ev.Capacidade
		}
		switch {
		case ev.Capacidade > 0 && ev.Confirmados > ev.Capacidade:
			out.Status = "excedido"
			out.Alertas = append(out.Alertas, fmt.Sprintf("confirmados (%d) acima da capacidade (%d): amplie o espaço ou mova %d pessoa(s) para a lista de espera",
				ev.Confirmados, ev.Capacidade, ev.Confirmados-ev.Capacidade))
		case ev.Capacidade > 0 && ev.Confirmados == ev.Capacidade:
			out.Status = "lotado"
			out.Alertas = append(out.Alertas, "lotado: mantenha a lista de espera aberta e avise quem desistir")
		case out.OcupacaoPct >= 80:
			out.Status = "quase-cheio"
			out.Alertas = append(out.Alertas, "quase cheio: considere fechar inscrições ou preparar cadeiras extras")
		default:
			out.Status = "aberto"
		}
		if ev.Local == "" && ev.Formato != "online" {
			out.Alertas = append(out.Alertas, "sem local definido para evento presencial/híbrido")
		}
		if ev.Local == "" && ev.Formato == "online" {
			out.Alertas = append(out.Alertas, "sem link de reunião definido para evento online")
		}
		if ev.ListaEspera > 0 && out.Status == "aberto" {
			out.Alertas = append(out.Alertas, fmt.Sprintf("%d pessoa(s) na espera com vagas abertas: promova para confirmados", ev.ListaEspera))
		}
		r.Eventos = append(r.Eventos, out)
		r.TotalConfirmados += ev.Confirmados
		r.TotalEspera += ev.ListaEspera
	}
	sort.Slice(r.Eventos, func(i, j int) bool {
		if r.Eventos[i].inicio.Equal(r.Eventos[j].inicio) {
			return r.Eventos[i].ID < r.Eventos[j].ID
		}
		return r.Eventos[i].inicio.Before(r.Eventos[j].inicio)
	})
	r.TotalEventos = len(r.Eventos)
	refData, _ := time.Parse("2006-01-02", ref)
	for _, ev := range r.Eventos {
		if !ev.inicio.Before(refData) {
			r.Proximo = fmt.Sprintf("%s · %s às %s (%s)", ev.Titulo, ev.Dia, ev.Hora, ev.Formato)
			break
		}
	}
	if r.Proximo == "" {
		r.Proximo = "nenhum evento futuro na agenda"
	}
	for i := 0; i < len(r.Eventos); i++ {
		for j := i + 1; j < len(r.Eventos); j++ {
			a, b := r.Eventos[i], r.Eventos[j]
			if a.inicio.Before(b.fim) && b.inicio.Before(a.fim) {
				r.Conflitos = append(r.Conflitos,
					fmt.Sprintf("%s (%s %s) sobrepõe %s (%s %s) — a comunidade terá de escolher",
						a.Titulo, a.Dia, a.Hora, b.Titulo, b.Dia, b.Hora))
			}
		}
	}
	return r, nil
}

func RelatorioTexto(r Relatorio) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📅 Eventos Comunitários — %s (referência %s)\n", r.Comunidade, r.Referencia)
	fmt.Fprintf(&b, "%d evento(s) · %d confirmado(s) no total · %d na lista de espera\n", r.TotalEventos, r.TotalConfirmados, r.TotalEspera)
	fmt.Fprintf(&b, "Próximo: %s\n\nAgenda:\n", r.Proximo)
	for _, ev := range r.Eventos {
		fmt.Fprintf(&b, "\n%s %s · %s [%s] — %d/%d confirmados (%d%%) · %s\n",
			ev.Dia, ev.Hora, ev.Titulo, ev.Formato, ev.Confirmados, ev.Capacidade, ev.OcupacaoPct, ev.Status)
		if ev.Local != "" {
			fmt.Fprintf(&b, "    onde: %s · duração %d min\n", ev.Local, ev.DuracaoMin)
		}
		for _, a := range ev.Alertas {
			fmt.Fprintf(&b, "    ⚠ %s\n", a)
		}
	}
	if len(r.Conflitos) > 0 {
		b.WriteString("\nConflitos de horário:\n")
		for _, c := range r.Conflitos {
			fmt.Fprintf(&b, "  ⚠ %s\n", c)
		}
	} else {
		b.WriteString("\nSem conflitos de horário. 🎉\n")
	}
	return b.String()
}
