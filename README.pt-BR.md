<p align="center"><img src="assets/demo.gif" alt="ARA 2032 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2032 logo" width="120"></p>

# ARA 2032 — Caderno de Autonomia da Casa Inteligente

**Regras, sensores e modos de falha — o que continua funcionando quando um sensor silencia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2032/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 2032 audita um caderno de casa inteligente: cobertura de sensores e regras, regras conflitantes no mesmo alvo, alternativas para sensores críticos, e cenários de sensor offline pontuados pelo que continua coberto.

- Cálculo real do domínio a partir do seu cenário JSON — sem matemática de fachada
- Dashboard escuro premium único (vidro, neon pontual, números grandes) feito para este agent
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 2032](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Go, standard library only — zero dependencies.

```bash
./bin/ara2032 demo
./bin/ara2032 audit exemplo/home.json
./bin/ara2032 grafico assets/grafico.svg
./bin/ara2032 serve   # http://127.0.0.1:20320
make check
```

## Demo determinística

```text
ARA 2032 — Smart Home Autonomy Notebook (demo, 2026-12-18)
- Comfort sensors offline      score  72.67  good     offline: temp-living, motion-yard; 3 rule(s) affected, 1 covered by fallback, 0 critical uncovered; 1 conflict(s) in notebook
- Door sensor offline          score  96.00  good     offline: front-door; 1 rule(s) affected, 1 covered by fallback, 0 critical uncovered; 1 conflict(s) in notebook
- Smoke + leak offline         score  96.00  good     offline: smoke-hall, leak-bath; 2 rule(s) affected, 2 covered by fallback, 0 critical uncovered; 1 conflict(s) in notebook
- All online                   score  96.00  good     0 rule(s) affected, 0 covered by fallback, 0 critical uncovered; 1 conflict(s) in notebook
metrics: conflicts=1.00 · fallback_coverage_pct=66.67 · rules=6.00 · sensors=5.00 · uncovered_critical=0.00
note: A rule counts as covered only when a non-empty fallback is written in the notebook.
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2032","porta":20320}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/audit` | rode seu cenário JSON |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Limites honestos: auditoria local de um caderno de regras descrito por você. Não controla dispositivos, não é sistema de segurança nem de incêndio, e não substitui instalação profissional nem orientações oficiais de segurança.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
