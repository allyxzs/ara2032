<p align="center"><img src="assets/demo.gif" alt="ARA 2032 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2032 logo" width="120"></p>

# ARA 2032 — Cuaderno de Autonomía del Hogar Inteligente

**Reglas, sensores y modos de fallo — qué sigue funcionando cuando un sensor se silencia.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2032/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2032 audita un cuaderno de hogar inteligente: cobertura de sensores y reglas, reglas en conflicto sobre el mismo objetivo, alternativas para sensores críticos, y escenarios de sensor sin conexión puntuados por lo que sigue cubierto.

- Cálculo real del dominio a partir de tu escenario JSON — sin matemáticas de fachada
- Panel oscuro premium único (vidrio, neón puntual, números grandes) hecho para este agente
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinística sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 2032](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutarlo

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

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara2032","porta":20320}` |
| GET | `/api/demo` | resumen de la demo determinística |
| POST | `/api/audit` | ejecuta tu escenario JSON |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Límites honestos: auditoría local de un cuaderno de reglas que describes. No controla dispositivos, no es un sistema de seguridad ni contra incendios, y no sustituye la instalación profesional ni las indicaciones oficiales de seguridad.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
