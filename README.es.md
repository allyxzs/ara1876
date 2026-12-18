<p align="center"><img src="assets/demo.gif" alt="ARA 1876 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1876 logo" width="120"></p>

# ARA 1876 — Urban Mobility Lab

**Cuánta calle, carbono y dinero ocupa realmente cada forma de moverse.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1876/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1876 es un pequeño laboratorio de movilidad urbana: por modo calcula viajeros-kilómetro, emisiones diarias, espacio de calle consumido y una nota de eficiencia, y simula pasar parte de los viajes en coche a autobús y bicicleta, mostrando carbono, espacio y dinero ahorrados.

- Dark premium dashboard with its own street cross-section hero, accent `#4ade80`
- Trilingual interface EN (default) / PT / ES with selector and saved preference
- CLI (`demo`, `plan`, `grafico`, `serve`, `--version`) + local JSON API
- Deterministic offline demo, zero dependencies, standard library only (Go)

## Interfaz

![ARA 1876](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

```bash
./bin/ara1876 demo
./bin/ara1876 plan exemplo/modes.json
./bin/ara1876 grafico assets/grafico.svg
./bin/ara1876 serve   # http://127.0.0.1:18760
make check
```

## Demo determinista

```text
ARA 1876 — Urban Mobility Lab (demo, 2026-12-18)
- Car                    score  12.2  hungry    42000 trips · 8.5 km · 24 km/h · 12.5 m²/person · 61.0 t CO2/day
- Bus                    score  86.0  efficient 26000 trips · 7.2 km · 17 km/h · 1.8 m²/person · 12.7 t CO2/day
- Metro                  score 100.0  efficient 31000 trips · 9.6 km · 34 km/h · 0.9 m²/person · 8.6 t CO2/day
- Bike                   score 100.0  efficient 12000 trips · 3.4 km · 15 km/h · 1.2 m²/person · 0.0 t CO2/day
- Walk                   score 100.0  efficient 18000 trips · 1.1 km · 5 km/h · 0.8 m²/person · 0.0 t CO2/day
Best: Metro · 9.7 t · 91896 m² · warnings: car_space, slow_bus
```

## Ejemplo de entrada

See [`exemplo/modes.json`](exemplo/modes.json). Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Edita el JSON y pásalo al comando `plan`, o envíalo por POST a `/api/plan`.

## API local

| Method | Route | Description |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1876","porta":18760}` |
| GET | `/api/demo` | resultado de la demo determinista |
| POST | `/api/plan` | planifica desde un JSON como el ejemplo |

## Pruebas

```bash
make check
```

Las pruebas cubren el núcleo de dominio, la API local, la interfaz trilingüe (diccionarios EN/PT/ES con claves idénticas, selector, preferencia guardada, inglés por defecto) y estos tres README enlazados entre sí.

## Privacidad

Local y privado por diseño: el servidor escucha solo en `127.0.0.1`, sin cuenta, sin telemetría, sin CDN y sin peticiones externas. Tus datos nunca salen de esta máquina.

## Límites honestos

Laboratorio de orden de magnitud con los números que introduces: los factores de emisión y espacio son supuestos editables, no estadísticas oficiales. Usa datos abiertos de la ciudad para decisiones que afectan a otros.

## Licencia

MIT — ver [LICENSE](LICENSE). Copyright (c) 2026 allyxzs.
