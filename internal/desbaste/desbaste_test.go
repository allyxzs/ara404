package desbaste

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escreve(t *testing.T, dir, nome, conteudo string) {
	t.Helper()
	caminho := filepath.Join(dir, nome)
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func nomesMortos(r Relatorio) map[string]Simbolo {
	m := map[string]Simbolo{}
	for _, s := range r.Mortos {
		m[s.Nome] = s
	}
	return m
}

func TestDemoDeterministica(t *testing.T) {
	a, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	if Formata(a) != Formata(b) {
		t.Fatal("demo não é determinística")
	}
	if a.Raiz != "exemplo embutido" {
		t.Fatalf("raiz = %q", a.Raiz)
	}
	esperado := Resumo{Arquivos: 7, Linhas: 59, Simbolos: 9, Mortos: 5, Duplicados: 1, Orfaos: 3}
	if a.Resumo != esperado {
		t.Fatalf("resumo = %+v, esperado %+v", a.Resumo, esperado)
	}
	mortos := nomesMortos(a)
	for _, nome := range []string{"podaAntiga", "galhoSecoGo", "colheitaCopiada", "muda_abandonada", "enxertoEsquecido"} {
		if _, ok := mortos[nome]; !ok {
			t.Errorf("morto esperado ausente: %s", nome)
		}
	}
	for _, nome := range []string{"colheita", "saudacao", "rega", "rega_py", "main"} {
		if _, ok := mortos[nome]; ok {
			t.Errorf("símbolo vivo marcado como morto: %s", nome)
		}
	}
	if s := mortos["galhoSecoGo"]; s.Arquivo != "colheita.go" || s.Linha != 18 || s.Linguagem != "Go" {
		t.Errorf("evidência galhoSecoGo = %+v", s)
	}
	if s := mortos["muda_abandonada"]; s.Arquivo != "orfa.py" || s.Linha != 1 {
		t.Errorf("evidência muda_abandonada = %+v", s)
	}
	d := a.Duplicados[0]
	if d.Linhas != 8 || len(d.Locais) != 2 || d.Hash != "e16c4d0aa6f4" {
		t.Errorf("duplicado = %+v", d)
	}
	if d.Locais[0] != (Local{"colheita.go", 4}) || d.Locais[1] != (Local{"copia.go", 4}) {
		t.Errorf("locais = %+v", d.Locais)
	}
	orfaos := map[string]bool{}
	for _, o := range a.Orfaos {
		orfaos[o.Arquivo] = true
	}
	for _, nome := range []string{"copia.go", "orfa.py", "solto.js"} {
		if !orfaos[nome] {
			t.Errorf("órfão esperado ausente: %s", nome)
		}
	}
	for _, nome := range []string{"main.go", "app.js", "colheita.go", "util.py"} {
		if orfaos[nome] {
			t.Errorf("arquivo vivo marcado como órfão: %s", nome)
		}
	}
	if len(a.Notas) != 3 {
		t.Errorf("notas = %d", len(a.Notas))
	}
}

func TestSimbolosGo(t *testing.T) {
	linhas := strings.Split("package x\n\nfunc usado() {}\nfunc (s S) metodo() {}\ntype S struct{}\nvar contador int\nconst limite = 3\nfunc main() {}\nfunc TestAlgo(t *testing.T) {}\n", "\n")
	ss := SimbolosDe("a.go", "Go", linhas)
	if len(ss) != 5 {
		t.Fatalf("símbolos = %+v", ss)
	}
	if ss[0].Nome != "usado" || ss[0].Tipo != "funcao" || ss[0].Linha != 3 {
		t.Errorf("ss[0] = %+v", ss[0])
	}
	if ss[1].Nome != "metodo" {
		t.Errorf("método com receptor = %+v", ss[1])
	}
	if ss[2].Nome != "S" || ss[2].Tipo != "tipo" || !ss[2].Exportado {
		t.Errorf("tipo exportado = %+v", ss[2])
	}
	if ss[3].Tipo != "variavel" || ss[4].Nome != "limite" {
		t.Errorf("var/const = %+v %+v", ss[3], ss[4])
	}
}

func TestSimbolosJS(t *testing.T) {
	linhas := []string{
		"export function colhe() {}",
		"class Pomar {}",
		"const rega = (x) => x;",
		"let total = 3;",
		"async function busca() {}",
		"export default class Cerca {}",
	}
	ss := SimbolosDe("a.ts", "TypeScript", linhas)
	if len(ss) != 5 {
		t.Fatalf("símbolos = %+v", ss)
	}
	esperados := []string{"colhe", "Pomar", "rega", "busca", "Cerca"}
	for i, nome := range esperados {
		if ss[i].Nome != nome {
			t.Errorf("ss[%d] = %s, esperado %s", i, ss[i].Nome, nome)
		}
	}
	if ss[1].Tipo != "classe" || ss[2].Tipo != "variavel" {
		t.Errorf("tipos = %+v", ss)
	}
}

func TestSimbolosPython(t *testing.T) {
	linhas := []string{
		"def colhe():",
		"    pass",
		"class Pomar:",
		"    def metodo(self):",
		"        pass",
		"async def busca():",
		"    pass",
		"def test_colhe():",
		"    pass",
	}
	ss := SimbolosDe("a.py", "Python", linhas)
	if len(ss) != 3 {
		t.Fatalf("símbolos = %+v", ss)
	}
	if ss[0].Nome != "colhe" || ss[1].Nome != "Pomar" || ss[1].Tipo != "classe" || ss[2].Nome != "busca" {
		t.Errorf("símbolos = %+v", ss)
	}
}

func TestNormaliza(t *testing.T) {
	casos := map[string]string{
		"  total   :=   a + b  ": "total := a + b",
		"":                       "",
		"  }":                    "",
		"// comentário":          "",
		"# comentário":           "",
		"return x":               "return x",
	}
	for entrada, esperado := range casos {
		if got := Normaliza(entrada); got != esperado {
			t.Errorf("Normaliza(%q) = %q, esperado %q", entrada, got, esperado)
		}
	}
}

func TestAnalisaErros(t *testing.T) {
	if _, err := Analisa(""); err == nil {
		t.Error("pasta vazia deveria falhar")
	}
	if _, err := Analisa(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Error("pasta inexistente deveria falhar")
	}
	dir := t.TempDir()
	escreve(t, dir, "leia.txt", "sem código\n")
	if _, err := Analisa(dir); err == nil {
		t.Error("pasta sem código analisável deveria falhar")
	}
	arquivo := filepath.Join(dir, "leia.txt")
	if _, err := Analisa(arquivo); err == nil {
		t.Error("arquivo no lugar de pasta deveria falhar")
	}
}

func TestAnalisaIgnoraVendorEGit(t *testing.T) {
	dir := t.TempDir()
	escreve(t, dir, "main.go", "package x\n\nfunc main() { vivo() }\n")
	escreve(t, dir, "vivo.go", "package x\n\nfunc vivo() {}\n")
	escreve(t, dir, "vendor/lib.go", "package lib\n\nfunc mortoVendor() {}\n")
	escreve(t, dir, ".git/oculto.go", "package git\n\nfunc mortoGit() {}\n")
	escreve(t, dir, "node_modules/pacote.js", "function mortoNode() {}\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Arquivos != 2 || r.Resumo.Mortos != 0 || r.Resumo.Orfaos != 0 {
		t.Fatalf("resumo = %+v mortos=%+v orfaos=%+v", r.Resumo, r.Mortos, r.Orfaos)
	}
}

func TestReferenciaEmStringContaComoUso(t *testing.T) {
	// Limitação declarada: a heurística textual vê a string como uso.
	dir := t.TempDir()
	escreve(t, dir, "main.go", "package x\n\nfunc main() { _ = \"galho\" }\n")
	escreve(t, dir, "galho.go", "package x\n\nfunc galho() {}\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Mortos != 0 {
		t.Fatalf("mortos = %+v", r.Mortos)
	}
}

func TestDuplicadoCurtoNaoConta(t *testing.T) {
	dir := t.TempDir()
	bloco := "a := 1\nb := 2\nc := 3\n"
	escreve(t, dir, "main.go", "package x\n\nfunc main() {\n"+bloco+"}\n")
	escreve(t, dir, "outro.go", "package x\n\nfunc outro() {\n"+bloco+"}\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Duplicados != 0 {
		t.Fatalf("duplicados = %+v", r.Duplicados)
	}
}

func TestDuplicadoMesmoArquivo(t *testing.T) {
	dir := t.TempDir()
	bloco := "\tx1 := 1\n\tx2 := 2\n\tx3 := 3\n\tx4 := 4\n\tx5 := 5\n\tx6 := 6\n"
	escreve(t, dir, "main.go", "package x\n\nfunc a() {\n"+bloco+"}\n\nfunc b() {\n"+bloco+"}\n\nfunc main() { a(); b() }\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Duplicados != 1 || r.Duplicados[0].Linhas != 6 {
		t.Fatalf("duplicados = %+v", r.Duplicados)
	}
}

func TestOrfaoImportadoNaoEhOrfao(t *testing.T) {
	dir := t.TempDir()
	escreve(t, dir, "index.js", "import { colhe } from './colheita.js';\nconsole.log(colhe());\n")
	escreve(t, dir, "colheita.js", "export function colhe() { return 1; }\n")
	escreve(t, dir, "esquecido.js", "function ninguemChama() { return 2; }\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Orfaos != 1 || r.Orfaos[0].Arquivo != "esquecido.js" {
		t.Fatalf("órfãos = %+v", r.Orfaos)
	}
	if _, ok := nomesMortos(r)["ninguemChama"]; !ok {
		t.Fatalf("mortos = %+v", r.Mortos)
	}
}

func TestEntradaETesteNuncaOrfaos(t *testing.T) {
	dir := t.TempDir()
	escreve(t, dir, "main.py", "print('oi')\n")
	escreve(t, dir, "test_pomar.py", "def test_algo():\n    assert True\n")
	escreve(t, dir, "pomar_test.go", "package x\n\nfunc ajudante() {}\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if r.Resumo.Orfaos != 0 {
		t.Fatalf("órfãos = %+v", r.Orfaos)
	}
}

func TestExportadoMarcado(t *testing.T) {
	dir := t.TempDir()
	escreve(t, dir, "api.go", "package x\n\nfunc ColhePublico() {}\n")
	r, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Mortos) != 1 || !r.Mortos[0].Exportado {
		t.Fatalf("mortos = %+v", r.Mortos)
	}
	if !strings.Contains(Formata(r), "pode ser API pública") {
		t.Fatal("formato deveria avisar sobre exportado")
	}
}

