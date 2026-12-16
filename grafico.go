package main

import "fmt"

// GraficoSVG: barras de ocupação por evento, determinístico byte a byte.
func GraficoSVG(r Relatorio) string {
	cores := map[string]string{
		"aberto": "#a78bfa", "quase-cheio": "#f59e0b",
		"lotado": "#34d399", "excedido": "#fb7185",
	}
	barras := ""
	for i, ev := range r.Eventos {
		y := 120 + i*52
		largura := ev.OcupacaoPct * 4
		if largura > 440 {
			largura = 440
		}
		barras += fmt.Sprintf(
			`<text x="40" y="%d" fill="#ede9fe" font-size="16">%s %s</text>`+
				`<rect x="200" y="%d" width="440" height="22" rx="11" fill="#ffffff14"/>`+
				`<rect x="200" y="%d" width="%d" height="22" rx="11" fill="%s"/>`+
				`<text x="656" y="%d" fill="#c4b5fd" font-size="16" font-weight="bold">%d%%</text>`,
			y+17, ev.Dia, ev.Hora, y, y, largura, cores[ev.Status], y+17, ev.OcupacaoPct)
	}
	altura := 150 + len(r.Eventos)*52
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d">`+
		`<rect width="760" height="%d" rx="24" fill="#150a2e"/>`+
		`<text x="40" y="52" fill="#f5f3ff" font-size="26" font-weight="bold" font-family="sans-serif">ARA 214 · Eventos Comunitários</text>`+
		`<text x="40" y="82" fill="#c4b5fd" font-size="16" font-family="sans-serif">ocupação por evento (demo) · %d confirmados no total</text>`+
		`<g font-family="sans-serif">%s</g></svg>`+"\n",
		altura, altura, altura, r.TotalConfirmados, barras)
}
