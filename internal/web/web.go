// Pacote web serve a interface local do Desbaste: um pomar em poda
// (árvore no centro, fitas vermelhas nos galhos secos, etiquetas de
// papel amarradas com barbante), só em 127.0.0.1, sem rede externa
// e sem apagar nada.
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
  :root{--tinta:#33240f;--madeira:#7c4a21;--madeira2:#9a6535;--madeira3:#5d3717;
        --verde:#3f6526;--fita:#c1272d;--papel:#fff8e2;--barbante:#8a6d3b}
  *{box-sizing:border-box}
  body{margin:0;color:var(--tinta);font-family:Georgia,'Times New Roman',serif;
       background:linear-gradient(180deg,#a8d8ee 0,#cdeef7 30%,#eaf7dc 58%,#cfe3a4 78%,#9fbf6d 100%);
       min-height:100vh;overflow-x:hidden}
  /* sol e nuvens do céu do pomar */
  .sol{position:fixed;top:34px;right:6vw;width:74px;height:74px;border-radius:50%;
       background:#ffe58a;box-shadow:0 0 0 14px rgba(255,229,138,.35),0 0 60px 30px rgba(255,229,138,.45);
       pointer-events:none}
  .nuvem{position:fixed;background:rgba(255,255,255,.88);border-radius:999px;pointer-events:none}
  .nuvem::before,.nuvem::after{content:"";position:absolute;background:inherit;border-radius:50%}
  .n1{top:56px;left:5vw;width:150px;height:36px}.n1::before{width:64px;height:64px;left:24px;top:-30px}
  .n1::after{width:44px;height:44px;right:22px;top:-18px}
  .n2{top:128px;right:16vw;width:110px;height:28px;opacity:.75}
  .n2::before{width:48px;height:48px;left:18px;top:-22px}.n2::after{width:34px;height:34px;right:16px;top:-13px}
  /* placa de madeira pendurada por cordas */
  header{position:relative;z-index:3;text-align:center;padding:44px 16px 0}
  .placa{display:inline-block;position:relative;transform:rotate(-1.2deg);
         background:repeating-linear-gradient(180deg,#a06a38 0 34px,#96622f 34px 36px);
         border:3px solid var(--madeira3);border-radius:8px;padding:16px 34px 14px;
         box-shadow:0 10px 22px rgba(60,40,10,.35),inset 0 0 0 2px rgba(255,235,190,.25)}
  .placa::before,.placa::after{content:"";position:absolute;top:-46px;width:3px;height:46px;
         background:repeating-linear-gradient(180deg,var(--barbante) 0 5px,#6e5527 5px 10px)}
  .placa::before{left:44px;transform:rotate(9deg);transform-origin:bottom}
  .placa::after{right:44px;transform:rotate(-9deg);transform-origin:bottom}
  .prego{position:absolute;top:8px;width:9px;height:9px;border-radius:50%;
         background:radial-gradient(circle at 35% 35%,#e8e8e8,#6d6d6d)}
  .prego.e{left:10px}.prego.d{right:10px}
  h1{margin:0;font-size:clamp(28px,4.6vw,42px);letter-spacing:.5px;color:#fff3d6;
     text-shadow:0 2px 0 rgba(60,35,5,.65)}
  h1 small{display:block;font-size:clamp(13px,2vw,16px);font-style:italic;font-weight:normal;
           color:#ffe9b8;margin-top:5px;text-shadow:0 1px 0 rgba(60,35,5,.6)}
  .selo{display:inline-block;margin-top:12px;background:var(--papel);color:var(--verde);
        border:1.5px dashed var(--verde);padding:5px 14px;border-radius:3px;font-size:13.5px;
        transform:rotate(1.4deg);box-shadow:0 3px 8px rgba(60,40,10,.25)}
  main{position:relative;z-index:2;max-width:1160px;margin:0 auto;padding:0 16px 10px}
  /* a árvore ocupa o centro da cena */
  .pomar{margin-top:-8px}
  #arvore{display:block;width:100%;height:auto;max-height:74vh;margin:0 auto}
  .fita-grupo{transform-origin:center}
  /* caixote de madeira com o formulário, encostado no tronco */
  .caixote{position:relative;z-index:4;max-width:860px;margin:-64px auto 0;
           background:repeating-linear-gradient(180deg,#b07c44 0 30px,#8a5a2b 30px 33px);
           border:3px solid var(--madeira3);border-radius:6px;padding:18px 22px 16px;
           box-shadow:0 14px 26px rgba(60,40,10,.35)}
  .caixote::before,.caixote::after{content:"";position:absolute;top:0;bottom:0;width:14px;
           background:rgba(93,55,23,.55)}
  .caixote::before{left:16px}.caixote::after{right:16px}
  label{font-size:15px;font-style:italic;color:#fff3d6;text-shadow:0 1px 0 rgba(60,35,5,.7)}
  .linha-form{display:flex;gap:10px;margin-top:9px;flex-wrap:wrap}
  input{flex:1 1 320px;padding:12px;font:15px ui-monospace,Menlo,Consolas,monospace;
        border:2px solid var(--madeira3);border-radius:4px;background:var(--papel);color:var(--tinta)}
  button{padding:12px 18px;font:700 15px Georgia,serif;border-radius:4px;cursor:pointer;
         border:2px solid var(--madeira3);background:var(--verde);color:#fff8e2;
         box-shadow:0 3px 0 var(--madeira3)}
  button.secundario{background:var(--papel);color:var(--verde)}
  button:hover{filter:brightness(1.09)} button:active{transform:translateY(2px);box-shadow:none}
  input:focus-visible,button:focus-visible{outline:3px solid var(--fita);outline-offset:2px}
  .nota{font-size:13.5px;line-height:1.55;color:#4c3a1c}
  .caixote .nota{color:#fff0cd;text-shadow:0 1px 0 rgba(60,35,5,.55);margin:12px 0 0}
  #erro{display:none;background:#fdeceb;border:2px solid var(--fita);color:#7d141a;
        border-radius:5px;padding:12px 16px;margin-top:14px;font-weight:bold}
  /* resumo: plaquinhas espetadas na grama */
  .canteiro{display:flex;flex-wrap:wrap;gap:14px;justify-content:center;margin:34px 0 6px}
  .plaquinha{position:relative;width:158px;text-align:center;padding:12px 8px 22px;
             background:repeating-linear-gradient(180deg,#c08b4e 0 26px,#a8743a 26px 28px);
             border:2.5px solid var(--madeira3);border-radius:5px;
             box-shadow:0 8px 16px rgba(60,40,10,.3)}
  .plaquinha:nth-child(odd){transform:rotate(-1.6deg)}
  .plaquinha:nth-child(even){transform:rotate(1.4deg) translateY(5px)}
  .plaquinha::after{content:"";position:absolute;left:50%;bottom:-30px;width:9px;height:30px;
             margin-left:-4.5px;background:var(--madeira);border:2px solid var(--madeira3);border-top:none}
  .plaquinha b{display:block;font-size:36px;line-height:1;color:#fff3d6;
               text-shadow:0 2px 0 rgba(60,35,5,.65)}
  .plaquinha span{font-size:12.5px;font-style:italic;color:#ffedc2}
  .plaquinha.seco{border-color:#7d141a}.plaquinha.seco b{color:#ffd9d4}
  .raiz{text-align:center;margin:40px 0 0}
  code{font:13.5px ui-monospace,Menlo,Consolas,monospace;background:rgba(255,248,226,.85);
       padding:1px 6px;border-radius:3px;word-break:break-all}
  /* achados: etiquetas de papel amarradas num barbante */
  .fileira{margin:40px 0 8px}
  h2{display:inline-block;margin:0 0 4px;font-size:20px;color:#fff3d6;
     background:repeating-linear-gradient(180deg,#96622f 0 24px,#7c4a21 24px 26px);
     border:2.5px solid var(--madeira3);border-radius:5px;padding:7px 18px;
     transform:rotate(-1deg);box-shadow:0 6px 12px rgba(60,40,10,.3);
     text-shadow:0 1px 0 rgba(60,35,5,.7)}
  ul.barbante{list-style:none;margin:26px 0 0;padding:0;display:flex;flex-wrap:wrap;gap:20px 16px;
     border-top:3px solid var(--barbante);position:relative}
  ul.barbante::before,ul.barbante::after{content:"";position:absolute;top:-7px;width:11px;height:11px;
     border-radius:50%;background:var(--madeira3)}
  ul.barbante::before{left:-2px}ul.barbante::after{right:-2px}
  .etiqueta{position:relative;flex:1 1 300px;max-width:520px;background:var(--papel);
     border:1.5px solid #cbb27a;border-radius:4px;padding:26px 16px 14px;margin-top:16px;
     box-shadow:0 8px 16px rgba(60,40,10,.22)}
  .etiqueta:nth-child(odd){transform:rotate(-1.1deg)}
  .etiqueta:nth-child(even){transform:rotate(1deg)}
  .etiqueta::before{content:"";position:absolute;top:8px;left:50%;width:13px;height:13px;
     margin-left:-6.5px;border-radius:50%;background:#cdeef7;border:2px solid #a8894f}
  .etiqueta::after{content:"";position:absolute;top:-19px;left:50%;width:2.5px;height:27px;
     margin-left:-1px;background:repeating-linear-gradient(180deg,var(--barbante) 0 4px,#6e5527 4px 8px)}
  .etiqueta .fita-faixa{position:absolute;top:0;left:0;right:0;height:9px;background:var(--fita);
     border-radius:4px 4px 0 0}
  .etiqueta.dup .fita-faixa{background:#c98a2d}
  .etiqueta.orf .fita-faixa{background:var(--madeira2)}
  .etiqueta.nota-tag .fita-faixa{background:var(--verde)}
  .ev{display:block;margin-top:6px;color:#5d4a26;font-size:13.5px;line-height:1.5;word-break:break-word}
  .vazio{display:inline-block;background:var(--papel);border:1.5px dashed var(--verde);color:var(--verde);
     border-radius:4px;padding:10px 16px;font-style:italic;transform:rotate(-.6deg);margin-top:18px}
  footer{position:relative;z-index:2;margin-top:56px;padding:16px;text-align:center;font-size:13.5px;
     font-style:italic;color:#fff3d6;background:repeating-linear-gradient(90deg,#8a5a2b 0 54px,#6e451d 54px 58px);
     border-top:4px solid var(--madeira3);text-shadow:0 1px 0 rgba(60,35,5,.7)}
  @media (max-width:640px){.caixote{margin-top:-30px}.plaquinha{width:132px}.sol{display:none}}
  @media (prefers-reduced-motion:reduce){*{transition:none!important;animation:none!important}}
</style>
</head>
<body>
<div class="sol" aria-hidden="true"></div>
<div class="nuvem n1" aria-hidden="true"></div>
<div class="nuvem n2" aria-hidden="true"></div>
<header>
  <div class="placa">
    <span class="prego e" aria-hidden="true"></span><span class="prego d" aria-hidden="true"></span>
    <h1>ARA 404 Desbaste<small>Marcar antes de podar — código morto, duplicação e órfãos, com evidência</small></h1>
  </div>
  <br><span class="selo">só leitura · nada é apagado · a tesoura é sua</span>
</header>
<main>
  <section class="pomar" aria-label="Pomar em poda">
    <svg id="arvore" viewBox="0 0 900 560" role="img"
         aria-label="Árvore de pomar desenhada à mão, com galhos secos marcados com fita vermelha e uma tesoura de poda encostada no tronco">
      <title>Árvore do pomar com galhos secos marcados de fita vermelha</title>
      <!-- morros e fileiras do pomar ao fundo -->
      <ellipse cx="120" cy="512" rx="330" ry="86" fill="#b5d68c"/>
      <ellipse cx="800" cy="518" rx="340" ry="92" fill="#a8cc7e"/>
      <g fill="#7fae56" opacity=".75">
        <circle cx="86" cy="442" r="30"/><circle cx="196" cy="458" r="24"/>
        <circle cx="712" cy="458" r="24"/><circle cx="822" cy="440" r="31"/>
      </g>
      <g stroke="#7c4a21" stroke-width="7" stroke-linecap="round">
        <path d="M86 466 V500"/><path d="M196 478 V504"/><path d="M712 478 V504"/><path d="M822 464 V500"/>
      </g>
      <!-- cerca de madeira -->
      <g stroke="#8a5a2b" stroke-linecap="round">
        <path d="M8 502 H892" stroke-width="7"/><path d="M8 526 H892" stroke-width="6"/>
      </g>
      <g fill="#9a6535" stroke="#5d3717" stroke-width="2">
        <path d="M52 482 l9 -12 9 12 v58 h-18 z"/><path d="M172 482 l9 -12 9 12 v58 h-18 z"/>
        <path d="M716 482 l9 -12 9 12 v58 h-18 z"/><path d="M830 482 l9 -12 9 12 v58 h-18 z"/>
      </g>
      <!-- grama e caminho de terra -->
      <path d="M0 528 Q450 500 900 528 V560 H0 Z" fill="#86b45c"/>
      <path d="M408 560 L444 512 H462 L512 560 Z" fill="#c9a06a"/>
      <g stroke="#5d8a38" stroke-width="3" stroke-linecap="round">
        <path d="M120 544 l-6 -14 M128 544 l2 -15 M136 544 l8 -12"/>
        <path d="M742 548 l-6 -14 M750 548 l2 -15 M758 548 l8 -12"/>
        <path d="M286 552 l-5 -12 M293 552 l2 -13"/>
        <path d="M612 552 l-5 -12 M619 552 l2 -13"/>
      </g>
      <!-- escada encostada à esquerda -->
      <g stroke="#a8743a" stroke-width="8" stroke-linecap="round">
        <path d="M300 536 L384 300"/><path d="M344 540 L424 308"/>
      </g>
      <g stroke="#8a5a2b" stroke-width="6" stroke-linecap="round">
        <path d="M322 474 L364 478"/><path d="M340 420 L382 424"/>
        <path d="M358 368 L399 372"/><path d="M374 322 L414 326"/>
      </g>
      <!-- tronco com casca e raízes -->
      <path d="M428 540 C436 452 440 372 446 292 L462 292 C466 372 470 452 480 540
               C466 530 442 530 428 540 Z" fill="#7c4a21"/>
      <path d="M432 540 C414 532 398 534 384 544 M476 540 C494 532 512 534 526 544"
            stroke="#5d3717" stroke-width="9" fill="none" stroke-linecap="round"/>
      <g stroke="#5d3717" stroke-width="3" fill="none" stroke-linecap="round" opacity=".65">
        <path d="M446 516 C444 452 446 386 450 322"/>
        <path d="M462 520 C462 448 460 380 458 318"/>
        <path d="M454 470 C450 440 452 410 456 382"/>
      </g>
      <!-- galhos vivos -->
      <g stroke="#6e451d" fill="none" stroke-linecap="round">
        <path d="M450 316 C396 286 336 252 292 196" stroke-width="19"/>
        <path d="M456 300 C512 268 574 230 618 172" stroke-width="19"/>
        <path d="M452 292 C438 228 424 176 396 122" stroke-width="15"/>
        <path d="M458 290 C476 224 496 168 530 116" stroke-width="15"/>
        <path d="M454 288 C454 220 454 160 454 104" stroke-width="16"/>
        <path d="M336 240 C306 214 282 196 248 186" stroke-width="10"/>
        <path d="M572 218 C604 196 632 184 666 180" stroke-width="10"/>
      </g>
      <!-- copa: cachos de folhas desenhados à mão -->
      <g>
        <ellipse cx="268" cy="178" rx="104" ry="74" fill="#5d8a38"/>
        <ellipse cx="640" cy="168" rx="108" ry="76" fill="#5d8a38"/>
        <ellipse cx="388" cy="108" rx="104" ry="72" fill="#6d9c42"/>
        <ellipse cx="540" cy="102" rx="102" ry="70" fill="#6d9c42"/>
        <ellipse cx="456" cy="150" rx="122" ry="86" fill="#7fae56"/>
        <ellipse cx="330" cy="238" rx="88" ry="58" fill="#6d9c42"/>
        <ellipse cx="584" cy="232" rx="90" ry="58" fill="#6d9c42"/>
        <ellipse cx="456" cy="216" rx="104" ry="66" fill="#86b45c"/>
      </g>
      <g fill="#4c752c" opacity=".8">
        <ellipse cx="300" cy="150" rx="17" ry="9" transform="rotate(-32 300 150)"/>
        <ellipse cx="420" cy="92" rx="17" ry="9" transform="rotate(24 420 92)"/>
        <ellipse cx="566" cy="140" rx="17" ry="9" transform="rotate(-18 566 140)"/>
        <ellipse cx="486" cy="196" rx="17" ry="9" transform="rotate(30 486 196)"/>
        <ellipse cx="356" cy="226" rx="16" ry="8" transform="rotate(-26 356 226)"/>
        <ellipse cx="640" cy="214" rx="16" ry="8" transform="rotate(20 640 214)"/>
      </g>
      <!-- maçãs -->
      <g>
        <g fill="#c1272d"><circle cx="322" cy="196" r="11"/><circle cx="452" cy="126" r="11"/>
        <circle cx="592" cy="188" r="11"/><circle cx="508" cy="238" r="10"/>
        <circle cx="392" cy="262" r="10"/><circle cx="660" cy="132" r="10"/>
        <circle cx="252" cy="138" r="10"/></g>
        <g fill="#ffd9d4"><circle cx="318" cy="192" r="3.5"/><circle cx="448" cy="122" r="3.5"/>
        <circle cx="588" cy="184" r="3.5"/><circle cx="504" cy="234" r="3"/></g>
      </g>
      <!-- galhos secos: nus, pálidos e quebradiços, fora da copa -->
      <g stroke="#b09a7a" fill="none" stroke-linecap="round">
        <path d="M596 206 C656 178 714 150 766 104" stroke-width="11"/>
        <path d="M700 140 L736 96 M724 122 L772 104" stroke-width="6"/>
        <path d="M322 222 C262 206 206 182 158 140" stroke-width="11"/>
        <path d="M224 186 L192 140 M196 168 L148 158" stroke-width="6"/>
        <path d="M470 128 C486 88 500 54 524 22" stroke-width="9"/>
        <path d="M498 66 L536 40" stroke-width="5"/>
        <path d="M448 338 C386 330 330 340 282 368" stroke-width="10"/>
        <path d="M336 342 L306 306" stroke-width="5"/>
        <path d="M466 352 C528 344 584 354 632 384" stroke-width="10"/>
        <path d="M578 358 L610 324" stroke-width="5"/>
      </g>
      <!-- fitas vermelhas + etiquetinhas: geradas dos achados reais -->
      <g id="fitas"></g>
      <!-- tesoura de poda encostada no tronco -->
      <g transform="translate(512 428) rotate(14)">
        <path d="M0 0 L-16 -86 Q-4 -92 4 -84 L8 -6 Z" fill="#cfd6da" stroke="#7d878d" stroke-width="2.5"/>
        <path d="M6 0 L34 -78 Q44 -74 40 -62 L14 4 Z" fill="#e3e9ec" stroke="#7d878d" stroke-width="2.5"/>
        <circle cx="6" cy="2" r="7" fill="#5d3717"/>
        <path d="M2 8 C-16 30 -20 52 -12 74" stroke="#c1272d" stroke-width="11" fill="none" stroke-linecap="round"/>
        <path d="M12 8 C28 28 34 50 28 72" stroke="#a31f24" stroke-width="11" fill="none" stroke-linecap="round"/>
      </g>
      <!-- caixote de maçãs colhidas -->
      <g>
        <path d="M566 500 h104 l-10 44 h-84 z" fill="#b07c44" stroke="#5d3717" stroke-width="3"/>
        <path d="M570 516 h96 M574 532 h88" stroke="#7c4a21" stroke-width="4"/>
        <circle cx="592" cy="494" r="13" fill="#c1272d"/><circle cx="620" cy="488" r="13" fill="#d63a31"/>
        <circle cx="646" cy="494" r="13" fill="#c1272d"/>
        <ellipse cx="620" cy="474" rx="10" ry="5" fill="#4c752c" transform="rotate(-24 620 474)"/>
      </g>
      <!-- mudinha órfã, sozinha à direita -->
      <g>
        <path d="M796 540 C796 512 797 492 798 474" stroke="#8a5a2b" stroke-width="6" fill="none" stroke-linecap="round"/>
        <ellipse cx="780" cy="466" rx="17" ry="9" fill="#7fae56" transform="rotate(-30 780 466)"/>
        <ellipse cx="816" cy="462" rx="17" ry="9" fill="#6d9c42" transform="rotate(28 816 462)"/>
        <ellipse cx="798" cy="446" rx="9" ry="16" fill="#86b45c"/>
      </g>
    </svg>

    <div class="caixote">
      <label for="pasta">Pasta do pomar (caminho local, nesta máquina)</label>
      <div class="linha-form">
        <input id="pasta" type="text" placeholder="/home/voce/projeto" autocomplete="off" spellcheck="false">
        <button id="analisar" type="button">Amarrar as fitas</button>
        <button id="demo" type="button" class="secundario">Ver a demo</button>
      </div>
      <p class="nota">Varre Go, JavaScript, TypeScript e Python só nesta máquina (127.0.0.1),
      sem rede. Cada galho seco ganha uma fita vermelha na árvore e uma etiqueta de papel
      no barbante abaixo, com arquivo:linha para você conferir — heurística textual declarada:
      ela marca candidatos, a tesoura continua sendo sua.</p>
      <div id="erro" role="alert"></div>
    </div>
  </section>

  <section id="resultado" aria-live="polite"></section>
</main>
<footer>ARA 404 Desbaste · família 4xx — ferramentas locais e privadas · galho com fita vermelha é candidato, não sentença</footer>
<script>
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));

/* Pontos dos galhos secos desenhados na árvore: cada símbolo morto
   da varredura amarra uma fita vermelha com etiquetinha num deles. */
const PONTOS = [[716,128],[206,176],[506,52],[318,350],[596,366],
                [756,108],[168,148],[736,98],[292,364],[622,380],
                [524,26],[196,142]];
function desenhaFitas(mortos){
  const g = $("fitas");
  g.innerHTML = mortos.slice(0, PONTOS.length).map((m, i) => {
    const [x, y] = PONTOS[i];
    const rot = (i % 2 ? 16 : -18);
    return '<g class="fita-grupo"><title>' + esc(m.nome) + " — " + esc(m.arquivo) + ":" + m.linha + "</title>"
      + '<path d="M' + x + ' ' + y + ' l-16 30 l13 -4 l3 14 l12 -32 z" fill="#c1272d"/>'
      + '<path d="M' + x + ' ' + y + ' l20 24 l-13 1 l6 13 l-20 -28 z" fill="#a31f24"/>'
      + '<circle cx="' + x + '" cy="' + y + '" r="7" fill="#7d141a"/>'
      + '<path d="M' + x + ' ' + (y + 6) + ' q3 16 -2 28" stroke="#8a6d3b" stroke-width="2.5" fill="none"/>'
      + '<g transform="translate(' + (x - 4) + " " + (y + 34) + ") rotate(" + rot + ')">'
      + '<rect x="-30" y="0" width="60" height="26" rx="3" fill="#fff8e2" stroke="#cbb27a" stroke-width="1.5"/>'
      + '<rect x="-30" y="0" width="60" height="6" fill="#c1272d"/>'
      + '<circle cx="0" cy="5" r="3" fill="#cdeef7" stroke="#a8894f"/>'
      + '<text x="0" y="20" text-anchor="middle" font-family="Georgia,serif" font-size="10.5" fill="#33240f">'
      + esc(m.nome.length > 11 ? m.nome.slice(0, 10) + "…" : m.nome) + "</text></g></g>";
  }).join("");
  $("arvore").setAttribute("aria-label",
    "Árvore de pomar desenhada à mão com " + mortos.length +
    " galho(s) seco(s) marcados com fita vermelha e tesoura de poda encostada no tronco");
}

function mostra(r){
  $("erro").style.display = "none";
  desenhaFitas(r.mortos);
  const res = r.resumo;
  let h = '<div class="canteiro">'
    + plaquinha("", res.arquivos, "arquivos · " + res.linhas + " linhas")
    + plaquinha("", res.simbolos, "símbolos definidos")
    + plaquinha("seco", res.mortos, "galhos secos com fita")
    + plaquinha("", res.duplicados, "blocos duplicados")
    + plaquinha("", res.orfaos, "arquivos órfãos")
    + '</div><p class="nota raiz">Raiz analisada: <code>' + esc(r.raiz) + "</code></p>";

  h += fileira("Galhos secos — símbolos sem referência",
    r.mortos.map(m => etiqueta("",
      "<code>" + esc(m.arquivo) + ":" + m.linha + "</code> <b>" + esc(m.nome) + "</b> · "
      + esc(m.tipo) + " (" + esc(m.linguagem) + ")"
      + (m.exportado ? " · <em>exportado: pode ser API pública</em>" : "")
      + '<span class="ev">' + esc(m.evidencia) + "</span>")),
    "Nenhum galho seco: tudo que foi definido é referenciado, nenhuma fita para amarrar.");

  h += fileira("Blocos duplicados — galhos gêmeos",
    r.duplicados.map(d => etiqueta("dup",
      "<b>" + d.linhas + " linhas</b> · hash <code>" + esc(d.hash) + "</code> · "
      + d.locais.map(l => "<code>" + esc(l.arquivo) + ":" + l.linha + "</code>").join(" = ")
      + '<span class="ev">' + esc(d.evidencia) + "</span>")),
    "Nenhum bloco repetido acima do mínimo de 6 linhas normalizadas.");

  h += fileira("Arquivos órfãos — mudinhas sem cerca",
    r.orfaos.map(o => etiqueta("orf",
      "<code>" + esc(o.arquivo) + "</code> · " + o.linhas + " linhas"
      + '<span class="ev">' + esc(o.motivo) + "</span>")),
    "Nenhum órfão: todo arquivo é alcançado por alguém.");

  h += fileira("Notas da poda",
    r.notas.map(n => etiqueta("nota-tag", esc(n))), "");
  $("resultado").innerHTML = h;
}
function plaquinha(classe, valor, rotulo){
  return '<div class="plaquinha ' + classe + '"><b>' + valor + "</b><span>" + rotulo + "</span></div>";
}
function etiqueta(classe, conteudo){
  return '<li class="etiqueta ' + classe + '"><span class="fita-faixa" aria-hidden="true"></span>' + conteudo + "</li>";
}
function fileira(titulo, itens, vazio){
  return '<section class="fileira"><h2>' + titulo + "</h2>"
    + (itens.length ? '<ul class="barbante">' + itens.join("") + "</ul>"
                    : '<br><p class="vazio">' + vazio + "</p>")
    + "</section>";
}
async function chama(url, opcoes){
  try{
    const resp = await fetch(url, opcoes);
    const dados = await resp.json();
    if(!resp.ok) throw new Error(dados.erro || ("HTTP " + resp.status));
    mostra(dados);
  }catch(e){
    const caixa = $("erro");
    caixa.textContent = "Não deu para amarrar as fitas: " + e.message;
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
