package main

func DemoEntrada() Entrada {
	return Entrada{
		Comunidade: "Associação do Bairro Girassol (fictícia)",
		Referencia: "2026-12-16",
		Eventos: []EventoEntrada{
			{ID: "E1", Titulo: "Mutirão da horta comunitária", Formato: "presencial",
				Quando: "2026-12-19T08:00", DuracaoMin: 180, Capacidade: 40, Confirmados: 34,
				ListaEspera: 0, Local: "Terreno da esquina das Flores (fictício)"},
			{ID: "E2", Titulo: "Clube de leitura — capítulo final", Formato: "online",
				Quando: "2026-12-19T19:30", DuracaoMin: 90, Capacidade: 25, Confirmados: 25,
				ListaEspera: 6, Local: "sala virtual da associação (link enviado aos confirmados)"},
			{ID: "E3", Titulo: "Feira de trocas de fim de ano", Formato: "presencial",
				Quando: "2026-12-20T10:00", DuracaoMin: 240, Capacidade: 120, Confirmados: 87,
				ListaEspera: 0, Local: "Praça central do bairro (fictícia)"},
			{ID: "E4", Titulo: "Oficina de compostagem", Formato: "hibrido",
				Quando: "2026-12-20T11:00", DuracaoMin: 120, Capacidade: 30, Confirmados: 18,
				ListaEspera: 0, Local: "Galpão da associação + transmissão"},
			{ID: "E5", Titulo: "Assembleia de planejamento 2027", Formato: "hibrido",
				Quando: "2026-12-22T19:00", DuracaoMin: 120, Capacidade: 60, Confirmados: 63,
				ListaEspera: 4, Local: ""},
			{ID: "E6", Titulo: "Sarau de poesia aberta", Formato: "presencial",
				Quando: "2026-12-23T20:00", DuracaoMin: 120, Capacidade: 50, Confirmados: 21,
				ListaEspera: 2, Local: "Biblioteca comunitária (fictícia)"},
		},
	}
}

func Demo() Relatorio {
	r, err := Analisar(DemoEntrada())
	if err != nil {
		panic(err)
	}
	return r
}
