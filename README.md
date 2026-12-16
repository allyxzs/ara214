<p align="center"><img src="assets/demo.gif" alt="ARA 214 em ação: agenda em blocos com barras de lotação" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo ARA 214" width="120"></p>

# ARA 214 · Eventos Comunitários

**Encontros presenciais e online bem organizados — agenda, lotação e conflitos num só olhar.**

O ARA 214 planeja a agenda de uma comunidade: ordena os encontros pelo relógio,
calcula a ocupação de cada um (aberto, quase-cheio, lotado, excedido), aponta
conflitos de horário e gera alertas de prontidão (sem local, sem link, lista de
espera com vaga aberta). Roda 100% local, em Go só com a biblioteca padrão,
sem rede externa e sem telemetria. Token em link de reunião é mascarado (`••••`).

## O que faz

- **Agenda ordenada** com próximo encontro a partir da data de referência que você informar.
- **Lotação por evento** — confirmados/capacidade, percentual e status com sugestão prática.
- **Conflitos de horário** — sobreposições detectadas par a par, nomeando os dois eventos.
- **Checklist de prontidão** — local/link faltando, excedente de confirmados, espera promovível.
- **UI própria** — roxo de vidro (glass), agenda do dia em blocos com barra de lotação,
  total de confirmados em número grande e pílulas para filtrar presencial/online/híbrido.

<p align="center"><img src="assets/print.png" alt="Interface do ARA 214: confirmados em número grande e agenda em blocos" width="820"></p>

## Demo (saída real, determinística e offline)

```text
$ ./bin/ara214 demo
📅 Eventos Comunitários — Associação do Bairro Girassol (fictícia) (referência 2026-12-16)
6 evento(s) · 248 confirmado(s) no total · 12 na lista de espera
Próximo: Mutirão da horta comunitária · 19/12 às 08:00 (presencial)

Agenda:

19/12 08:00 · Mutirão da horta comunitária [presencial] — 34/40 confirmados (85%) · quase-cheio
    onde: Terreno da esquina das Flores (fictício) · duração 180 min
    ⚠ quase cheio: considere fechar inscrições ou preparar cadeiras extras

19/12 19:30 · Clube de leitura — capítulo final [online] — 25/25 confirmados (100%) · lotado
    onde: sala virtual da associação (link enviado aos confirmados) · duração 90 min
    ⚠ lotado: mantenha a lista de espera aberta e avise quem desistir

20/12 10:00 · Feira de trocas de fim de ano [presencial] — 87/120 confirmados (72%) · aberto
    onde: Praça central do bairro (fictícia) · duração 240 min

20/12 11:00 · Oficina de compostagem [hibrido] — 18/30 confirmados (60%) · aberto
    onde: Galpão da associação + transmissão · duração 120 min

22/12 19:00 · Assembleia de planejamento 2027 [hibrido] — 63/60 confirmados (105%) · excedido
    ⚠ confirmados (63) acima da capacidade (60): amplie o espaço ou mova 3 pessoa(s) para a lista de espera
    ⚠ sem local definido para evento presencial/híbrido

23/12 20:00 · Sarau de poesia aberta [presencial] — 21/50 confirmados (42%) · aberto
    onde: Biblioteca comunitária (fictícia) · duração 120 min
    ⚠ 2 pessoa(s) na espera com vagas abertas: promova para confirmados

Conflitos de horário:
  ⚠ Feira de trocas de fim de ano (20/12 10:00) sobrepõe Oficina de compostagem (20/12 11:00) — a comunidade terá de escolher```

<p align="center"><img src="assets/grafico.svg" alt="Ocupação por evento" width="640"></p>

## Como rodar

Pré-requisito: Go 1.22+ (nenhuma dependência é baixada).

```bash
./bin/ara214 demo                       # agenda de demonstração fictícia
./bin/ara214 planejar exemplo/agenda.json
./bin/ara214 grafico assets/grafico.svg # ocupação por evento (determinístico)
./bin/ara214 serve                      # UI em http://127.0.0.1:2140
make check                              # vet + testes + gráfico com diff + demo + exemplo
```

Formato de entrada: JSON com `comunidade`, `referencia` (`2026-12-16`) e `eventos`
(`id`, `titulo`, `formato` presencial/online/hibrido, `quando` `2026-12-20T19:00`,
`duracao_min`, `capacidade`, `confirmados`, `lista_espera`, `local`).
Veja `exemplo/agenda.json`.

## API local (só 127.0.0.1:2140)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara214","porta":2140}` |
| `GET /api/demo` | agenda da demo em JSON |
| `POST /api/planejar` | corpo = JSON da agenda; devolve eventos, totais e conflitos |

## Testes

```bash
go test ./...   # totais/ordem, status de lotação, conflitos, alertas,
                # mascaramento, erros, determinismo e servidor
```

## Privacidade

Tudo roda na sua máquina: servidor só em `127.0.0.1`, sem CDN, sem telemetria.
Nomes e lugares da demo são fictícios.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
