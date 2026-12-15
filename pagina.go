package main

import "encoding/json"

// paginaHTML é a estação meteorológica caseira: tábua de madeira com
// relógio de parede, barômetro de latão e termômetro de tubo; embaixo,
// a caderneta de observações (controles) e o quadro de gatilhos.
// Sem CDN, sem fonte externa — tudo inline, só chama a API local.
func paginaHTML() string {
	exemplo, _ := json.Marshal(entradaDemo())
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 688 — Gatilhos Contextuais · estação meteorológica caseira</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, "Times New Roman", serif; color:#3a2612;
    background:#2e1f12 repeating-linear-gradient(90deg,#2e1f12 0 118px,#352413 118px 120px); }
  .tabua { max-width:1060px; margin:26px auto; padding:26px 30px 30px; border-radius:18px;
    background:linear-gradient(180deg,#8a5a33,#7a4e2b 60%,#6f4525);
    box-shadow: inset 0 0 0 4px #5d3a1e, inset 0 2px 0 #a9744a, 0 18px 40px rgba(0,0,0,.55); }
  .placa { text-align:center; background:#f4ead2; border:3px solid #5d3a1e; border-radius:12px;
    padding:14px 18px 10px; box-shadow: inset 0 0 0 2px #d8c49a; }
  .placa h1 { margin:0; font-size:30px; letter-spacing:.5px; }
  .placa p { margin:4px 0 2px; font-style:italic; color:#7a5c3d; }
  .instrumentos { display:flex; gap:22px; justify-content:center; align-items:flex-start;
    flex-wrap:wrap; margin:24px 0 6px; }
  .instrumento { text-align:center; }
  .instrumento figcaption { margin-top:6px; color:#f4ead2; font-size:14px; letter-spacing:2px;
    text-transform:uppercase; text-shadow:0 1px 2px rgba(0,0,0,.6); }
  .mostrador { background:#f7efdb; border-radius:50%; border:10px solid #4a2f18;
    box-shadow: inset 0 0 0 3px #c9ab7c, 0 8px 18px rgba(0,0,0,.45); }
  .termometro { background:#f7efdb; border:6px solid #4a2f18; border-radius:60px;
    box-shadow: inset 0 0 0 2px #c9ab7c, 0 8px 18px rgba(0,0,0,.45); }
  .caderneta { background:#fbf4df; border-radius:6px; padding:18px 22px; margin-top:22px;
    box-shadow:0 6px 16px rgba(0,0,0,.4);
    background-image: repeating-linear-gradient(180deg, transparent 0 27px, #e3d3ac 27px 28px); }
  .caderneta h2, .quadro h2 { margin:0 0 10px; font-size:20px; }
  .controles { display:grid; grid-template-columns:repeat(auto-fit,minmax(190px,1fr)); gap:14px 22px; }
  label { display:block; font-size:14px; font-variant:small-caps; letter-spacing:.6px; }
  label output { font-weight:bold; font-variant:normal; }
  input[type=range] { width:100%; accent-color:#b3542e; }
  select, textarea { width:100%; font:inherit; font-size:14px; background:#fffaf0;
    border:1.5px solid #b99b6b; border-radius:6px; padding:6px 8px; color:#3a2612; }
  textarea { font-family: ui-monospace, Menlo, Consolas, monospace; font-size:12px; height:150px; }
  .botoes { display:flex; gap:12px; flex-wrap:wrap; margin-top:14px; }
  button { font:inherit; font-weight:bold; cursor:pointer; border-radius:999px;
    border:2px solid #5d3a1e; padding:9px 20px; background:#e8a13a; color:#3a2612;
    box-shadow:0 3px 0 #5d3a1e; }
  button:active { transform:translateY(2px); box-shadow:0 1px 0 #5d3a1e; }
  button.secundario { background:#f4ead2; }
  .quadro { background:#f4ead2; border:3px solid #5d3a1e; border-radius:12px;
    padding:18px 22px; margin-top:22px; box-shadow: inset 0 0 0 2px #d8c49a; }
  .regra { border-top:1.5px dashed #b99b6b; padding:10px 2px; }
  .regra:first-of-type { border-top:none; }
  .regra .cabeca { display:flex; gap:10px; align-items:baseline; flex-wrap:wrap; }
  .pino { width:16px; height:16px; border-radius:50%; border:2px solid #8a5a33;
    background:#e5d7b8; flex:none; position:relative; top:2px; }
  .regra.disparou .pino { background:#e8a13a; box-shadow:0 0 10px #e8a13a; }
  .regra .nome { font-weight:bold; font-size:17px; }
  .regra .acao { font-style:italic; color:#6b4a2a; }
  .regra ul { margin:6px 0 2px 26px; padding:0; list-style:none; font-size:14px; }
  .ok { color:#3e7a3a; } .nao { color:#b3542e; }
  .resumo { font-size:17px; margin-bottom:6px; }
  .rodape { text-align:center; color:#e8dcc0; margin-top:18px; font-size:14px; font-style:italic; }
  .erro { color:#8f2d1d; font-weight:bold; }
</style>
</head>
<body>
<main class="tabua">
  <div class="placa">
    <h1>ARA 688 · Gatilhos Contextuais</h1>
    <p>estação meteorológica caseira — hora, clima, agenda e presença decidem o que dispara</p>
  </div>

  <div class="instrumentos">
    <figure class="instrumento">
      <svg class="mostrador" width="230" height="230" viewBox="0 0 230 230" role="img" aria-label="Relógio da estação">
        <circle cx="115" cy="115" r="104" fill="none" stroke="#c9ab7c" stroke-width="2"/>
        <g id="marcas-relogio" stroke="#4a2f18"></g>
        <line id="ponteiro-hora" x1="115" y1="115" x2="115" y2="58" stroke="#3a2612" stroke-width="7" stroke-linecap="round"/>
        <line id="ponteiro-minuto" x1="115" y1="115" x2="115" y2="34" stroke="#b3542e" stroke-width="4" stroke-linecap="round"/>
        <circle cx="115" cy="115" r="8" fill="#8a5a33" stroke="#4a2f18" stroke-width="2"/>
        <text id="relogio-digital" x="115" y="168" text-anchor="middle" font-family="Georgia,serif" font-size="20" fill="#4a2f18">07:10</text>
      </svg>
      <figcaption>relógio</figcaption>
    </figure>
    <figure class="instrumento">
      <svg class="mostrador" width="230" height="230" viewBox="0 0 230 230" role="img" aria-label="Barômetro da estação">
        <path d="M 35 165 A 92 92 0 0 1 195 165" fill="none" stroke="#c9ab7c" stroke-width="2"/>
        <g font-family="Georgia,serif" font-size="13" fill="#4a2f18" text-anchor="middle">
          <text x="48" y="150">chuva</text><text x="115" y="52">variável</text><text x="182" y="150">bom tempo</text>
        </g>
        <line id="agulha-barometro" x1="115" y1="150" x2="52" y2="104" stroke="#b3542e" stroke-width="4" stroke-linecap="round"/>
        <circle cx="115" cy="150" r="8" fill="#8a5a33" stroke="#4a2f18" stroke-width="2"/>
        <text id="barometro-leitura" x="115" y="196" text-anchor="middle" font-family="Georgia,serif" font-size="17" fill="#4a2f18">6 mm de chuva</text>
      </svg>
      <figcaption>barômetro</figcaption>
    </figure>
    <figure class="instrumento">
      <svg class="termometro" width="92" height="230" viewBox="0 0 92 230" role="img" aria-label="Termômetro da estação">
        <rect x="40" y="18" width="12" height="160" rx="6" fill="#e5d7b8" stroke="#b99b6b"/>
        <rect id="coluna-temp" x="43" y="110" width="6" height="68" fill="#b3542e"/>
        <circle cx="46" cy="196" r="17" fill="#b3542e" stroke="#8a5a33" stroke-width="3"/>
        <g font-family="Georgia,serif" font-size="12" fill="#4a2f18">
          <text x="60" y="30">40°</text><text x="60" y="98">20°</text><text x="60" y="166">0°</text>
        </g>
        <text id="temp-leitura" x="46" y="201" text-anchor="middle" font-size="11" font-weight="bold" fill="#fbf4df">18°</text>
      </svg>
      <figcaption>termômetro</figcaption>
    </figure>
  </div>

  <section class="caderneta">
    <h2>Caderneta de observações</h2>
    <div class="controles">
      <label>Hora <output id="saida-hora">07:10</output>
        <input type="range" id="ctl-hora" min="0" max="1439" step="10" value="430"></label>
      <label>Temperatura <output id="saida-temp">18 °C</output>
        <input type="range" id="ctl-temp" min="-5" max="40" step="1" value="18"></label>
      <label>Chuva <output id="saida-chuva">6 mm</output>
        <input type="range" id="ctl-chuva" min="0" max="30" step="1" value="6"></label>
      <label>Condição do céu
        <select id="ctl-condicao">
          <option value="ensolarado">ensolarado</option>
          <option value="nublado">nublado</option>
          <option value="chuva" selected>chuva</option>
          <option value="tempestade">tempestade</option>
          <option value="nevoa">névoa</option>
          <option value="neve">neve</option>
        </select></label>
      <label>Presença
        <select id="ctl-presenca">
          <option value="casa" selected>em casa</option>
          <option value="ausente">ninguém em casa</option>
        </select></label>
      <label>Dia da semana
        <select id="ctl-dia">
          <option value="seg" selected>segunda</option><option value="ter">terça</option>
          <option value="qua">quarta</option><option value="qui">quinta</option>
          <option value="sex">sexta</option><option value="sab">sábado</option>
          <option value="dom">domingo</option>
        </select></label>
    </div>
    <p style="margin:14px 0 6px">Regras, agenda e simulação (JSON editável — os controles acima ajustam o contexto):</p>
    <textarea id="entrada" spellcheck="false"></textarea>
    <div class="botoes">
      <button id="btn-avaliar">⚡ Avaliar gatilhos</button>
      <button id="btn-simular" class="secundario">Simular o dia</button>
    </div>
    <p class="erro" id="erro"></p>
  </section>

  <section class="quadro" id="quadro">
    <h2>Quadro de gatilhos</h2>
    <div id="resultado"><p class="resumo">Ajuste os instrumentos e aperte “Avaliar gatilhos”.</p></div>
  </section>

  <p class="rodape">Tudo local em 127.0.0.1:6880 — clima, agenda e presença são os que você informa; nenhuma ação real é executada.</p>
</main>
<script>
const EXEMPLO = ` + string(exemplo) + `;
const $ = id => document.getElementById(id);
$("entrada").value = JSON.stringify(EXEMPLO, null, 2);

// Marcas do relógio.
(function () {
  let s = "";
  for (let i = 0; i < 12; i++) {
    const a = i * Math.PI / 6, r1 = 88, r2 = i % 3 === 0 ? 72 : 80;
    s += '<line x1="' + (115 + r1 * Math.sin(a)) + '" y1="' + (115 - r1 * Math.cos(a)) +
         '" x2="' + (115 + r2 * Math.sin(a)) + '" y2="' + (115 - r2 * Math.cos(a)) +
         '" stroke-width="' + (i % 3 === 0 ? 4 : 2) + '"/>';
  }
  $("marcas-relogio").innerHTML = s;
})();

function fmtHora(min) {
  return String(Math.floor(min / 60)).padStart(2, "0") + ":" + String(min % 60).padStart(2, "0");
}
function girar(id, cx, cy, graus) {
  $(id).setAttribute("transform", "rotate(" + graus + " " + cx + " " + cy + ")");
}
function atualizarInstrumentos() {
  const min = +$("ctl-hora").value, temp = +$("ctl-temp").value, chuva = +$("ctl-chuva").value;
  $("saida-hora").textContent = fmtHora(min);
  $("relogio-digital").textContent = fmtHora(min);
  girar("ponteiro-hora", 115, 115, (min % 720) / 2);
  girar("ponteiro-minuto", 115, 115, (min % 60) * 6);
  $("saida-temp").textContent = temp + " °C";
  $("temp-leitura").textContent = temp + "°";
  const altura = Math.max(4, Math.min(160, (temp + 5) / 45 * 160));
  $("coluna-temp").setAttribute("y", 178 - altura);
  $("coluna-temp").setAttribute("height", altura);
  $("saida-chuva").textContent = chuva + " mm";
  $("barometro-leitura").textContent = chuva + " mm de chuva";
  // Agulha: 0 mm aponta "bom tempo" (direita), 30 mm aponta "chuva" (esquerda).
  const ang = 55 - Math.min(chuva, 30) / 30 * 110;
  girar("agulha-barometro", 115, 150, ang);
}
["ctl-hora", "ctl-temp", "ctl-chuva"].forEach(id => $(id).addEventListener("input", atualizarInstrumentos));
atualizarInstrumentos();

function montarEntrada() {
  const entrada = JSON.parse($("entrada").value);
  const emCasa = $("ctl-presenca").value === "casa";
  entrada.contexto = entrada.contexto || {};
  entrada.contexto.hora = fmtHora(+$("ctl-hora").value);
  entrada.contexto.dia_semana = $("ctl-dia").value;
  entrada.contexto.clima = Object.assign({}, entrada.contexto.clima, {
    condicao: $("ctl-condicao").value,
    temperatura_c: +$("ctl-temp").value,
    chuva_mm: +$("ctl-chuva").value
  });
  entrada.contexto.presenca = { em_casa: emCasa, pessoas: emCasa ? ["você"] : [] };
  return entrada;
}
async function chamar(rota) {
  $("erro").textContent = "";
  let entrada;
  try { entrada = montarEntrada(); }
  catch (e) { $("erro").textContent = "JSON inválido: " + e.message; return null; }
  const resp = await fetch(rota, { method: "POST", headers: { "content-type": "application/json" },
    body: JSON.stringify(entrada) });
  const dados = await resp.json();
  if (!resp.ok) { $("erro").textContent = dados.erro || "erro inesperado"; return null; }
  return dados;
}
function esc(s) { return String(s).replace(/[&<>"]/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c])); }

$("btn-avaliar").addEventListener("click", async () => {
  const av = await chamar("/api/avaliar");
  if (!av) return;
  let html = '<p class="resumo">' + esc(av.resumo) + ":</p>";
  for (const r of av.resultados) {
    html += '<div class="regra' + (r.disparou ? " disparou" : "") + '"><div class="cabeca">' +
      '<span class="pino"></span><span class="nome">' + esc(r.nome) + '</span>' +
      '<span class="acao">→ ' + esc(r.acao) + '</span></div><ul>';
    for (const m of r.motivos) {
      html += '<li class="' + (m.ok ? "ok" : "nao") + '">' + (m.ok ? "✓" : "✗") + " " +
        esc(m.condicao) + ": " + esc(m.detalhe) + "</li>";
    }
    html += "</ul></div>";
  }
  $("resultado").innerHTML = html;
});
$("btn-simular").addEventListener("click", async () => {
  const sim = await chamar("/api/simular");
  if (!sim) return;
  let html = '<p class="resumo">Simulação do dia — ' + esc(sim.resumo) + ":</p>";
  for (const m of sim.momentos) {
    html += '<div class="regra' + (m.disparadas.length ? " disparou" : "") + '"><div class="cabeca">' +
      '<span class="pino"></span><span class="nome">' + esc(m.hora) + '</span>' +
      '<span class="acao">' + (m.disparadas.length ? esc(m.disparadas.join(", ")) : "nenhuma regra") +
      "</span></div></div>";
  }
  $("resultado").innerHTML = html;
});
</script>
</body>
</html>
`
}
