<p align="center"><img src="assets/demo.gif" alt="ARA 1300 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1300 logo" width="120"></p>

# ARA 1300 — Curador de História Local

**Selecione e contextualize a memória da sua cidade — linha do tempo em sépia que ordena o que salvar primeiro.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1300/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1300 faz a curadoria de acervos de história local: cada item (foto, documento, objeto, áudio, edificação) recebe prioridade de curadoria a partir de significado, fragilidade, procedência e digitalização, além de era, idade e próximas ações concretas (estabilizar, digitalizar, pesquisar procedência, expor, contextualizar). A interface de arquivo em sépia mostra o acervo numa linha do tempo clicável.

- Linha do tempo sépia neon clicável, com detalhe do item e medidores de notas
- Ranking de prioridade: itens frágeis, significativos e não digitalizados primeiro
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, grafico.svg gerado pelo próprio código

## Interface

![ARA 1300](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1300 demo
./bin/ara1300 curate exemplo/acervo.json
./bin/ara1300 grafico assets/grafico.svg
./bin/ara1300 serve   # http://127.0.0.1:13000
make check
```

## Demo determinística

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

## Exemplo de entrada

Veja [`exemplo/acervo.json`](exemplo/acervo.json) — dados fictícios e fixos (ano de referência 2026), totalmente offline.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1300","porta":13000}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/curate` | curar `{"items":[...]}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1:13000`, offline, sem telemetria, sem CDN e sem nuvem. Os dados do seu acervo nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Este é um organizador local de curadoria a partir de notas que você fornece. Não autentica itens, não data cientificamente nem substitui arquivistas, historiadores ou órgãos de patrimônio; originais frágeis pedem orientação profissional de conservação antes do manuseio ou da digitalização.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
