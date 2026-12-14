# ARA 404 Desbaste

## 1.0.0 — 2026-12-14

- Primeira versão: análise local e somente leitura de código morto,
  blocos duplicados e arquivos órfãos em Go, JavaScript, TypeScript e Python.
- CLI `bin/ara404` (`demo`, `scan`, `serve`, `grafico`, `help`) e interface
  web de poda de pomar em `127.0.0.1:4040`, com API JSON.
- Exemplo embutido determinístico: 7 arquivos, 59 linhas, 9 símbolos,
  5 galhos secos, 1 bloco duplicado de 8 linhas e 3 arquivos órfãos.
