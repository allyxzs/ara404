// Pacote desbaste analisa uma pasta de código-fonte em busca de três
// sinais de poda: símbolos definidos sem referência, blocos duplicados
// e arquivos órfãos. É uma heurística honesta, declarada como tal:
// ela lê texto (Go, JavaScript, TypeScript e Python), não compila nem
// executa o código analisado, e nunca apaga nem altera arquivo algum.
package desbaste

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// JanelaMinima é o número de linhas normalizadas consecutivas que um
// bloco precisa ter para ser considerado duplicado.
const JanelaMinima = 6

// Limites de segurança da varredura local.
const (
	MaxArquivos   = 5000
	MaxBytesArq   = 2 << 20 // 2 MiB por arquivo
	maxEvidencia  = 120
	diretoriosIgn = ".git,node_modules,vendor,.hg,.svn,__pycache__,.venv,dist,build,target"
)

// Simbolo é uma definição encontrada (função, classe, tipo ou variável).
type Simbolo struct {
	Nome      string `json:"nome"`
	Tipo      string `json:"tipo"` // funcao, classe, tipo, variavel
	Arquivo   string `json:"arquivo"`
	Linha     int    `json:"linha"`
	Linguagem string `json:"linguagem"`
	Exportado bool   `json:"exportado"`
	Evidencia string `json:"evidencia"`
}

// Local é uma ocorrência arquivo:linha.
type Local struct {
	Arquivo string `json:"arquivo"`
	Linha   int    `json:"linha"`
}

// Duplicado é um bloco de linhas normalizadas repetido em 2+ lugares.
type Duplicado struct {
	Hash      string  `json:"hash"`
	Linhas    int     `json:"linhas"`
	Locais    []Local `json:"locais"`
	Evidencia string  `json:"evidencia"`
}

// Orfao é um arquivo que nada parece referenciar.
type Orfao struct {
	Arquivo string `json:"arquivo"`
	Linhas  int    `json:"linhas"`
	Motivo  string `json:"motivo"`
}

// Resumo agrega os contadores do relatório.
type Resumo struct {
	Arquivos   int `json:"arquivos"`
	Linhas     int `json:"linhas"`
	Simbolos   int `json:"simbolos"`
	Mortos     int `json:"mortos"`
	Duplicados int `json:"duplicados"`
	Orfaos     int `json:"orfaos"`
}

// Relatorio é o resultado completo de uma varredura.
type Relatorio struct {
	Raiz       string      `json:"raiz"`
	Resumo     Resumo      `json:"resumo"`
	Mortos     []Simbolo   `json:"mortos"`
	Duplicados []Duplicado `json:"duplicados"`
	Orfaos     []Orfao     `json:"orfaos"`
	Notas      []string    `json:"notas"`
}

type arquivo struct {
	rel    string // caminho relativo com barras /
	ling   string
	linhas []string
}

var extensoes = map[string]string{
	".go": "Go", ".js": "JavaScript", ".mjs": "JavaScript", ".cjs": "JavaScript",
	".jsx": "JavaScript", ".ts": "TypeScript", ".tsx": "TypeScript", ".py": "Python",
}

// Linguagem devolve a linguagem de um caminho, ou "" se não analisado.
func Linguagem(caminho string) string {
	return extensoes[strings.ToLower(filepath.Ext(caminho))]
}

