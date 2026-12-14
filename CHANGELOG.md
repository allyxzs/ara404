# ARA 404 Desbaste

## 1.1.0 — 2026-12-14 (redesenho de interface)

- A interface web vira um pomar em poda de verdade: céu claro em
  degradê, árvore SVG desenhada à mão ocupando o centro, galhos
  secos nus marcados com fita vermelha e etiquetinha geradas dos
  achados reais da varredura, tesoura de poda encostada no tronco,
  placa de madeira pendurada por cordas, formulário num caixote,
  resumo em plaquinhas espetadas na grama e achados como etiquetas
  de papel amarradas com barbante — sem o esqueleto genérico de
  cabeçalho + cartões + tabela.
- `assets/demo.gif` e `assets/print.png` (820×460, PIL) e o
  `assets/grafico.svg` gerado pelo código ganham a mesma identidade;
  logo com céu, fita vermelha e tesoura.
- Núcleo Go, CLI, API JSON, testes e valores da demo inalterados:
  7 arquivos, 59 linhas, 9 símbolos, 5 galhos secos, 1 duplicado
  de 8 linhas e 3 órfãos.

## 1.0.0 — 2026-12-14

- Primeira versão: análise local e somente leitura de código morto,
  blocos duplicados e arquivos órfãos em Go, JavaScript, TypeScript e Python.
- CLI `bin/ara404` (`demo`, `scan`, `serve`, `grafico`, `help`) e interface
  web de poda de pomar em `127.0.0.1:4040`, com API JSON.
- Exemplo embutido determinístico: 7 arquivos, 59 linhas, 9 símbolos,
  5 galhos secos, 1 bloco duplicado de 8 linhas e 3 arquivos órfãos.
