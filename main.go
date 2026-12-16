package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const Versao = "ara214 1.0.0"

func uso() {
	fmt.Printf(`ARA 214 · Eventos Comunitários — encontros presenciais e online bem organizados

Uso:
  ara214 demo                  agenda de demonstração (offline, fictícia)
  ara214 planejar <agenda.json> analisa eventos do arquivo
  ara214 grafico [saida.svg]   gera o gráfico de ocupação (padrão: assets/grafico.svg)
  ara214 serve                 sobe a UI em 127.0.0.1:%d
  ara214 --version             versão
`, Porta)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "demo":
		fmt.Print(RelatorioTexto(Demo()))
	case "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara214 planejar <agenda.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "não li o arquivo:", err)
			os.Exit(1)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		rel, err := Analisar(e)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(RelatorioTexto(rel))
	case "grafico":
		saida := "assets/grafico.svg"
		if len(args) > 1 {
			saida = args[1]
		}
		svg := GraficoSVG(Demo())
		if saida == "-" {
			fmt.Print(svg)
			return
		}
		if err := os.WriteFile(saida, []byte(svg), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "não escrevi o gráfico:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", saida)
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, "servidor:", err)
			os.Exit(1)
		}
	case "--version", "-V":
		fmt.Println(Versao)
	default:
		uso()
	}
}
