package main

// paginaHTML é a estufa de mudas: cada arquivo é uma prateleira, cada
// símbolo é um vaso — muda alta e verde com flor quando tem documentação,
// broto pálido e baixo quando falta a etiqueta. Clicar na etiqueta abre
// o caderno de campo com a assinatura e a doc lida do código.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 711 — Documentação Viva · estufa de mudas</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 18px 14px 40px;
    font-family: Georgia, "Times New Roman", serif; color: #21391f;
    background:
      repeating-linear-gradient(90deg, rgba(120,160,125,.35) 0 3px, transparent 3px 118px),
      repeating-linear-gradient(0deg, rgba(120,160,125,.28) 0 3px, transparent 3px 118px),
      linear-gradient(180deg, #dff0dc 0%, #cfe8cf 45%, #b9d9b4 100%);
    min-height: 100vh;
  }
  .estufa {
    max-width: 1060px; margin: 0 auto; padding: 26px 26px 30px;
    background: linear-gradient(180deg, rgba(255,255,250,.72), rgba(244,250,238,.88));
    border: 6px solid #4c6b4f; border-radius: 220px 220px 18px 18px;
    box-shadow: inset 0 0 0 3px rgba(255,255,255,.55), 0 14px 34px rgba(30,60,35,.28);
  }
  .placa {
    text-align: center; margin: 6px auto 4px; max-width: 640px;
    background: linear-gradient(180deg, #9a6a3d, #7d552e);
    color: #fff7e6; border-radius: 10px; padding: 14px 18px 12px;
    box-shadow: 0 4px 0 #5d3f20, 0 8px 16px rgba(60,40,15,.35);
    transform: rotate(-.6deg);
  }
  .placa h1 { margin: 0; font-size: 30px; letter-spacing: .4px; }
  .placa p { margin: 4px 0 0; font-style: italic; font-size: 15px; color: #ffe9bd; }
  .painel-topo { display: flex; flex-wrap: wrap; gap: 18px; align-items: center; justify-content: center; margin: 18px 0 6px; }
  .higrometro {
    width: 150px; height: 150px; border-radius: 50%; position: relative; flex: none;
    background: radial-gradient(circle at 50% 42%, #fffdf2 0 58%, #f0e6c8 78%, #d9c48f 100%);
    border: 7px solid #8a6a35; box-shadow: 0 6px 14px rgba(60,45,20,.35), inset 0 0 18px rgba(140,110,50,.35);
  }
  .higrometro .agulha {
    position: absolute; left: calc(50% - 2px); bottom: 50%; width: 4px; height: 52px;
    background: #b3372a; border-radius: 3px; transform-origin: 50% 100%;
    transform: rotate(-90deg); transition: transform .7s ease;
  }
  .higrometro .pino { position: absolute; left: calc(50% - 7px); top: calc(50% - 7px); width: 14px; height: 14px; border-radius: 50%; background: #6b4d22; }
  .higrometro .valor { position: absolute; left: 0; right: 0; bottom: 24px; text-align: center; font-size: 21px; font-weight: bold; color: #2e5b2a; }
  .higrometro .rotulo { position: absolute; left: 0; right: 0; bottom: 8px; text-align: center; font-size: 11px; letter-spacing: 1.5px; color: #7a6238; }
  .higrometro .seco, .higrometro .umido { position: absolute; top: 34px; font-size: 11px; font-style: italic; color: #8a6a35; }
  .higrometro .seco { left: 14px; } .higrometro .umido { right: 10px; }
  .resumo { max-width: 520px; font-size: 16px; line-height: 1.5; }
  .resumo strong { color: #1e5b22; }
  .legenda { display: flex; gap: 16px; flex-wrap: wrap; justify-content: center; font-size: 14px; font-style: italic; color: #3c5a3a; margin: 6px 0 2px; }
  .legenda .bolinha { display: inline-block; width: 12px; height: 12px; border-radius: 50%; margin-right: 5px; vertical-align: -1px; }
  .prateleira { margin-top: 26px; }
  .prateleira h2 {
    margin: 0 0 2px; font-size: 18px; color: #2c4a2a;
    font-family: "Courier New", monospace; font-weight: bold;
  }
  .prateleira h2 .cob { font-family: Georgia, serif; font-weight: normal; font-style: italic; color: #56704f; font-size: 15px; }
  .vasos {
    display: flex; flex-wrap: wrap; gap: 10px 16px; align-items: flex-end;
    padding: 8px 14px 0; min-height: 168px;
  }
  .tabua {
    height: 16px; border-radius: 3px;
    background: repeating-linear-gradient(90deg, #a4743f 0 90px, #96683a 90px 180px);
    box-shadow: 0 5px 8px rgba(70,45,20,.35), inset 0 2px 0 rgba(255,230,190,.5);
  }
  .vaso { width: 118px; text-align: center; position: relative; }
  .muda { position: relative; margin: 0 auto; width: 60px; }
  .caule { width: 5px; margin: 0 auto; border-radius: 3px; background: #2e7d32; transition: height .6s ease; }
  .sem-doc .caule { background: #b49b5e; }
  .folha { position: absolute; width: 30px; height: 15px; border-radius: 100% 4px 100% 4px; background: #43a047; }
  .folha.esq { left: -4px; transform: rotate(-38deg); }
  .folha.dir { right: -4px; transform: rotate(38deg) scaleX(-1); }
  .sem-doc .folha { background: #cdb877; width: 20px; height: 10px; }
  .flor {
    position: absolute; left: 50%; top: -13px; transform: translateX(-50%);
    width: 17px; height: 17px; border-radius: 50%;
    background: radial-gradient(circle, #fff3b0 0 34%, #f2a93b 36% 100%);
    box-shadow: 0 0 0 3px rgba(242,169,59,.35);
  }
  .terra { width: 64px; height: 9px; margin: 0 auto; border-radius: 50%; background: #5d3f20; }
  .pote {
    width: 74px; height: 46px; margin: -3px auto 0;
    background: linear-gradient(180deg, #c96f45, #a85430);
    clip-path: polygon(0 0, 100% 0, 86% 100%, 14% 100%);
  }
  .pote::before { content: ""; display: block; height: 9px; background: #b35f38; }
  .etiqueta {
    display: block; width: 112px; margin: 7px auto 0; cursor: pointer;
    font-family: "Courier New", monospace; font-size: 12.5px; font-weight: bold;
    color: #4a3a1a; background: linear-gradient(180deg, #fffbe9, #f3e8c3);
    border: 1px solid #cbb877; border-radius: 3px; padding: 4px 3px;
    transform: rotate(-1.4deg); box-shadow: 0 2px 4px rgba(80,60,20,.3);
    word-break: break-all;
  }
  .vaso:nth-child(even) .etiqueta { transform: rotate(1.3deg); }
  .etiqueta:hover, .etiqueta:focus { background: #fff3c4; outline: 2px solid #8a6a35; }
  .sem-doc .etiqueta { color: #8a6a35; border-style: dashed; background: #f6efdb; }
  .tipo { font-size: 12px; font-style: italic; color: #56704f; margin-top: 3px; }
  .caderno {
    margin-top: 28px; background: #fffdf2; border: 1px solid #d9c48f;
    border-left: 14px solid #b3372a; border-radius: 6px; padding: 16px 20px;
    box-shadow: 0 6px 16px rgba(70,55,25,.22);
    background-image: repeating-linear-gradient(0deg, transparent 0 27px, rgba(120,150,190,.25) 27px 28px);
  }
  .caderno h2 { margin: 0 0 4px; font-size: 21px; color: #2c4a2a; }
  .caderno .onde { font-family: "Courier New", monospace; font-size: 13px; color: #7a6238; }
  .caderno pre {
    background: #24301f; color: #d9f2c9; padding: 10px 14px; border-radius: 6px;
    overflow-x: auto; font-size: 14px;
  }
  .caderno .doc { white-space: pre-wrap; line-height: 1.55; font-size: 16px; }
  .caderno .falta { color: #b3372a; font-style: italic; }
  .bancada {
    margin-top: 30px; padding: 18px 20px 20px; border-radius: 10px;
    background: linear-gradient(180deg, #8a6238, #75522d);
    box-shadow: 0 8px 18px rgba(60,40,15,.4); color: #fff7e6;
  }
  .bancada h2 { margin: 0 0 4px; font-size: 21px; }
  .bancada p { margin: 0 0 12px; font-style: italic; color: #ffe9bd; font-size: 15px; }
  .bancada textarea {
    width: 100%; min-height: 150px; border-radius: 6px; border: 2px solid #5d3f20;
    background: #fffdf2; color: #24301f; padding: 10px 12px;
    font-family: "Courier New", monospace; font-size: 13.5px;
  }
  .bancada .linha { display: flex; flex-wrap: wrap; gap: 10px; margin-top: 12px; align-items: center; }
  .bancada select, .bancada input {
    font-family: Georgia, serif; font-size: 15px; padding: 8px 10px;
    border-radius: 6px; border: 2px solid #5d3f20; background: #fffdf2; color: #24301f;
  }
  .bancada button {
    font-family: Georgia, serif; font-size: 15.5px; font-weight: bold; cursor: pointer;
    padding: 9px 16px; border-radius: 8px; border: 2px solid #3d5a2e;
    background: linear-gradient(180deg, #5da85a, #3e7d3a); color: #fff;
    box-shadow: 0 3px 0 #2c5527;
  }
  .bancada button.secundario { background: linear-gradient(180deg, #f3e8c3, #e2d09a); color: #4a3a1a; border-color: #8a6a35; box-shadow: 0 3px 0 #8a6a35; }
  .bancada button:active { transform: translateY(2px); box-shadow: none; }
  .erro { color: #ffd9d2; font-weight: bold; min-height: 20px; margin-top: 8px; }
  footer { text-align: center; margin-top: 22px; font-style: italic; color: #3c5a3a; font-size: 14px; }
</style>
</head>
<body>
<div class="estufa">
  <div class="placa">
    <h1>🌱 ARA 711 — Documentação Viva</h1>
    <p>docs que nascem do código: cada função é uma muda, cada doc é a etiqueta</p>
  </div>

  <div class="painel-topo">
    <div class="higrometro" aria-label="Cobertura de documentação">
      <span class="seco">seco</span><span class="umido">úmido</span>
      <div class="agulha" id="agulha"></div><div class="pino"></div>
      <div class="valor" id="cobertura-valor">…</div>
      <div class="rotulo">COBERTURA</div>
    </div>
    <p class="resumo" id="resumo">Abrindo as janelas da estufa e contando as mudas…</p>
  </div>
  <div class="legenda">
    <span><span class="bolinha" style="background:#43a047"></span>muda alta com flor = documentado</span>
    <span><span class="bolinha" style="background:#cdb877"></span>broto pálido = sem documentação</span>
    <span>clique na etiqueta para ler a doc</span>
  </div>

  <div id="prateleiras"></div>

  <section class="caderno" id="caderno" aria-live="polite">
    <h2>Caderno de campo</h2>
    <p class="doc">Clique numa etiqueta da prateleira para ler aqui a assinatura e a documentação que nasceu junto do código.</p>
  </section>

  <section class="bancada">
    <h2>Bancada de plantio</h2>
    <p>Cole um código seu (Go, Python ou JS/TS): a estufa planta, conta as etiquetas e gera a referência — tudo aqui, sem sair da máquina.</p>
    <textarea id="codigo" spellcheck="false" placeholder="// Saudacao devolve um olá para quem chegou.&#10;func Saudacao(nome string) string { return &quot;Olá, &quot; + nome }&#10;&#10;func despedida(nome string) string { return &quot;Até logo, &quot; + nome }"></textarea>
    <div class="linha">
      <select id="linguagem" aria-label="Linguagem">
        <option value="go">Go</option>
        <option value="python">Python</option>
        <option value="javascript">JavaScript</option>
        <option value="typescript">TypeScript</option>
      </select>
      <input id="nome-arquivo" type="text" placeholder="nome do arquivo (opcional)" size="24">
      <button id="plantar" type="button">🌿 Plantar e analisar</button>
      <button id="voltar-demo" type="button" class="secundario">Voltar à demo</button>
      <button id="baixar-md" type="button" class="secundario">Baixar referência (.md)</button>
    </div>
    <div class="erro" id="erro"></div>
  </section>

  <footer>ARA 711 · família ARA de ferramentas locais e privadas · 127.0.0.1, sem nuvem, sem telemetria</footer>
</div>

<script>
"use strict";
var ultimoMarkdown = "";

function pct(v) { return v.toFixed(1).replace(".", ",") + "%"; }
function el(tag, classe, texto) {
  var e = document.createElement(tag);
  if (classe) e.className = classe;
  if (texto != null) e.textContent = texto;
  return e;
}

function mostrarNoCaderno(s) {
  var c = document.getElementById("caderno");
  c.textContent = "";
  c.appendChild(el("h2", null, (s.documentado ? "🌼 " : "🌱 ") + s.tipo + " " + s.nome));
  c.appendChild(el("div", "onde", s.arquivo + ":" + s.linha));
  var pre = el("pre", null, s.assinatura);
  c.appendChild(pre);
  if (s.documentado) {
    c.appendChild(el("p", "doc", s.doc));
  } else {
    c.appendChild(el("p", "doc falta",
      "Esta muda ainda não tem etiqueta: nenhum comentário/docstring nasceu junto dela. " +
      "Escreva a doc logo acima da definição e ela floresce na próxima ronda."));
  }
  c.scrollIntoView({ behavior: "smooth", block: "nearest" });
}

function vaso(s) {
  var v = el("div", "vaso" + (s.documentado ? "" : " sem-doc"));
  var muda = el("div", "muda");
  // altura determinística: documentado cresce com o tamanho da doc
  var altura = s.documentado ? Math.min(96, 58 + s.doc.length / 3) : 26;
  if (s.documentado) muda.appendChild(el("div", "flor"));
  var folhaE = el("div", "folha esq"); folhaE.style.top = (altura * 0.35) + "px";
  var folhaD = el("div", "folha dir"); folhaD.style.top = (altura * 0.55) + "px";
  muda.appendChild(folhaE); muda.appendChild(folhaD);
  var caule = el("div", "caule"); caule.style.height = altura + "px";
  muda.appendChild(caule);
  v.appendChild(muda);
  v.appendChild(el("div", "terra"));
  v.appendChild(el("div", "pote"));
  var etiqueta = el("button", "etiqueta", s.nome);
  etiqueta.type = "button";
  etiqueta.title = "Ler a documentação de " + s.nome;
  etiqueta.addEventListener("click", function () { mostrarNoCaderno(s); });
  v.appendChild(etiqueta);
  v.appendChild(el("div", "tipo", s.tipo + (s.documentado ? "" : " · sem doc")));
  return v;
}

function renderizar(dados) {
  var r = dados.relatorio;
  ultimoMarkdown = dados.markdown || "";
  document.getElementById("cobertura-valor").textContent = pct(r.cobertura);
  document.getElementById("agulha").style.transform =
    "rotate(" + (-90 + 180 * r.cobertura / 100) + "deg)";
  var resumo = document.getElementById("resumo");
  resumo.textContent = "";
  resumo.appendChild(document.createTextNode("Na estufa agora: "));
  var forte = el("strong", null, r.documentados + " de " + r.total + " símbolos com etiqueta");
  resumo.appendChild(forte);
  resumo.appendChild(document.createTextNode(
    " (" + pct(r.cobertura) + ") em " + r.arquivos.length +
    (r.arquivos.length === 1 ? " arquivo" : " arquivos") + "; " +
    r.sem_documentacao + (r.sem_documentacao === 1 ? " broto espera" : " brotos esperam") +
    " documentação. A referência em Markdown nasce do mesmo código — baixe na bancada."));
  var caixa = document.getElementById("prateleiras");
  caixa.textContent = "";
  r.arquivos.forEach(function (a) {
    var sec = el("section", "prateleira");
    var h = el("h2", null, "🪴 " + a.arquivo + " ");
    h.appendChild(el("span", "cob",
      "(" + a.linguagem + " · " + a.documentados + "/" + a.total + " · " + pct(a.cobertura) + ")"));
    sec.appendChild(h);
    var vasos = el("div", "vasos");
    if (a.simbolos.length === 0) {
      vasos.appendChild(el("p", null, "Prateleira vazia: nenhum símbolo encontrado neste arquivo."));
    }
    a.simbolos.forEach(function (s) { vasos.appendChild(vaso(s)); });
    sec.appendChild(vasos);
    sec.appendChild(el("div", "tabua"));
    caixa.appendChild(sec);
  });
}

function carregarDemo() {
  document.getElementById("erro").textContent = "";
  fetch("/api/demo").then(function (resp) { return resp.json(); })
    .then(renderizar)
    .catch(function (e) { document.getElementById("erro").textContent = "A estufa não respondeu: " + e; });
}

document.getElementById("plantar").addEventListener("click", function () {
  var erro = document.getElementById("erro");
  erro.textContent = "";
  fetch("/api/analisar", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      nome: document.getElementById("nome-arquivo").value,
      linguagem: document.getElementById("linguagem").value,
      codigo: document.getElementById("codigo").value
    })
  }).then(function (resp) {
    return resp.json().then(function (dados) {
      if (!resp.ok) throw new Error(dados.erro || ("HTTP " + resp.status));
      renderizar(dados);
    });
  }).catch(function (e) { erro.textContent = "Não deu para plantar: " + e.message; });
});
document.getElementById("voltar-demo").addEventListener("click", carregarDemo);
document.getElementById("baixar-md").addEventListener("click", function () {
  var blob = new Blob([ultimoMarkdown], { type: "text/markdown;charset=utf-8" });
  var a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = "referencia-ara711.md";
  a.click();
  URL.revokeObjectURL(a.href);
});
carregarDemo();
</script>
</body>
</html>
`
