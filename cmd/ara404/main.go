// ARA 404 Desbaste — marcar antes de podar.
// Código morto, duplicação e arquivos órfãos em Go/JS/TS/Python,
// com evidência arquivo:linha. Somente leitura, somente local.
package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"time"

	"ara404/internal/desbaste"
	"ara404/internal/web"
)

const ajuda = `ARA 404 Desbaste — marcar antes de podar

Uso:
  bin/ara404 demo              relatório do exemplo embutido (determinístico)
  bin/ara404 scan <pasta>      analisa uma pasta local (somente leitura)
  bin/ara404 scan --json <pasta>
                               o mesmo relatório em JSON
  bin/ara404 serve [porta]     interface web em 127.0.0.1 (padrão 4040)
  bin/ara404 grafico           SVG do resumo da demo, na saída padrão
  bin/ara404 help              esta ajuda

Nada é apagado nem alterado, e nada sai da máquina: a análise é uma
heurística textual sobre Go, JavaScript, TypeScript e Python.
`

func falha(formato string, args ...any) {
	fmt.Fprintf(os.Stderr, "ara404: "+formato+"\n", args...)
	os.Exit(1)
}

func imprimeJSON(rel desbaste.Relatorio) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rel); err != nil {
		falha("%v", err)
	}
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Print(ajuda)
		return
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
	case "demo":
		rel, err := desbaste.Demo()
		if err != nil {
			falha("%v", err)
		}
		if len(args) > 1 && args[1] == "--json" {
			imprimeJSON(rel)
			return
		}
		fmt.Print(desbaste.Formata(rel))
	case "scan":
		rest := args[1:]
		jsonSaida := false
		var pasta string
		for _, a := range rest {
			if a == "--json" {
				jsonSaida = true
			} else if pasta == "" {
				pasta = a
			} else {
				falha("argumento inesperado: %s (uso: scan [--json] <pasta>)", a)
			}
		}
		if pasta == "" {
			falha("uso: bin/ara404 scan [--json] <pasta>")
		}
		rel, err := desbaste.Analisa(pasta)
		if err != nil {
			falha("%v", err)
		}
		if jsonSaida {
			imprimeJSON(rel)
			return
		}
		fmt.Print(desbaste.Formata(rel))
	case "grafico":
		svg, err := desbaste.Grafico()
		if err != nil {
			falha("%v", err)
		}
		fmt.Print(svg)
	case "serve":
		porta := 4040
		if len(args) > 1 {
			p, err := strconv.Atoi(args[1])
			if err != nil || p < 1 || p > 65535 {
				falha("porta inválida: %s", args[1])
			}
			porta = p
		}
		endereco := net.JoinHostPort("127.0.0.1", strconv.Itoa(porta))
		servidor := &http.Server{
			Addr:              endereco,
			Handler:           web.Handler(),
			ReadHeaderTimeout: 5 * time.Second,
		}
		fmt.Printf("ARA 404 Desbaste em http://%s (só nesta máquina; Ctrl+C para sair)\n", endereco)
		if err := servidor.ListenAndServe(); err != nil {
			falha("%v", err)
		}
	default:
		fmt.Fprintf(os.Stderr, "ara404: comando desconhecido: %s\n\n%s", args[0], ajuda)
		os.Exit(2)
	}
}
