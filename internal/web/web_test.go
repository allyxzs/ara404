package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ara404/internal/desbaste"
)

func pede(t *testing.T, metodo, caminho, corpo string) *httptest.ResponseRecorder {
	t.Helper()
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, req)
	return rec
}

func TestPagina(t *testing.T) {
	rec := pede(t, "GET", "/", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	corpo := rec.Body.String()
	for _, trecho := range []string{"ARA 404 Desbaste", "Marcar antes de podar",
		"nada é apagado", "/api/scan", "/api/demo", "galhos secos"} {
		if !strings.Contains(corpo, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Errorf("Content-Type = %q", ct)
	}
}

func TestSaude(t *testing.T) {
	rec := pede(t, "GET", "/api/health", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var dados map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &dados); err != nil {
		t.Fatal(err)
	}
	if dados["ok"] != true || dados["apaga"] != false || dados["rede"] != false {
		t.Errorf("health = %v", dados)
	}
}

func TestDemoAPI(t *testing.T) {
	rec := pede(t, "GET", "/api/demo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var rel desbaste.Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if rel.Resumo.Mortos != 5 || rel.Resumo.Duplicados != 1 || rel.Resumo.Orfaos != 3 {
		t.Errorf("resumo = %+v", rel.Resumo)
	}
}

func TestScanPOST(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.go"),
		[]byte("package x\n\nfunc morto() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	corpo, _ := json.Marshal(map[string]string{"path": dir})
	rec := pede(t, "POST", "/api/scan", string(corpo))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d corpo=%s", rec.Code, rec.Body)
	}
	var rel desbaste.Relatorio
	if err := json.Unmarshal(rec.Body.Bytes(), &rel); err != nil {
		t.Fatal(err)
	}
	if len(rel.Mortos) != 1 || rel.Mortos[0].Nome != "morto" {
		t.Errorf("mortos = %+v", rel.Mortos)
	}
}

func TestScanGET(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.py"),
		[]byte("def morto():\n    pass\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := pede(t, "GET", "/api/scan?path="+dir, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d corpo=%s", rec.Code, rec.Body)
	}
}

func TestScanErros400(t *testing.T) {
	casos := []struct{ metodo, caminho, corpo string }{
		{"POST", "/api/scan", "{json quebrado"},
		{"POST", "/api/scan", "{}"},
		{"POST", "/api/scan", `{"path": "/pasta/que/nao/existe-404"}`},
		{"GET", "/api/scan", ""},
		{"GET", "/api/scan?path=/pasta/que/nao/existe-404", ""},
	}
	for _, c := range casos {
		rec := pede(t, c.metodo, c.caminho, c.corpo)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s %s %q: status = %d, esperado 400", c.metodo, c.caminho, c.corpo, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "erro") {
			t.Errorf("%s %s: corpo sem erro: %s", c.metodo, c.caminho, rec.Body)
		}
	}
}

func TestNaoEncontrado404(t *testing.T) {
	for _, caminho := range []string{"/nada", "/api/apagar", "/api/scan/extra"} {
		rec := pede(t, "GET", caminho, "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: status = %d, esperado 404", caminho, rec.Code)
		}
	}
}

func TestMetodoNaoPermitido405(t *testing.T) {
	casos := []struct{ metodo, caminho string }{
		{"POST", "/"},
		{"DELETE", "/api/scan"},
		{"PUT", "/api/demo"},
		{"POST", "/api/health"},
		{"DELETE", "/api/demo"},
	}
	for _, c := range casos {
		rec := pede(t, c.metodo, c.caminho, "")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: status = %d, esperado 405", c.metodo, c.caminho, rec.Code)
		}
		if rec.Header().Get("Allow") == "" {
			t.Errorf("%s %s: sem cabeçalho Allow", c.metodo, c.caminho)
		}
	}
}
