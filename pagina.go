package main

// Trilingual page for ARA 1300 (EN default, PT, ES) — sepia archive timeline.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1300 — Local History Curator</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Georgia,serif;background:radial-gradient(900px 500px at 10% -10%,#92400e66,transparent),radial-gradient(800px 520px at 110% 110%,#78350f66,transparent),#171006;color:#fff7e6}
.wrap{max-width:1200px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,244,214,.08);border:1px solid rgba(253,230,138,.28);border-radius:999px;padding:6px;backdrop-filter:blur(12px);font-family:system-ui,sans-serif}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#f59e0b,#fbbf24);color:#2a1703}
h1{font-size:clamp(32px,5.2vw,56px);margin:20px 0 4px;color:#fde68a;text-shadow:0 0 26px #f59e0b66}
.sub{color:#e7d3ac;max-width:760px;line-height:1.6;font-family:system-ui,sans-serif}
.stats{display:flex;flex-wrap:wrap;gap:14px;margin:18px 0;font-family:system-ui,sans-serif}
.stat{background:rgba(255,244,214,.07);border:1px solid rgba(253,230,138,.25);border-radius:24px;padding:16px 24px;backdrop-filter:blur(14px)}
.stat b{font-size:42px;display:block;line-height:1;color:#fbbf24}.stat span{color:#e7d3ac;font-size:14px}
.card{background:rgba(255,244,214,.06);border:1px solid rgba(253,230,138,.24);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px}
.tl{position:relative;height:190px;margin:10px 8px 0}
.tl:before{content:"";position:absolute;left:0;right:0;top:92px;height:5px;border-radius:99px;background:linear-gradient(90deg,#92400e,#f59e0b,#fde68a);box-shadow:0 0 18px #f59e0b88}
.dot{position:absolute;top:92px;transform:translate(-50%,-50%);border:2px solid #fff7e6;border-radius:50%;cursor:pointer;padding:0}
.dot.sel{outline:3px solid #fbbf24}
.lab{position:absolute;transform:translateX(-50%);text-align:center;width:130px;font-family:system-ui,sans-serif;font-size:12px;color:#e7d3ac}
.lab b{display:block;color:#fde68a;font-size:15px}
.meters{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:14px;font-family:system-ui,sans-serif}
.meter{border-radius:20px;padding:16px;background:rgba(0,0,0,.25);border:1px solid rgba(253,230,138,.22)}
.meter b{font-size:34px;display:block;color:#fbbf24}
.bar{height:11px;border-radius:99px;background:rgba(255,244,214,.16);margin-top:10px;overflow:hidden}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#d97706,#fde68a)}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(0,0,0,.25);margin-top:10px;cursor:pointer;border:1px solid transparent;font-family:system-ui,sans-serif}
.row.sel{border-color:#f59e0b}.badge{border-radius:999px;padding:3px 12px;font-weight:800;font-size:13px}
.urgent{background:#dc2626;color:#fff}.high{background:#f97316;color:#2a1703}.medium{background:#facc15;color:#2a1703}.low{background:#a16207;color:#fff7e6}
textarea{width:100%;min-height:120px;border-radius:16px;border:1px solid rgba(253,230,138,.3);background:#1d1204;color:#fff7e6;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:850;background:linear-gradient(90deg,#d97706,#fbbf24);color:#2a1703;cursor:pointer;margin-top:12px;font-family:system-ui,sans-serif}
.note{color:#d9c08d;font-size:14px;line-height:1.6;margin-top:14px;font-family:system-ui,sans-serif}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1300 · 13xx</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="stats" id="stats"></div>
<section class="card"><h2 data-i18n="timeline"></h2><div class="tl" id="tl"></div></section>
<section class="card"><h2><span data-i18n="detail"></span> — <span id="dname">–</span></h2>
<p class="note" id="dmeta"></p><div class="meters" id="meters"></div><ul id="actions"></ul></section>
<section class="card"><h2 data-i18n="ranking"></h2><div id="rows"></div></section>
<section class="card"><h2 data-i18n="try_title"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button><p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Local History Curator", "subtitle": "A sepia archive room for your town's memory: select, contextualize and prioritize local-history items on a timeline — private and offline.", "timeline": "Collection timeline", "detail": "Selected item", "ranking": "Curation priority ranking", "try_title": "Curate your collection", "tryhint": "Paste JSON like the example ({\"items\":[...]}) with scores 0–10 and curate locally.", "run": "Curate", "items": "items", "span": "years of span", "urgent": "urgent", "notdigitized": "not digitized", "priority": "priority", "significance": "Significance", "fragility": "Fragility", "provenance": "Provenance", "place": "Place", "condition": "Condition", "age": "years old", "digitized": "digitized", "not_digitized": "not digitized", "before_1900": "before 1900", "document": "document", "photo": "photo", "object": "object", "audio": "audio", "building": "building", "urgent_l": "urgent", "high": "high", "medium": "medium", "low": "low", "stabilize": "Stabilize / conserve first", "digitize": "Digitize with a preservation copy", "research_provenance": "Research provenance and donors", "exhibit": "Candidate for exhibition", "contextualize": "Write context label (who, where, why it matters)", "ok": "Curation updated.", "err": "Invalid JSON or scores.", "limits": "Honest limits: a local curation organizer based on scores you provide. It does not authenticate items, date them scientifically or replace archivists, historians or heritage authorities; fragile originals need professional conservation advice.", "1900_1949": "1900–1949", "1950_1999": "1950–1999", "2000_plus": "2000+"}, "pt": {"title": "Curador de História Local", "subtitle": "Sala de arquivo em sépia para a memória da sua cidade: selecione, contextualize e priorize itens de história local numa linha do tempo — privado e offline.", "timeline": "Linha do tempo do acervo", "detail": "Item selecionado", "ranking": "Ranking de prioridade de curadoria", "try_title": "Faça a curadoria do seu acervo", "tryhint": "Cole JSON como o exemplo ({\"items\":[...]}) com notas 0–10 e faça a curadoria localmente.", "run": "Curar acervo", "items": "itens", "span": "anos de amplitude", "urgent": "urgentes", "notdigitized": "não digitalizados", "priority": "prioridade", "significance": "Significado", "fragility": "Fragilidade", "provenance": "Procedência", "place": "Local", "condition": "Estado", "age": "anos", "digitized": "digitalizado", "not_digitized": "não digitalizado", "before_1900": "antes de 1900", "document": "documento", "photo": "foto", "object": "objeto", "audio": "áudio", "building": "edificação", "urgent_l": "urgente", "high": "alta", "medium": "média", "low": "baixa", "stabilize": "Estabilizar / conservar primeiro", "digitize": "Digitalizar com cópia de preservação", "research_provenance": "Pesquisar procedência e doadores", "exhibit": "Candidato a exposição", "contextualize": "Escrever etiqueta de contexto (quem, onde, por que importa)", "ok": "Curadoria atualizada.", "err": "JSON ou notas inválidas.", "limits": "Limites honestos: organizador local de curadoria a partir de notas que você fornece. Não autentica itens, não data cientificamente nem substitui arquivistas, historiadores ou órgãos de patrimônio; originais frágeis pedem orientação profissional de conservação.", "1900_1949": "1900–1949", "1950_1999": "1950–1999", "2000_plus": "2000+"}, "es": {"title": "Curador de Historia Local", "subtitle": "Sala de archivo sepia para la memoria de tu ciudad: selecciona, contextualiza y prioriza piezas de historia local en una línea de tiempo — privado y sin conexión.", "timeline": "Línea de tiempo de la colección", "detail": "Pieza seleccionada", "ranking": "Ranking de prioridad de curaduría", "try_title": "Curar tu colección", "tryhint": "Pega JSON como el ejemplo ({\"items\":[...]}) con notas 0–10 y cura localmente.", "run": "Curar", "items": "piezas", "span": "años de amplitud", "urgent": "urgentes", "notdigitized": "sin digitalizar", "priority": "prioridad", "significance": "Significado", "fragility": "Fragilidad", "provenance": "Procedencia", "place": "Lugar", "condition": "Estado", "age": "años", "digitized": "digitalizada", "not_digitized": "sin digitalizar", "before_1900": "antes de 1900", "document": "documento", "photo": "foto", "object": "objeto", "audio": "audio", "building": "edificación", "urgent_l": "urgente", "high": "alta", "medium": "media", "low": "baja", "stabilize": "Estabilizar / conservar primero", "digitize": "Digitalizar con copia de preservación", "research_provenance": "Investigar procedencia y donantes", "exhibit": "Candidata a exposición", "contextualize": "Escribir etiqueta de contexto (quién, dónde, por qué importa)", "ok": "Curaduría actualizada.", "err": "JSON o notas no válidas.", "limits": "Límites honestos: organizador local de curaduría a partir de notas que aportas. No autentica piezas, no las data científicamente ni sustituye a archiveros, historiadores u organismos de patrimonio; los originales frágiles necesitan asesoría profesional de conservación.", "1900_1949": "1900–1949", "1950_1999": "1950–1999", "2000_plus": "2000+"}};
const COLORS={document:"#f59e0b",photo:"#fbbf24",object:"#d97706",audio:"#fde68a",building:"#b45309"};
let lang=localStorage.getItem("ara1300-lang")||"en"; if(!I18N[lang])lang="en";
let data=null,sel=0;
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],tl=data.timeline;
 document.getElementById("stats").innerHTML=[[data.count,t.items],[data.span_years,t.span],[data.urgent,t.urgent],[data.not_digitized,t.notdigitized]]
  .map(x=>'<div class="stat"><b>'+x[0]+'</b><span>'+x[1]+'</span></div>').join("");
 const min=tl[0].year,max=tl[tl.length-1].year||min+1;
 document.getElementById("tl").innerHTML=tl.map((c,i)=>{
  const x=4+92*(max===min?0.5:(c.year-min)/(max-min)),r=11+c.priority/7,up=i%2===0;
  return '<button class="dot'+(i===sel?" sel":"")+'" data-i="'+i+'" title="'+esc(c.title)+'" style="left:'+x+'%;width:'+r+'px;height:'+r+'px;background:'+(COLORS[c.type]||"#f59e0b")+'"></button>'
   +'<div class="lab" style="left:'+x+'%;'+(up?"top:6px":"bottom:2px")+'"><b>'+c.year+'</b>'+esc(c.title)+'</div>';}).join("");
 const c=tl[sel];
 document.getElementById("dname").textContent=c.title;
 document.getElementById("dmeta").textContent=c.year+" · "+t[c.era]+" · "+c.age+" "+t.age+" · "+t.place+": "+c.place+" · "+t[c.type]+" · "+t.condition+": "+c.condition+" · "+(c.digitized?t.digitized:t.not_digitized);
 document.getElementById("meters").innerHTML=[["priority",c.priority/10],["significance",c.significance],["fragility",c.fragility],["provenance",c.provenance]]
  .map(m=>'<div class="meter"><span>'+t[m[0]]+'</span><b>'+(m[0]==="priority"?c.priority.toFixed(1):m[1].toFixed(1))+'</b><div class="bar"><i style="width:'+(m[1]*10)+'%"></i></div></div>').join("");
 document.getElementById("actions").innerHTML=c.actions.map(a=>"<li>"+t[a]+"</li>").join("");
 document.getElementById("rows").innerHTML=data.ranking.map(r=>{
  const i=tl.indexOf(r);
  return '<div class="row'+(i===sel?" sel":"")+'" data-i="'+i+'"><strong>'+r.year+" · "+esc(r.title)+'</strong><span>'+t.priority+" "+r.priority.toFixed(1)+' <span class="badge '+r.level+'">'+t[r.level==="urgent"?"urgent_l":r.level]+'</span></span></div>';}).join("");
 document.querySelectorAll("[data-i]").forEach(e=>e.onclick=()=>{sel=+e.dataset.i;render();});}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1300-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/curate",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); sel=0; render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
document.getElementById("input").value=JSON.stringify({items:[{title:"Foto da praça",year:1932,place:"Praça Matriz",type:"photo",condition:"fading",significance:8.5,fragility:7.9,provenance:5.5,digitized:false}]},null,2);
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();}); apply();
</script></body></html>
`
