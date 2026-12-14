![ARA 404 Desbaste em ação](assets/demo.gif)

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 404 Desbaste" width="110"></p>

# ARA 404 Desbaste

**Marcar antes de podar.**

Ferramenta local e privada da família 4xx que varre uma pasta de código
e marca, com fita vermelha e evidência `arquivo:linha`, três sinais de
poda: **símbolos definidos sem referência** (galhos secos), **blocos
duplicados** e **arquivos órfãos**. Ela nunca apaga nem altera nada —
quem decide a tesoura é você. Escrita em Go 1.22, só biblioteca padrão,
sem rede: a interface web escuta apenas em `127.0.0.1:4040`.

Ao abrir a interface, você entra no pomar: céu claro, uma árvore
desenhada à mão ocupando o centro, tesoura de poda encostada no
tronco e placa de madeira pendurada por cordas. Cada símbolo morto
da varredura amarra uma **fita vermelha com etiquetinha** num galho
seco da árvore, e os achados completos pendem como etiquetas de
papel num barbante, com o resumo em plaquinhas espetadas na grama.

![Pomar em poda: árvore com fitas vermelhas e etiquetas nos galhos secos da demo](assets/print.png)

## O que ele procura

| Sinal | Como é detectado (heurística declarada) |
|---|---|
| Galho seco | Definição de função/classe/tipo/variável em Go, JS, TS ou Python cujo nome não aparece em nenhuma outra linha da pasta. `main`, `init`, testes e métodos Python são poupados. |
| Bloco duplicado | Janelas de 6+ linhas normalizadas (espaços colapsados, comentários e linhas triviais fora) com o mesmo hash SHA-256; o bloco é estendido até onde as cópias concordam. |
| Arquivo órfão | Arquivo que não é ponto de entrada nem teste, cujo tronco do nome nunca é mencionado em outro arquivo e nenhum símbolo dele é referenciado. |

Pastas `vendor`, `node_modules`, `.git` e ocultas ficam de fora;
arquivos acima de 2 MiB e binários disfarçados são ignorados, com teto
de 5.000 arquivos analisáveis por varredura.

## Valores reais da demo

O exemplo embutido é um pomar de mentira com galhos secos de verdade
(morto, duplicado e órfãos plantados de propósito), e a demo é
determinística — estes números saem de `./bin/ara404 demo`:

- **7 arquivos · 59 linhas · 9 símbolos** definidos;
- **5 galhos secos**: `podaAntiga` (`app.js:5`), `galhoSecoGo`
  (`colheita.go:18`), `colheitaCopiada` (`copia.go:3`),
  `muda_abandonada` (`orfa.py:1`) e `enxertoEsquecido` (`solto.js:1`);
- **1 bloco duplicado de 8 linhas**, hash `e16c4d0aa6f4`, em
  `colheita.go:4` = `copia.go:4`;
- **3 arquivos órfãos**: `copia.go`, `orfa.py` e `solto.js`.

![Resumo da demo](assets/grafico.svg)

O gráfico acima é gerado pelo próprio código (`./bin/ara404 grafico`)
e conferido byte a byte contra `assets/grafico.svg` no CI.

## Como rodar

Pré-requisito: Go 1.22 ou mais novo. Sem dependências externas.

```sh
chmod +x bin/ara404
./bin/ara404 demo                 # relatório do exemplo embutido
./bin/ara404 scan ~/meu-projeto   # analisa uma pasta (somente leitura)
./bin/ara404 scan --json ~/meu-projeto
./bin/ara404 serve                # interface em http://127.0.0.1:4040
./bin/ara404 grafico              # SVG do resumo da demo
./bin/ara404 help
```

Ou pelos atalhos do `Makefile`: `make demo`, `make serve`, `make test`,
`make check` (vet + testes + gráfico byte a byte).

## Privacidade

- Tudo roda na sua máquina: nenhum código é enviado para a nuvem, não
  há telemetria nem chamadas de rede — a análise lê arquivos locais e
  o servidor escuta só em `127.0.0.1`.
- A varredura é **somente leitura**: nenhum arquivo analisado é
  apagado, movido ou modificado (há teste que confere conteúdo e
  horário de modificação antes/depois).
- Não existe rota de exclusão na API, de propósito.

## API JSON

| Rota | Método | Resposta |
|---|---|---|
| `/` | GET | interface web (pomar em poda) |
| `/api/health` | GET | `{"ok":true,"agente":"ARA 404 Desbaste","porta":4040,"apaga":false,"rede":false}` |
| `/api/demo` | GET | relatório do exemplo embutido |
| `/api/scan` | POST `{"path":"/pasta"}` | relatório da pasta |
| `/api/scan?path=/pasta` | GET | relatório da pasta |

Erros seguem o contrato: **400** para JSON inválido, pasta ausente ou
sem código analisável; **404** para rota desconhecida; **405** para
método não permitido (com cabeçalho `Allow`). O relatório traz
`resumo`, `mortos`, `duplicados`, `orfaos` e `notas`, sempre com
evidência `arquivo:linha` — listas vazias são `[]`, nunca `null`.

## Testes

```sh
go test ./...
```

25 funções de teste, dezenas de asserções: detecção de símbolos em
Go/JS/TS/Python, mortos × vivos, duplicado curto que não conta,
duplicado no mesmo arquivo, órfão importado que não é órfão, entradas
e testes poupados, pastas ignoradas, demo e gráfico determinísticos,
JSON sem `null`, garantia de não alteração e o contrato HTTP
200/400/404/405. O CI (`.github/workflows/ci.yml`, Ubuntu 24.04 +
setup-go 1.22) roda vet, testes e o diff do gráfico.

## Estrutura

```
ara404/
├── bin/ara404                  lançador (demo, scan, serve, grafico, help)
├── cmd/ara404/main.go          CLI
├── internal/desbaste/          núcleo: varredura, símbolos, duplicados,
│                               órfãos, exemplo embutido, gráfico SVG
├── internal/web/               pomar em poda + API JSON (127.0.0.1)
├── assets/                     logo.svg, grafico.svg, demo.gif, print.png
├── tools/make_gifs.py          gera demo.gif e print.png (820×460, PIL)
├── Makefile · CHANGELOG.md · LICENSE (MIT)
```

## Limitações (a heurística, dita em voz alta)

- É análise **textual**, não compilação: referências dentro de strings
  e comentários contam como uso, e chamadas dinâmicas, reflexão,
  injeção de dependência e rotas registradas por nome podem esconder
  usos reais — um galho marcado pode estar vivo.
- Símbolos exportados de Go podem ser API pública de outro módulo;
  eles são marcados com esse aviso no relatório.
- Métodos Python e símbolos definidos com indentação ficam fora da
  detecção; em JS/TS, só definições no início da linha são vistas.
- Duplicação é por linhas normalizadas idênticas: cópias com variáveis
  renomeadas não são detectadas, e blocos abaixo de 6 linhas não contam.
- Órfão é inferência por nome e símbolos: arquivos carregados por
  convenção do framework podem parecer órfãos sem ser.

Por isso o slogan: o Desbaste **marca**; podar é decisão sua, com a
evidência na mão.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
