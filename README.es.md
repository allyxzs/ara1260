<p align="center"><img src="assets/demo.gif" alt="ARA 1260 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1260 logo" width="120"></p>

# ARA 1260 — Gestor de Contratos Comerciales

**Un archivo que avisa antes de que un contrato venza.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1260/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1260 organiza contratos comerciales por cliente, valor, responsable, estado y vencimiento, y calcula indicadores de la cartera: valor total y activo, contratos que vencen en 30/60 días desde la fecha de referencia, vencidos, valor medio y el contrato mayor.

- Cajones índigo de archivo con píldoras de vencimiento: filtra todos / activos / por vencer / vencidos
- Radar de vencimiento a 30 y 60 días desde una fecha de referencia fija
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1260](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, standard library only)

```bash
./bin/ara1260 demo
./bin/ara1260 analyze exemplo/contratos.json
./bin/ara1260 grafico assets/grafico.svg
./bin/ara1260 serve   # http://127.0.0.1:12600
make check
```

## Demo determinista

```text
ARA 1260 — Commercial Contract Manager (demo, 2026-12-17)
- C-105 · Escola Horizonte (Rafael)            37500.00  expired  -108 days
- C-103 · TransLog Sul (Marina)                89000.00  expiring  2 days
- C-106 · Farma Boa Praça (Lia)                97200.00  expiring  23 days
- C-101 · Padaria Central (Marina)             48000.00  expiring  28 days
- C-102 · Clínica Vitta (Rafael)              126000.00  active  73 days
- C-104 · Hotel Serra (Lia)                    64000.00  other  165 days
- C-108 · Café Aroma (Rafael)                  22800.00  other  318 days
- C-107 · Construtora Alicerce (Marina)       210000.00  active  470 days
total 694500.00 · active 570200.00 · expiring<=60d 3 · expired 1 · average 86812.50 · largest Construtora Alicerce
```

## Entrada de ejemplo

[`exemplo/contratos.json`](exemplo/contratos.json) — Datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1260","porta":12600}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/contracts` | análisis principal (cuerpo JSON como el ejemplo) |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo, el formato de la API local y la interfaz trilingüe (diccionarios EN/PT/ES con las mismas claves, selector, preferencia guardada, tres README enlazados).

## Privacidad

Funciona solo en 127.0.0.1, solo biblioteca estándar, sin red externa, sin CDN, sin telemetría. Tus números nunca salen de esta máquina.

## Límites honestos

Solo apoyo de simulación y organización: no sustituye a un contador, abogado o asesor financiero, y los datos ficticios de la demo no prueban nada sobre un negocio real. Verifica las cifras en los documentos fuente antes de decidir.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
