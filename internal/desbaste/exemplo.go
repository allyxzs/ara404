package desbaste

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Exemplo é um pomar de mentira com galhos secos de verdade: código
// morto, um bloco duplicado e arquivos órfãos plantados de propósito,
// para a demo ser determinística e conferível.
var Exemplo = map[string]string{
	"main.go": `package pomar

import "fmt"

func main() {
	fmt.Println(colheita(10, 3))
	fmt.Println(saudacao("pomar"))
}
`,
	"colheita.go": `package pomar

func colheita(caixas, porCaixa int) int {
	total := caixas * porCaixa
	desconto := total / 10
	liquido := total - desconto
	taxa := liquido / 20
	final := liquido - taxa
	registro := final + 1
	_ = registro
	return final
}

func saudacao(nome string) string {
	return "bem-vindo ao " + nome
}

func galhoSecoGo(x int) int {
	return x * 42
}
`,
	"copia.go": `package pomar

func colheitaCopiada(caixas, porCaixa int) int {
	total := caixas * porCaixa
	desconto := total / 10
	liquido := total - desconto
	taxa := liquido / 20
	final := liquido - taxa
	registro := final + 1
	_ = registro
	return final
}
`,
	"app.js": `function rega(canteiro) {
  return "regando " + canteiro;
}

function podaAntiga(galho) {
  return galho.trim();
}

console.log(rega("tomates"));
`,
	"solto.js": `function enxertoEsquecido(muda) {
  return muda + " enxertada";
}
`,
	"orfa.py": `def muda_abandonada(nome):
    return nome.upper()
`,
	"util.py": `def rega_py(canteiro):
    return "regando " + canteiro


print(rega_py("alfaces"))
`,
}

// Demo materializa o exemplo numa pasta temporária, analisa e limpa.
// O relatório usa o rótulo fixo "exemplo embutido" para ser estável.
func Demo() (Relatorio, error) {
	dir, err := os.MkdirTemp("", "ara404-exemplo-*")
	if err != nil {
		return Relatorio{}, err
	}
	defer os.RemoveAll(dir)
	nomes := make([]string, 0, len(Exemplo))
	for n := range Exemplo {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	for _, n := range nomes {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(Exemplo[n]), 0o644); err != nil {
			return Relatorio{}, err
		}
	}
	rel, err := Analisa(dir)
	if err != nil {
		return Relatorio{}, err
	}
	rel.Raiz = "exemplo embutido"
	return rel, nil
}

// Formata devolve o relatório em texto puro, com evidência arquivo:linha.
func Formata(r Relatorio) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 404 Desbaste — %s\n", r.Raiz)
	fmt.Fprintf(&b, "arquivos %d · linhas %d · símbolos %d\n\n",
		r.Resumo.Arquivos, r.Resumo.Linhas, r.Resumo.Simbolos)

	fmt.Fprintf(&b, "GALHOS SECOS (símbolos sem referência): %d\n", len(r.Mortos))
	for _, m := range r.Mortos {
		extra := ""
		if m.Exportado {
			extra = " [exportado: pode ser API pública]"
		}
		fmt.Fprintf(&b, "  %s:%d  %s %s (%s)%s\n    %s\n",
			m.Arquivo, m.Linha, m.Tipo, m.Nome, m.Linguagem, extra, m.Evidencia)
	}
	fmt.Fprintf(&b, "\nBLOCOS DUPLICADOS: %d\n", len(r.Duplicados))
	for _, d := range r.Duplicados {
		locais := make([]string, len(d.Locais))
		for i, l := range d.Locais {
			locais[i] = fmt.Sprintf("%s:%d", l.Arquivo, l.Linha)
		}
		fmt.Fprintf(&b, "  %d linhas · hash %s · %s\n    %s\n",
			d.Linhas, d.Hash, strings.Join(locais, "  =  "), d.Evidencia)
	}
	fmt.Fprintf(&b, "\nARQUIVOS ÓRFÃOS: %d\n", len(r.Orfaos))
	for _, o := range r.Orfaos {
		fmt.Fprintf(&b, "  %s (%d linhas) — %s\n", o.Arquivo, o.Linhas, o.Motivo)
	}
	b.WriteString("\nNotas:\n")
	for _, n := range r.Notas {
		fmt.Fprintf(&b, "  - %s\n", n)
	}
	return b.String()
}

// Grafico gera o SVG determinístico do resumo da demo: quatro barras
// em verde/madeira, sem fontes externas nem relógio.
func Grafico() (string, error) {
	rel, err := Demo()
	if err != nil {
		return "", err
	}
	type barra struct {
		rotulo string
		valor  int
		cor    string
	}
	barras := []barra{
		{"arquivos", rel.Resumo.Arquivos, "#5b7f3c"},
		{"símbolos", rel.Resumo.Simbolos, "#7a9a4e"},
		{"galhos secos", rel.Resumo.Mortos, "#b5541e"},
		{"duplicados", rel.Resumo.Duplicados, "#c98a2d"},
		{"órfãos", rel.Resumo.Orfaos, "#8a5a33"},
	}
	max := 1
	for _, b := range barras {
		if b.valor > max {
			max = b.valor
		}
	}
	var s strings.Builder
	s.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="360" viewBox="0 0 820 360" role="img" aria-label="Resumo da demo do ARA 404 Desbaste">` + "\n")
	s.WriteString(`<rect width="820" height="360" fill="#f7f1df"/>` + "\n")
	s.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#3c2f1d">ARA 404 Desbaste — demo</text>` + "\n")
	s.WriteString(`<text x="40" y="74" font-family="Georgia,serif" font-size="14" fill="#6b5a3e">Marcar antes de podar · exemplo embutido, valores reais da varredura</text>` + "\n")
	for i, b := range barras {
		y := 104 + i*48
		largura := 40 + (560*b.valor)/max
		fmt.Fprintf(&s, `<text x="40" y="%d" font-family="Georgia,serif" font-size="15" fill="#3c2f1d">%s</text>`+"\n", y+17, b.rotulo)
		fmt.Fprintf(&s, `<rect x="180" y="%d" width="%d" height="24" rx="3" fill="%s"/>`+"\n", y, largura, b.cor)
		fmt.Fprintf(&s, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="15" fill="#3c2f1d">%d</text>`+"\n", 190+largura, y+17, b.valor)
	}
	s.WriteString(`<text x="40" y="348" font-family="Georgia,serif" font-size="12" fill="#6b5a3e">Heurística textual declarada · nada é apagado</text>` + "\n")
	s.WriteString("</svg>\n")
	return s.String(), nil
}
