<p align="center"><img src="assets/demo.gif" alt="ARA 1300 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1300 logo" width="120"></p>

# ARA 1300 — Curador de Historia Local

**Selecciona y contextualiza la memoria de tu ciudad — una línea de tiempo sepia que ordena qué salvar primero.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1300/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1300 cura colecciones de historia local: cada pieza (foto, documento, objeto, audio, edificación) recibe una prioridad de curaduría según significado, fragilidad, procedencia y digitalización, además de era, edad y próximas acciones concretas (estabilizar, digitalizar, investigar procedencia, exponer, contextualizar). La interfaz de archivo sepia muestra la colección en una línea de tiempo clicable.

- Línea de tiempo sepia neón clicable, con detalle de la pieza y medidores de notas
- Ranking de prioridad: piezas frágiles, significativas y sin digitalizar primero
- Interfaz trilingüe EN (predeterminado) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, grafico.svg generado por el propio código

## Interfaz

![ARA 1300](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1300 demo
./bin/ara1300 curate exemplo/acervo.json
./bin/ara1300 grafico assets/grafico.svg
./bin/ara1300 serve   # http://127.0.0.1:13000
make check
```

## Demo determinista

```text
ARA 1300 — Local History Curator (demo, 2026-12-17)
- Gravação de depoimento oral        1978  audio    priority  86.0  urgent  [stabilize digitize exhibit contextualize]
- Ata da fundação da vila            1887  document priority  83.3  urgent  [stabilize digitize exhibit contextualize]
- Foto da estação ferroviária        1924  photo    priority  78.8  urgent  [stabilize digitize exhibit contextualize]
- Vídeo da enchente do rio           2011  audio    priority  63.1  high    [research_provenance exhibit contextualize]
- Mapa do loteamento de 1952         1952  document priority  54.9  medium  [contextualize]
- Foto aérea do centro               1965  photo    priority  51.5  medium  [contextualize]
- Cartaz da festa do padroeiro       1998  document priority  50.2  medium  [digitize contextualize]
- Sino da capela do morro            1903  object   priority  48.6  medium  [exhibit contextualize]
8 items · span 124 years (1887-2011) · mean priority 64.6 · 3 urgent · 4 not digitized
```

## Ejemplo de entrada

Consulta [`exemplo/acervo.json`](exemplo/acervo.json) — datos ficticios y fijos (año de referencia 2026), totalmente sin conexión.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1300","porta":13000}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/curate` | curar `{"items":[...]}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Se ejecuta solo en `127.0.0.1:13000`, sin conexión, sin telemetría, sin CDN y sin nube. Los datos de tu colección nunca salen de tu máquina. La interfaz es trilingüe (EN predeterminado, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Este es un organizador local de curaduría a partir de notas que aportas. No autentica piezas, no las data científicamente ni sustituye a archiveros, historiadores u organismos de patrimonio; los originales frágiles necesitan asesoría profesional de conservación antes de manipularlos o digitalizarlos.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