func TestJSONEFormato(t *testing.T) {
	r, err := Demo()
	if err != nil {
		t.Fatal(err)
	}
	dados, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var volta Relatorio
	if err := json.Unmarshal(dados, &volta); err != nil {
		t.Fatal(err)
	}
	if volta.Resumo != r.Resumo || len(volta.Mortos) != 5 {
		t.Fatalf("volta = %+v", volta.Resumo)
	}
	texto := Formata(r)
	for _, trecho := range []string{"GALHOS SECOS", "BLOCOS DUPLICADOS", "ARQUIVOS ÓRFÃOS",
		"colheita.go:18", "copia.go:4", "solto.js", "Nada foi apagado"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("formato sem %q", trecho)
		}
	}
	// Listas vazias viram [] no JSON, nunca null.
	dir := t.TempDir()
	escreve(t, dir, "main.go", "package x\n\nfunc main() {}\n")
	limpo, err := Analisa(dir)
	if err != nil {
		t.Fatal(err)
	}
	dados, _ = json.Marshal(limpo)
	if strings.Contains(string(dados), "null") {
		t.Errorf("JSON com null: %s", dados)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, err := Grafico()
	if err != nil {
		t.Fatal(err)
	}
	b, err := Grafico()
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatal("grafico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "ARA 404 Desbaste", "galhos secos", ">5<", ">3<", "</svg>"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("grafico sem %q", trecho)
		}
	}
}

func TestLinguagem(t *testing.T) {
	casos := map[string]string{
		"a.go": "Go", "a.JS": "JavaScript", "a.tsx": "TypeScript",
		"a.py": "Python", "a.rs": "", "README.md": "",
	}
	for caminho, esperado := range casos {
		if got := Linguagem(caminho); got != esperado {
			t.Errorf("Linguagem(%q) = %q, esperado %q", caminho, got, esperado)
		}
	}
}

func TestNaoAlteraArquivos(t *testing.T) {
	dir := t.TempDir()
	conteudo := "package x\n\nfunc morto() {}\n"
	escreve(t, dir, "a.go", conteudo)
	antes, _ := os.Stat(filepath.Join(dir, "a.go"))
	if _, err := Analisa(dir); err != nil {
		t.Fatal(err)
	}
	depois, _ := os.Stat(filepath.Join(dir, "a.go"))
	dados, _ := os.ReadFile(filepath.Join(dir, "a.go"))
	if string(dados) != conteudo || !antes.ModTime().Equal(depois.ModTime()) {
		t.Fatal("a análise alterou o arquivo")
	}
	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 1 {
		t.Fatalf("a análise criou arquivos: %v", entradas)
	}
}
