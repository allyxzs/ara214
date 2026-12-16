package main

// UI: roxo vidro, agenda do dia em blocos, confirmados em número grande.
const Pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 214 · Eventos Comunitários</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,sans-serif;color:#f5f3ff;min-height:100vh;
background:radial-gradient(900px 520px at 12% -10%,#4c1d95 0,transparent 55%),
radial-gradient(800px 500px at 95% 0,#701a75 0,transparent 50%),#120826}
header{padding:26px 32px 4px;display:flex;gap:16px;align-items:center;flex-wrap:wrap}
h1{margin:0;font-size:30px;letter-spacing:-.5px}h1 span{color:#c4b5fd}
.sub{color:#b7a8e0;width:100%;margin:2px 0 0}
nav{display:flex;gap:8px;margin-left:auto}
nav button{background:#ffffff14;border:1px solid #ffffff2a;color:#ede9fe;border-radius:999px;
padding:8px 18px;font:inherit;cursor:pointer;backdrop-filter:blur(8px)}
nav button.ativo{background:linear-gradient(90deg,#8b5cf6,#d946ef);border-color:transparent;
box-shadow:0 0 24px #a855f766;color:#fff;font-weight:700}
main{display:grid;grid-template-columns:340px 1fr;gap:18px;padding:18px 32px 36px;max-width:1280px;margin:auto}
@media(max-width:880px){main{grid-template-columns:1fr}}
.vidro{background:linear-gradient(160deg,#ffffff1a,#ffffff07);border:1px solid #ffffff26;
border-radius:24px;padding:22px;backdrop-filter:blur(14px)}
.grande{font-size:110px;font-weight:850;line-height:.95;letter-spacing:-4px;
background:linear-gradient(90deg,#c4b5fd,#f0abfc);-webkit-background-clip:text;background-clip:text;color:transparent}
.meta{color:#b7a8e0;font-size:14px}
.bloco{display:grid;grid-template-columns:92px 1fr;gap:16px;margin:14px 0}
.hora{text-align:right;font-weight:800;font-size:19px;color:#ddd6fe}
.hora small{display:block;color:#9d8fd0;font-weight:500;font-size:13px}
.ev{border-radius:18px;padding:16px 18px;border:1px solid #ffffff22;position:relative;overflow:hidden}
.ev::before{content:"";position:absolute;left:0;top:0;bottom:0;width:6px;background:var(--cor)}
.ev h3{margin:0 0 4px;font-size:18px}
.barra{height:10px;border-radius:99px;background:#ffffff1c;margin:10px 0 6px;overflow:hidden}
.barra i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#8b5cf6,#e879f9)}
.chip{display:inline-block;border-radius:999px;padding:2px 11px;font-size:12px;font-weight:700;background:#ffffff1c}
.alerta{color:#fcd34d;font-size:14px;margin-top:6px}
textarea{width:100%;min-height:110px;background:#1b0f3acc;color:#ede9fe;border:1px solid #ffffff2a;
border-radius:14px;padding:12px;font:12px ui-monospace,monospace}
button.acao{background:linear-gradient(90deg,#8b5cf6,#d946ef);color:#fff;border:0;border-radius:999px;
padding:11px 24px;font:inherit;font-weight:700;cursor:pointer;box-shadow:0 0 24px #a855f755}
</style></head><body>
<header><h1>ARA 214 · Eventos <span>Comunitários</span></h1><nav id="filtros"></nav>
<p class="sub" id="sub">encontros presenciais e online bem organizados · 127.0.0.1:2140</p></header>
<main>
<section>
<div class="vidro"><div class="meta">confirmados no total</div>
<div class="grande" id="total">–</div>
<p class="meta" id="resumo"></p>
<p><b>Próximo encontro</b><br><span id="proximo"></span></p>
<div id="conflitos"></div></div>
<div class="vidro" style="margin-top:18px"><h2 style="margin-top:0">Planejar sua agenda</h2>
<p class="meta">Cole um JSON com <code>comunidade</code>, <code>referencia</code> e <code>eventos</code>
(formato, quando, capacidade, confirmados, local). Tudo local; token em link é mascarado.</p>
<textarea id="entrada" aria-label="JSON de eventos"></textarea>
<p><button class="acao" id="planejar">Montar agenda</button> <span class="meta" id="erro"></span></p></div>
</section>
<section class="vidro"><h2 style="margin:0">Agenda em blocos</h2>
<p class="meta">Cada bloco é um encontro, na ordem do relógio. A barra mostra a lotação.</p>
<div id="agenda"></div></section>
</main>
<script>
let dados=null,filtro='todos';
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const cores={aberto:'#a78bfa','quase-cheio':'#f59e0b',lotado:'#34d399',excedido:'#fb7185'};
function desenhar(){
 const lista=dados.eventos.filter(e=>filtro==='todos'||e.formato===filtro);
 document.getElementById('agenda').innerHTML=lista.map(e=>
  '<div class="bloco"><div class="hora">'+e.hora+'<small>'+e.dia+' · '+e.duracao_min+' min</small></div>'+
  '<div class="ev" style="--cor:'+cores[e.status]+'"><h3>'+esc(e.titulo)+'</h3>'+
  '<span class="chip">'+e.formato+'</span> <span class="chip">'+e.status+'</span> '+
  '<span class="meta">'+e.confirmados+'/'+e.capacidade+' confirmados'+(e.lista_espera?' · '+e.lista_espera+' na espera':'')+'</span>'+
  '<div class="barra"><i style="width:'+Math.min(100,e.ocupacao_pct)+'%"></i></div>'+
  '<span class="meta">'+e.ocupacao_pct+'% de ocupação'+(e.local?' · '+esc(e.local):'')+'</span>'+
  e.alertas.map(a=>'<div class="alerta">⚠ '+esc(a)+'</div>').join('')+'</div></div>').join('')
  ||'<p class="meta">Nenhum evento neste formato.</p>';}
function mostrar(d){dados=d;
 document.getElementById('total').textContent=d.total_confirmados;
 document.getElementById('resumo').textContent=d.total_eventos+' evento(s) · '+d.total_lista_espera+' pessoa(s) na lista de espera';
 document.getElementById('proximo').textContent=d.proximo_evento;
 document.getElementById('sub').textContent=d.comunidade+' · referência '+d.referencia+' · 127.0.0.1:2140';
 document.getElementById('conflitos').innerHTML=d.conflitos.length?
  '<p><b>Conflitos de horário</b></p>'+d.conflitos.map(c=>'<div class="alerta">⚠ '+esc(c)+'</div>').join(''):
  '<p class="meta">Sem conflitos de horário. 🎉</p>';
 const fs=['todos','presencial','online','hibrido'];
 document.getElementById('filtros').innerHTML=fs.map(f=>
  '<button data-f="'+f+'" class="'+(f===filtro?'ativo':'')+'">'+f+'</button>').join('');
 document.querySelectorAll('#filtros button').forEach(b=>b.onclick=()=>{filtro=b.dataset.f;mostrar(dados)});
 desenhar();}
fetch('/api/demo').then(r=>r.json()).then(mostrar);
document.getElementById('planejar').onclick=async()=>{
 const r=await fetch('/api/planejar',{method:'POST',body:document.getElementById('entrada').value});
 const d=await r.json();
 document.getElementById('erro').textContent=d.erro?('⚠️ '+d.erro):'';
 if(!d.erro){filtro='todos';mostrar(d);}};
</script></body></html>`
