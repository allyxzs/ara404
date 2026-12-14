// Pacote web serve a interface local do Desbaste: um caderno de poda
// de pomar, só em 127.0.0.1, sem rede externa e sem apagar nada.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"ara404/internal/desbaste"
)

// Handler monta as rotas da interface e da API JSON.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", pagina)
	mux.HandleFunc("/api/health", saude)
	mux.HandleFunc("/api/demo", demo)
	mux.HandleFunc("/api/scan", scan)
	return mux
}

func jsonResp(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func erro(w http.ResponseWriter, status int, msg string) {
	jsonResp(w, status, map[string]string{"erro": msg})
}

func metodo(w http.ResponseWriter, r *http.Request, permitido string) bool {
	if r.Method != permitido {
		w.Header().Set("Allow", permitido)
		erro(w, http.StatusMethodNotAllowed, "método não permitido; use "+permitido)
		return false
	}
	return true
}

func saude(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	jsonResp(w, http.StatusOK, map[string]any{
		"ok": true, "agente": "ARA 404 Desbaste", "porta": 4040,
		"apaga": false, "rede": false,
	})
}

func demo(w http.ResponseWriter, r *http.Request) {
	if !metodo(w, r, http.MethodGet) {
		return
	}
	rel, err := desbaste.Demo()
	if err != nil {
		erro(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonResp(w, http.StatusOK, rel)
}

func scan(w http.ResponseWriter, r *http.Request) {
	var caminho string
	switch r.Method {
	case http.MethodGet:
		caminho = r.URL.Query().Get("path")
	case http.MethodPost:
		var corpo struct {
			Path  string `json:"path"`
			Pasta string `json:"pasta"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		if err := dec.Decode(&corpo); err != nil {
			erro(w, http.StatusBadRequest, "JSON inválido: envie {\"path\": \"/pasta\"}")
			return
		}
		caminho = corpo.Path
		if caminho == "" {
			caminho = corpo.Pasta
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		erro(w, http.StatusMethodNotAllowed, "método não permitido; use GET ou POST")
		return
	}
	if strings.TrimSpace(caminho) == "" {
		erro(w, http.StatusBadRequest, "informe a pasta em \"path\"")
		return
	}
	rel, err := desbaste.Analisa(caminho)
	if err != nil {
		erro(w, http.StatusBadRequest, err.Error())
		return
	}
	jsonResp(w, http.StatusOK, rel)
}

func pagina(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		erro(w, http.StatusNotFound, "rota não encontrada")
		return
	}
	if !metodo(w, r, http.MethodGet) {
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, paginaHTML)
}

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 404 Desbaste — marcar antes de podar</title>
<style>
  :root{--papel:#f7f1df;--tinta:#3c2f1d;--verde:#4a6b2f;--verde2:#7a9a4e;
        --madeira:#8a5a33;--fita:#e4572e;--linha:#d8c9a3;--cartao:#fffdf4}
  *{box-sizing:border-box}
  body{margin:0;background:var(--papel);color:var(--tinta);
       font-family:Georgia,'Times New Roman',serif}
  header{border-bottom:3px double var(--madeira);padding:26px 5vw 18px;
         display:flex;gap:18px;align-items:center;flex-wrap:wrap}
  header svg{flex:0 0 auto}
  h1{margin:0;font-size:34px;letter-spacing:.5px}
  h1 small{display:block;font-size:15px;font-style:italic;color:var(--verde);margin-top:4px}
  .selo{margin-left:auto;border:1.5px solid var(--verde);color:var(--verde);
        padding:6px 12px;border-radius:999px;font-size:13px;transform:rotate(-2deg)}
  main{padding:22px 5vw 40px;max-width:1060px;margin:0 auto}
  .ficha{background:var(--cartao);border:1px solid var(--linha);border-radius:6px;
         padding:18px 20px;box-shadow:2px 3px 0 rgba(138,90,51,.18)}
  label{font-size:14px;font-style:italic;color:#6b5a3e}
  .linha-form{display:flex;gap:10px;margin-top:8px;flex-wrap:wrap}
  input{flex:1 1 340px;padding:11px 12px;font:15px ui-monospace,Menlo,monospace;
        border:1px solid var(--madeira);border-radius:4px;background:#fff;color:var(--tinta)}
  button{padding:11px 18px;font:600 15px Georgia,serif;border-radius:4px;cursor:pointer;
         border:1px solid var(--verde);background:var(--verde);color:#fff}
  button.secundario{background:transparent;color:var(--verde)}
  button:hover{filter:brightness(1.08)}
  .resumo{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));
          gap:12px;margin:20px 0}
  .cartao{background:var(--cartao);border:1px solid var(--linha);border-top:5px solid var(--verde2);
          border-radius:6px;padding:14px 16px;position:relative}
  .cartao.seco{border-top-color:var(--fita)} .cartao.dup{border-top-color:#c98a2d}
  .cartao.orf{border-top-color:var(--madeira)}
  .cartao b{font-size:32px;display:block;line-height:1}
  .cartao span{font-size:13px;font-style:italic;color:#6b5a3e}
  h2{font-size:21px;margin:28px 0 10px;border-bottom:1px solid var(--linha);padding-bottom:6px}
  ul{list-style:none;margin:0;padding:0}
  li{background:var(--cartao);border:1px solid var(--linha);border-radius:5px;
     padding:11px 14px 11px 18px;margin:9px 0;position:relative}
  li::before{content:"";position:absolute;left:-7px;top:12px;width:26px;height:11px;
     background:var(--fita);opacity:.88;transform:rotate(-24deg);border-radius:2px}
  li.dup::before{background:#c98a2d} li.orf::before{background:var(--madeira)}
  code{font:13.5px ui-monospace,Menlo,monospace;background:#f1e8cf;
       padding:1px 5px;border-radius:3px;word-break:break-all}
  .ev{display:block;margin-top:5px;color:#6b5a3e;font-size:13.5px}
  .vazio{font-style:italic;color:var(--verde)}
  .nota{font-size:13.5px;color:#6b5a3e;line-height:1.55}
  #erro{display:none;background:#fbe9e2;border:1px solid var(--fita);color:#8a2f10;
        border-radius:5px;padding:12px 16px;margin-top:16px}
  footer{padding:18px 5vw 30px;font-size:13px;color:#6b5a3e;
         border-top:1px solid var(--linha);text-align:center;font-style:italic}
</style>
</head>
<body>
<header>
  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true">
    <path d="M32 58 C30 40 30 26 32 10" stroke="#8a5a33" stroke-width="5" fill="none" stroke-linecap="round"/>
    <path d="M32 34 C22 30 15 22 13 12" stroke="#8a5a33" stroke-width="4" fill="none" stroke-linecap="round"/>
    <path d="M32 26 C42 22 49 15 51 6" stroke="#a97c50" stroke-width="4" fill="none" stroke-linecap="round"/>
    <ellipse cx="12" cy="10" rx="7" ry="4.5" fill="#7a9a4e" transform="rotate(-38 12 10)"/>
    <ellipse cx="53" cy="6" rx="7" ry="4.5" fill="#4a6b2f" transform="rotate(-30 53 6)"/>
    <rect x="40" y="16" width="17" height="7" rx="2" fill="#e4572e" transform="rotate(28 48 19)"/>
  </svg>
  <h1>ARA 404 Desbaste<small>Marcar antes de podar — código morto, duplicação e órfãos, com evidência</small></h1>
  <span class="selo">só leitura · nada é apagado</span>
</header>
<main>
  <section class="ficha">
    <label for="pasta">Pasta do pomar (caminho local, nesta máquina)</label>
    <div class="linha-form">
      <input id="pasta" type="text" placeholder="/home/voce/projeto" autocomplete="off" spellcheck="false">
      <button id="analisar" type="button">Marcar os galhos</button>
      <button id="demo" type="button" class="secundario">Ver a demo</button>
    </div>
    <p class="nota">Varre Go, JavaScript, TypeScript e Python só nesta máquina (127.0.0.1),
    sem rede. A análise é uma heurística textual declarada: ela marca candidatos com
    arquivo:linha para você conferir — a tesoura continua sendo sua.</p>
    <div id="erro" role="alert"></div>
  </section>
  <section id="resultado" aria-live="polite"></section>
</main>
<footer>ARA 404 Desbaste · família 4xx — ferramentas locais e privadas · o galho marcado com fita laranja é candidato, não sentença</footer>
<script>
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));

function mostra(r){
  $("erro").style.display = "none";
  const res = r.resumo;
  let h = '<div class="resumo">'
    + cartao("", res.arquivos, "arquivos · " + res.linhas + " linhas")
    + cartao("", res.simbolos, "símbolos definidos")
    + cartao("seco", res.mortos, "galhos secos (sem referência)")
    + cartao("dup", res.duplicados, "blocos duplicados")
    + cartao("orf", res.orfaos, "arquivos órfãos")
    + "</div><p class=\"nota\">Raiz analisada: <code>" + esc(r.raiz) + "</code></p>";

  h += "<h2>Galhos secos — símbolos sem referência</h2>";
  h += r.mortos.length ? "<ul>" + r.mortos.map(m =>
      "<li><code>" + esc(m.arquivo) + ":" + m.linha + "</code> <b>" + esc(m.nome) + "</b> · "
      + esc(m.tipo) + " (" + esc(m.linguagem) + ")"
      + (m.exportado ? " · <em>exportado: pode ser API pública</em>" : "")
      + '<span class="ev">' + esc(m.evidencia) + "</span></li>").join("") + "</ul>"
    : '<p class="vazio">Nenhum galho seco: tudo que foi definido é referenciado.</p>';

  h += "<h2>Blocos duplicados</h2>";
  h += r.duplicados.length ? "<ul>" + r.duplicados.map(d =>
      '<li class="dup"><b>' + d.linhas + " linhas</b> · hash <code>" + esc(d.hash) + "</code> · "
      + d.locais.map(l => "<code>" + esc(l.arquivo) + ":" + l.linha + "</code>").join(" = ")
      + '<span class="ev">' + esc(d.evidencia) + "</span></li>").join("") + "</ul>"
    : '<p class="vazio">Nenhum bloco repetido acima do mínimo de 6 linhas normalizadas.</p>';

  h += "<h2>Arquivos órfãos</h2>";
  h += r.orfaos.length ? "<ul>" + r.orfaos.map(o =>
      '<li class="orf"><code>' + esc(o.arquivo) + "</code> · " + o.linhas + " linhas"
      + '<span class="ev">' + esc(o.motivo) + "</span></li>").join("") + "</ul>"
    : '<p class="vazio">Nenhum órfão: todo arquivo é alcançado por alguém.</p>';

  h += '<h2>Notas da poda</h2><ul>' + r.notas.map(n =>
      '<li class="orf">' + esc(n) + "</li>").join("") + "</ul>";
  $("resultado").innerHTML = h;
}
function cartao(classe, valor, rotulo){
  return '<div class="cartao ' + classe + '"><b>' + valor + "</b><span>" + rotulo + "</span></div>";
}
async function chama(url, opcoes){
  try{
    const resp = await fetch(url, opcoes);
    const dados = await resp.json();
    if(!resp.ok) throw new Error(dados.erro || ("HTTP " + resp.status));
    mostra(dados);
  }catch(e){
    const caixa = $("erro");
    caixa.textContent = "Não deu para marcar: " + e.message;
    caixa.style.display = "block";
  }
}
$("analisar").addEventListener("click", () => {
  const pasta = $("pasta").value.trim();
  if(!pasta){ $("pasta").focus(); return; }
  chama("/api/scan", {method:"POST", headers:{"Content-Type":"application/json"},
                      body: JSON.stringify({path: pasta})});
});
$("pasta").addEventListener("keydown", e => { if(e.key === "Enter") $("analisar").click(); });
$("demo").addEventListener("click", () => chama("/api/demo"));
chama("/api/demo");
</script>
</body>
</html>
`