var (
	reGoFunc   = regexp.MustCompile(`^func\s+(?:\([^)]*\)\s*)?([A-Za-z_]\w*)\s*\(`)
	reGoTipo   = regexp.MustCompile(`^type\s+([A-Za-z_]\w*)\b`)
	reGoVar    = regexp.MustCompile(`^(?:var|const)\s+([A-Za-z_]\w*)\b`)
	reJSFunc   = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?(?:async\s+)?function\s*\*?\s*([A-Za-z_$][\w$]*)\s*\(`)
	reJSClasse = regexp.MustCompile(`^(?:export\s+(?:default\s+)?)?class\s+([A-Za-z_$][\w$]*)\b`)
	reJSVar    = regexp.MustCompile(`^(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=\s*(?:async\s*)?(?:\(|function\b|[A-Za-z_$][\w$]*\s*=>)`)
	rePyDef    = regexp.MustCompile(`^(?:async\s+)?def\s+([A-Za-z_]\w*)\s*\(`)
	rePyClasse = regexp.MustCompile(`^class\s+([A-Za-z_]\w*)\b`)
)

func exportado(nome, ling string) bool {
	if ling == "Go" && nome != "" {
		r := []rune(nome)[0]
		return unicode.IsUpper(r)
	}
	return false
}

// SimbolosDe extrai as definições de um arquivo (heurística por regex).
func SimbolosDe(rel, ling string, linhas []string) []Simbolo {
	var out []Simbolo
	add := func(nome, tipo string, i int) {
		if nome == "main" || nome == "init" || strings.HasPrefix(nome, "Test") ||
			strings.HasPrefix(nome, "Benchmark") || strings.HasPrefix(nome, "Example") ||
			strings.HasPrefix(nome, "test_") || nome == "__init__" {
			return // pontos de entrada e testes não são "mortos"
		}
		out = append(out, Simbolo{
			Nome: nome, Tipo: tipo, Arquivo: rel, Linha: i + 1, Linguagem: ling,
			Exportado: exportado(nome, ling), Evidencia: recorta(linhas[i]),
		})
	}
	for i, linha := range linhas {
		t := strings.TrimSpace(linha)
		switch ling {
		case "Go":
			if m := reGoFunc.FindStringSubmatch(t); m != nil {
				add(m[1], "funcao", i)
			} else if m := reGoTipo.FindStringSubmatch(t); m != nil {
				add(m[1], "tipo", i)
			} else if m := reGoVar.FindStringSubmatch(t); m != nil {
				add(m[1], "variavel", i)
			}
		case "JavaScript", "TypeScript":
			if m := reJSFunc.FindStringSubmatch(t); m != nil {
				add(m[1], "funcao", i)
			} else if m := reJSClasse.FindStringSubmatch(t); m != nil {
				add(m[1], "classe", i)
			} else if m := reJSVar.FindStringSubmatch(t); m != nil {
				add(m[1], "variavel", i)
			}
		case "Python":
			// Só definições no nível do módulo (sem indentação):
			// métodos podem ser chamados via objeto, fora do alcance.
			if linha != t {
				continue
			}
			if m := rePyDef.FindStringSubmatch(t); m != nil {
				add(m[1], "funcao", i)
			} else if m := rePyClasse.FindStringSubmatch(t); m != nil {
				add(m[1], "classe", i)
			}
		}
	}
	return out
}

func recorta(s string) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) > maxEvidencia {
		return string([]rune(s)[:maxEvidencia]) + "…"
	}
	return s
}

// Normaliza uma linha para comparação de duplicação: apara espaços,
// colapsa sequências internas e descarta linhas triviais.
func Normaliza(linha string) string {
	t := strings.Join(strings.Fields(linha), " ")
	switch t {
	case "", "{", "}", "(", ")", "[", "]", "};", "});", "end", "else:", "try:", "pass":
		return ""
	}
	if strings.HasPrefix(t, "//") || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "*") {
		return ""
	}
	return t
}

func ehEntrada(rel string) bool {
	base := filepath.Base(rel)
	tronco := strings.TrimSuffix(base, filepath.Ext(base))
	switch tronco {
	case "main", "index", "app", "__main__", "mod", "lib", "setup", "conftest":
		return true
	}
	if strings.HasSuffix(tronco, "_test") || strings.HasPrefix(tronco, "test_") ||
		strings.HasSuffix(tronco, ".test") || strings.HasSuffix(tronco, ".spec") {
		return true
	}
	return false
}

func coletar(raiz string) ([]arquivo, error) {
	ign := map[string]bool{}
	for _, d := range strings.Split(diretoriosIgn, ",") {
		ign[d] = true
	}
	var arqs []arquivo
	err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != raiz && (ign[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		ling := Linguagem(p)
		if ling == "" {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > MaxBytesArq {
			return nil
		}
		dados, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		if strings.ContainsRune(string(dados), '\x00') {
			return nil // binário disfarçado
		}
		rel, _ := filepath.Rel(raiz, p)
		texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
		linhas := strings.Split(strings.TrimSuffix(texto, "\n"), "\n")
		arqs = append(arqs, arquivo{rel: filepath.ToSlash(rel), ling: ling, linhas: linhas})
		if len(arqs) > MaxArquivos {
			return fmt.Errorf("mais de %d arquivos analisáveis; aponte para uma subpasta", MaxArquivos)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(arqs, func(i, j int) bool { return arqs[i].rel < arqs[j].rel })
	return arqs, nil
}

var rePalavra = regexp.MustCompile(`[A-Za-z_$][\w$]*`)

// referencias conta ocorrências de cada palavra por arquivo:linha.
func referencias(arqs []arquivo) map[string][]Local {
	refs := map[string][]Local{}
	for _, a := range arqs {
		for i, linha := range a.linhas {
			vistos := map[string]bool{}
			for _, w := range rePalavra.FindAllString(linha, -1) {
				if !vistos[w] {
					vistos[w] = true
					refs[w] = append(refs[w], Local{a.rel, i + 1})
				}
			}
		}
	}
	return refs
}

// Analisa varre a pasta e devolve o relatório. Somente leitura.
func Analisa(raiz string) (Relatorio, error) {
	if strings.TrimSpace(raiz) == "" {
		return Relatorio{}, fmt.Errorf("informe a pasta a analisar")
	}
	info, err := os.Stat(raiz)
	if err != nil {
		return Relatorio{}, fmt.Errorf("pasta não encontrada: %s", raiz)
	}
	if !info.IsDir() {
		return Relatorio{}, fmt.Errorf("não é uma pasta: %s", raiz)
	}
	arqs, err := coletar(raiz)
	if err != nil {
		return Relatorio{}, err
	}
	if len(arqs) == 0 {
		return Relatorio{}, fmt.Errorf("nenhum arquivo Go/JS/TS/Python em %s", raiz)
	}
	refs := referencias(arqs)

	var simbolos []Simbolo
	porArquivo := map[string][]Simbolo{}
	totalLinhas := 0
	for _, a := range arqs {
		totalLinhas += len(a.linhas)
		ss := SimbolosDe(a.rel, a.ling, a.linhas)
		simbolos = append(simbolos, ss...)
		porArquivo[a.rel] = ss
	}

	// Mortos: nenhuma ocorrência fora da própria linha de definição.
	mortos := []Simbolo{}
	vivo := map[string]bool{} // arquivo -> tem símbolo referenciado
	for _, s := range simbolos {
		usos := 0
		for _, l := range refs[s.Nome] {
			if !(l.Arquivo == s.Arquivo && l.Linha == s.Linha) {
				usos++
			}
		}
		if usos == 0 {
			mortos = append(mortos, s)
		} else {
			vivo[s.Arquivo] = true
		}
	}
	sort.Slice(mortos, func(i, j int) bool {
		if mortos[i].Arquivo != mortos[j].Arquivo {
			return mortos[i].Arquivo < mortos[j].Arquivo
		}
		return mortos[i].Linha < mortos[j].Linha
	})

	dups := duplicados(arqs)
	orfaos := orfaos(arqs, refs, vivo, porArquivo)

	return Relatorio{
		Raiz: raiz,
		Resumo: Resumo{
			Arquivos: len(arqs), Linhas: totalLinhas, Simbolos: len(simbolos),
			Mortos: len(mortos), Duplicados: len(dups), Orfaos: len(orfaos),
		},
		Mortos: mortos, Duplicados: dups, Orfaos: orfaos,
		Notas: []string{
			"Heurística textual: referências em strings/comentários contam como uso; reflexão, injeção e chamadas dinâmicas não são vistas.",
			"Símbolos exportados de Go podem ser API pública de outro módulo — confira antes de podar.",
			"Nada foi apagado nem alterado: o Desbaste só marca os galhos com fita.",
		},
	}, nil
}

type linhaNorm struct {
	texto string
	linha int // 1-based no arquivo original
}

func duplicados(arqs []arquivo) []Duplicado {
	// Janelas de JanelaMinima linhas normalizadas, agrupadas por hash.
	type ocorrencia struct {
		arq string
		idx int // índice na lista normalizada do arquivo
	}
	norm := map[string][]linhaNorm{}
	grupos := map[string][]ocorrencia{}
	ordem := []string{}
	for _, a := range arqs {
		var ls []linhaNorm
		for i, l := range a.linhas {
			if n := Normaliza(l); n != "" {
				ls = append(ls, linhaNorm{n, i + 1})
			}
		}
		norm[a.rel] = ls
		for i := 0; i+JanelaMinima <= len(ls); i++ {
			var sb strings.Builder
			for _, ln := range ls[i : i+JanelaMinima] {
				sb.WriteString(ln.texto)
				sb.WriteByte('\n')
			}
			h := sha256.Sum256([]byte(sb.String()))
			chave := hex.EncodeToString(h[:])
			if _, ok := grupos[chave]; !ok {
				ordem = append(ordem, chave)
			}
			grupos[chave] = append(grupos[chave], ocorrencia{a.rel, i})
		}
	}
	// Candidatos em ordem de primeira ocorrência: a janela mais cedo de
	// um bloco é a maximal; as deslocadas são absorvidas por ela.
	sort.Slice(ordem, func(i, j int) bool {
		a, b := grupos[ordem[i]][0], grupos[ordem[j]][0]
		if a.arq != b.arq {
			return a.arq < b.arq
		}
		if a.idx != b.idx {
			return a.idx < b.idx
		}
		return ordem[i] < ordem[j]
	})

	out := []Duplicado{}
	// Um grupo que é só o anterior deslocado de uma linha é o mesmo
	// bloco; ele é absorvido pela extensão do bloco já aceito.
	type aceito struct {
		locais []ocorrencia
		fim    int // deslocamento final (exclusivo) a partir do início
	}
	var aceitos []aceito
	for _, chave := range ordem {
		ocs := grupos[chave]
		// Remove ocorrências sobrepostas no mesmo arquivo.
		var limpas []ocorrencia
		for _, oc := range ocs {
			sobrepoe := false
			for _, o := range limpas {
				if o.arq == oc.arq && oc.idx < o.idx+JanelaMinima && o.idx < oc.idx+JanelaMinima {
					sobrepoe = true
				}
			}
			if !sobrepoe {
				limpas = append(limpas, oc)
			}
		}
		if len(limpas) < 2 {
			continue
		}
		absorvido := false
		for _, ac := range aceitos {
			if len(ac.locais) != len(limpas) {
				continue
			}
			mesmo := true
			for i := range limpas {
				if limpas[i].arq != ac.locais[i].arq ||
					limpas[i].idx < ac.locais[i].idx || limpas[i].idx >= ac.locais[i].idx+ac.fim {
					mesmo = false
				}
			}
			if mesmo {
				absorvido = true
			}
		}
		if absorvido {
			continue
		}
		// Estende o bloco enquanto todas as ocorrências concordam.
		ext := JanelaMinima
		for {
			ok := true
			var prox string
			for i, oc := range limpas {
				ls := norm[oc.arq]
				if oc.idx+ext >= len(ls) {
					ok = false
					break
				}
				if i == 0 {
					prox = ls[oc.idx+ext].texto
				} else if ls[oc.idx+ext].texto != prox {
					ok = false
					break
				}
			}
			if !ok {
				break
			}
			ext++
		}
		aceitos = append(aceitos, aceito{limpas, ext})
		locais := make([]Local, len(limpas))
		for i, oc := range limpas {
			locais[i] = Local{oc.arq, norm[oc.arq][oc.idx].linha}
		}
		sort.Slice(locais, func(i, j int) bool {
			if locais[i].Arquivo != locais[j].Arquivo {
				return locais[i].Arquivo < locais[j].Arquivo
			}
			return locais[i].Linha < locais[j].Linha
		})
		out = append(out, Duplicado{
			Hash: chave[:12], Linhas: ext, Locais: locais,
			Evidencia: recorta(norm[limpas[0].arq][limpas[0].idx].texto),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Locais[0].Arquivo != out[j].Locais[0].Arquivo {
			return out[i].Locais[0].Arquivo < out[j].Locais[0].Arquivo
		}
		return out[i].Locais[0].Linha < out[j].Locais[0].Linha
	})
	return out
}

func orfaos(arqs []arquivo, refs map[string][]Local, vivo map[string]bool, porArquivo map[string][]Simbolo) []Orfao {
	out := []Orfao{}
	for _, a := range arqs {
		if ehEntrada(a.rel) || vivo[a.rel] {
			continue
		}
		base := filepath.Base(a.rel)
		tronco := strings.TrimSuffix(base, filepath.Ext(base))
		mencionado := false
		for _, l := range refs[tronco] {
			if l.Arquivo != a.rel {
				mencionado = true
			}
		}
		// Import por caminho ("./solto", "pkg.orfa") também menciona o tronco.
		if mencionado {
			continue
		}
		motivo := "tronco do nome nunca mencionado em outro arquivo e nenhum símbolo referenciado"
		if len(porArquivo[a.rel]) == 0 {
			motivo = "sem símbolos definidos, tronco do nome nunca mencionado em outro arquivo"
		}
		out = append(out, Orfao{Arquivo: a.rel, Linhas: len(a.linhas), Motivo: motivo})
	}
	return out
}
