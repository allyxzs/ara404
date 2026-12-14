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

// Grafico gera o SVG determinístico do resumo da demo: o pomar em
// poda (céu em degradê, árvore com fitas vermelhas nos galhos secos)
// ao lado das barras-tábua, sem fontes externas nem relógio.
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
		{"galhos secos", rel.Resumo.Mortos, "#c1272d"},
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
	s.WriteString(`<defs><linearGradient id="ceu" x1="0" y1="0" x2="0" y2="1">` +
		`<stop offset="0" stop-color="#a8d8ee"/><stop offset=".62" stop-color="#eaf7dc"/>` +
		`<stop offset="1" stop-color="#cfe3a4"/></linearGradient></defs>` + "\n")
	s.WriteString(`<rect width="820" height="360" fill="url(#ceu)"/>` + "\n")
	s.WriteString(`<circle cx="764" cy="46" r="26" fill="#ffe58a"/>` + "\n")
	s.WriteString(`<ellipse cx="96" cy="52" rx="58" ry="17" fill="#ffffff" opacity=".85"/>` + "\n")
	s.WriteString(`<path d="M0 318 Q410 292 820 318 V360 H0 Z" fill="#86b45c"/>` + "\n")
	// Árvore do pomar à esquerda: copa, galhos secos nus com fitas
	// vermelhas e a tesoura encostada no tronco.
	s.WriteString(`<path d="M126 330 C130 278 132 232 134 196 L144 196 C146 232 148 278 154 330 Z" fill="#7c4a21"/>` + "\n")
	s.WriteString(`<g stroke="#6e451d" fill="none" stroke-linecap="round">` +
		`<path d="M138 210 C104 192 78 172 60 142" stroke-width="11"/>` +
		`<path d="M140 204 C172 186 198 164 214 134" stroke-width="11"/>` +
		`<path d="M139 198 C139 162 139 132 139 104" stroke-width="10"/></g>` + "\n")
	s.WriteString(`<g><ellipse cx="72" cy="136" rx="52" ry="38" fill="#5d8a38"/>` +
		`<ellipse cx="208" cy="128" rx="54" ry="40" fill="#5d8a38"/>` +
		`<ellipse cx="140" cy="104" rx="62" ry="44" fill="#7fae56"/>` +
		`<ellipse cx="140" cy="156" rx="58" ry="38" fill="#86b45c"/></g>` + "\n")
	s.WriteString(`<g fill="#c1272d"><circle cx="104" cy="138" r="7"/><circle cx="168" cy="116" r="7"/>` +
		`<circle cx="140" cy="166" r="6"/></g>` + "\n")
	s.WriteString(`<g stroke="#b09a7a" fill="none" stroke-linecap="round">` +
		`<path d="M196 150 C228 134 252 116 270 90" stroke-width="7"/>` +
		`<path d="M84 160 C54 150 32 134 18 112" stroke-width="7"/>` +
		`<path d="M146 92 C154 66 162 48 176 30" stroke-width="6"/></g>` + "\n")
	s.WriteString(`<g fill="#c1272d"><path d="M252 104 l-11 20 l9 -3 l2 10 l8 -22 z"/>` +
		`<path d="M34 124 l-11 20 l9 -3 l2 10 l8 -22 z"/>` +
		`<path d="M166 44 l-11 20 l9 -3 l2 10 l8 -22 z"/></g>` + "\n")
	s.WriteString(`<g transform="translate(164 272) rotate(14)">` +
		`<path d="M0 0 L-9 -48 Q-2 -52 3 -46 L5 -4 Z" fill="#cfd6da" stroke="#7d878d" stroke-width="2"/>` +
		`<path d="M4 0 L20 -44 Q26 -41 23 -34 L9 3 Z" fill="#e3e9ec" stroke="#7d878d" stroke-width="2"/>` +
		`<circle cx="4" cy="1" r="4.5" fill="#5d3717"/>` +
		`<path d="M1 5 C-9 18 -11 31 -7 43" stroke="#c1272d" stroke-width="7" fill="none" stroke-linecap="round"/>` +
		`<path d="M8 5 C17 17 20 30 17 42" stroke="#a31f24" stroke-width="7" fill="none" stroke-linecap="round"/></g>` + "\n")
	s.WriteString(`<text x="292" y="54" font-family="Georgia,serif" font-size="26" fill="#33240f">ARA 404 Desbaste — demo</text>` + "\n")
	s.WriteString(`<text x="292" y="80" font-family="Georgia,serif" font-size="14" fill="#4c3a1c">Marcar antes de podar · exemplo embutido, valores reais</text>` + "\n")
	for i, b := range barras {
		y := 104 + i*44
		largura := 30 + (300*b.valor)/max
		fmt.Fprintf(&s, `<text x="292" y="%d" font-family="Georgia,serif" font-size="15" fill="#33240f">%s</text>`+"\n", y+17, b.rotulo)
		fmt.Fprintf(&s, `<rect x="404" y="%d" width="%d" height="24" rx="3" fill="%s" stroke="#5d3717" stroke-width="1.5"/>`+"\n", y, largura, b.cor)
		fmt.Fprintf(&s, `<path d="M408 %d H%d" stroke="rgba(255,243,214,.45)" stroke-width="2"/>`+"\n", y+8, 400+largura)
		if b.rotulo == "galhos secos" {
			fmt.Fprintf(&s, `<path d="M%d %d l-9 17 l8 -2 l2 8 l7 -18 z" fill="#7d141a"/>`+"\n", 398+largura, y+2)
		}
		fmt.Fprintf(&s, `<text x="%d" y="%d" font-family="Georgia,serif" font-size="15" fill="#33240f">%d</text>`+"\n", 414+largura, y+17, b.valor)
	}
	s.WriteString(`<text x="292" y="344" font-family="Georgia,serif" font-size="12" fill="#4c3a1c">Heurística textual declarada · nada é apagado</text>` + "\n")
	s.WriteString("</svg>\n")
	return s.String(), nil
}
