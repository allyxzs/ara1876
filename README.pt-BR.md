<p align="center"><img src="assets/demo.gif" alt="ARA 1876 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1876 logo" width="120"></p>

# ARA 1876 — Urban Mobility Lab

**Quanto de rua, carbono e dinheiro cada jeito de se mover realmente ocupa.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1876/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1876 é um pequeno laboratório de mobilidade urbana: por modo, calcula passageiros-quilômetro, emissões diárias, espaço de rua consumido e uma nota de eficiência, e simula transferir parte das viagens de carro para ônibus e bicicleta, mostrando carbono, espaço e dinheiro economizados.

- Dark premium dashboard with its own street cross-section hero, accent `#4ade80`
- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI (`demo`, `plan`, `grafico`, `serve`, `--version`) + local JSON API
- Deterministic offline demo, zero dependencies, standard library only (Go)

## Interface

![ARA 1876](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

```bash
./bin/ara1876 demo
./bin/ara1876 plan exemplo/modes.json
./bin/ara1876 grafico assets/grafico.svg
./bin/ara1876 serve   # http://127.0.0.1:18760
make check
```

## Demo determinística

```text
ARA 1876 — Urban Mobility Lab (demo, 2026-12-18)
- Car                    score  12.2  hungry    42000 trips · 8.5 km · 24 km/h · 12.5 m²/person · 61.0 t CO2/day
- Bus                    score  86.0  efficient 26000 trips · 7.2 km · 17 km/h · 1.8 m²/person · 12.7 t CO2/day
- Metro                  score 100.0  efficient 31000 trips · 9.6 km · 34 km/h · 0.9 m²/person · 8.6 t CO2/day
- Bike                   score 100.0  efficient 12000 trips · 3.4 km · 15 km/h · 1.2 m²/person · 0.0 t CO2/day
- Walk                   score 100.0  efficient 18000 trips · 1.1 km · 5 km/h · 0.8 m²/person · 0.0 t CO2/day
Best: Metro · 9.7 t · 91896 m² · warnings: car_space, slow_bus
```

## Exemplo de entrada

See [`exemplo/modes.json`](exemplo/modes.json). Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Edite o JSON e passe ao comando `plan`, ou envie via POST para `/api/plan`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1876","porta":18760}` |
| GET | `/api/demo` | resultado da demo determinística |
| POST | `/api/plan` | planeja a partir de JSON como o exemplo |

## Testes

```bash
make check
```

Os testes cobrem o núcleo de domínio, a API local, a interface trilíngue (dicionários EN/PT/ES com chaves idênticas, seletor, preferência salva, inglês padrão) e estes três READMEs linkados entre si.

## Privacidade

Local e privado por desenho: o servidor escuta só em `127.0.0.1`, sem conta, sem telemetria, sem CDN e sem requisição externa. Seus dados nunca saem desta máquina.

## Limites honestos

Laboratório de ordem de grandeza com os números que você digita: fatores de emissão e espaço são premissas editáveis, não estatísticas oficiais. Use dados abertos da cidade para decisões que afetam outras pessoas.

## Licença

MIT — veja [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
