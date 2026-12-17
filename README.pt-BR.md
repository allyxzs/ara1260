<p align="center"><img src="assets/demo.gif" alt="ARA 1260 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1260 logo" width="120"></p>

# ARA 1260 — Gestor de Contratos Comerciais

**Um arquivo que avisa antes de o contrato vencer.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1260/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1260 organiza contratos comerciais por cliente, valor, responsável, status e vencimento, e calcula indicadores da carteira: valor total e ativo, contratos vencendo em 30/60 dias da data de referência, vencidos, valor médio e o maior contrato.

- Gavetas índigo de arquivo com pílulas de vencimento: filtre todos / ativos / vencendo / vencidos
- Radar de vencimento em 30 e 60 dias a partir de data de referência fixa
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1260](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, standard library only)

```bash
./bin/ara1260 demo
./bin/ara1260 analyze exemplo/contratos.json
./bin/ara1260 grafico assets/grafico.svg
./bin/ara1260 serve   # http://127.0.0.1:12600
make check
```

## Demo determinística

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

## Entrada de exemplo

[`exemplo/contratos.json`](exemplo/contratos.json) — Dados fictícios e fixos (data de referência 2026-12-17), totalmente offline.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1260","porta":12600}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/contracts` | análise principal (corpo JSON como o exemplo) |

## Testes

```bash
make check
```

Os testes cobrem o núcleo, o formato da API local e a interface trilíngue (dicionários EN/PT/ES com as mesmas chaves, seletor, preferência salva, três READMEs linkados).

## Privacidade

Roda só em 127.0.0.1, só biblioteca padrão, sem rede externa, sem CDN, sem telemetria. Seus números nunca saem desta máquina.

## Limites honestos

Apoio de simulação e organização apenas: não substitui contador, advogado ou consultor financeiro, e os dados fictícios da demo nada provam sobre um negócio real. Confira os números nos documentos-fonte antes de decidir.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
