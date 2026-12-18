package main

// Page is the trilingual EN/PT/ES interface (English default).
const page = `<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>ARA 1876 — Urban Mobility Lab</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,Segoe UI,Roboto,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#4ade8033,transparent),#070b16;color:#eef2ff}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px)}
h1{margin:0;font-size:clamp(26px,4vw,42px);letter-spacing:-.02em}h1 em{color:#4ade80;font-style:normal}
.sub{color:#aab6d3;max-width:640px;margin:6px 0 0}.pill{display:inline-block;padding:5px 12px;border:1px solid #4ade8088;border-radius:999px;color:#4ade80;font-size:13px}
.langs{display:flex;gap:6px;align-items:center;flex-wrap:wrap}.langs button{background:rgba(255,255,255,.07);color:#eef2ff;border:1px solid rgba(255,255,255,.2);padding:8px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#4ade80;color:#0b1020;border-color:#4ade80}
.wrap{display:grid;gap:18px;padding:0 clamp(16px,4vw,44px) 34px;align-items:start}
@media(max-width:820px){.wrap{grid-template-columns:1fr!important}.hero{grid-column:auto!important;grid-row:auto!important}}
.card{background:linear-gradient(160deg,rgba(255,255,255,.09),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.14);border-radius:24px;padding:20px;backdrop-filter:blur(10px);box-shadow:0 18px 44px rgba(0,0,0,.35)}
.hero svg{width:100%;height:auto;display:block}.cap{color:#aab6d3;margin:10px 2px 0}
.ctl{display:block;margin:16px 0}.ctl span{color:#c7d2ee}.ctl b{color:#4ade80;margin-left:8px;font-size:20px}
input[type=range]{width:100%;accent-color:#4ade80;height:34px}
button.run{background:#4ade80;color:#0b1020;border:0;border-radius:999px;padding:12px 24px;font-weight:800;cursor:pointer;font-size:16px}
.big{font-size:clamp(34px,5vw,54px);font-weight:850;color:#4ade80;line-height:1.05;overflow-wrap:anywhere}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;align-items:baseline;padding:12px 0;border-bottom:1px solid rgba(255,255,255,.09)}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.12);overflow:hidden;flex:1 1 140px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#4ade80,#fff);border-radius:99px}
.mut{color:#aab6d3;font-size:14px}footer{padding:0 clamp(16px,4vw,44px) 30px;color:#8b98b8;font-size:14px}
.wrap{grid-template-columns:1fr 1fr}.hero{grid-column:1/-1;order:3}
</style></head><body>
<header><div><span class="pill">ARA 1876 · 127.0.0.1:18760</span><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="langs" aria-label="Language"><span class="mut" data-i18n="lang"></span><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main class="wrap">
<section class="card hero"><svg viewBox="0 0 640 260" role="img"><rect x="20" y="30" width="70" height="200" rx="14" fill="#94a3b8"/><rect x="100" y="30" width="60" height="200" rx="14" fill="#4ade80"/><rect x="170" y="30" width="90" height="200" rx="14" fill="#38bdf8"/><rect x="270" y="30" width="230" height="200" rx="14" fill="#f87171"/><rect x="510" y="30" width="110" height="200" rx="14" fill="#a78bfa"/><text x="55" y="140" fill="#0b1020" font-size="15" text-anchor="middle" transform="rotate(-90 55 130)">WALK</text><text x="130" y="140" fill="#0b1020" font-size="15" text-anchor="middle" transform="rotate(-90 130 130)">BIKE</text><text x="215" y="140" fill="#0b1020" font-size="15" text-anchor="middle" transform="rotate(-90 215 130)">BUS</text><text x="385" y="140" fill="#0b1020" font-size="17" text-anchor="middle">CAR</text><text x="565" y="140" fill="#0b1020" font-size="15" text-anchor="middle" transform="rotate(-90 565 130)">METRO</text><rect id="heroMark" x="270" y="30" width="230" height="200" rx="14" fill="none" stroke="#fff" stroke-width="3"/></svg><p class="cap" data-i18n="hero"></p></section>
<section class="card"><label class="ctl"><span data-i18n="slider1"></span><b id="val1"></b><input id="slider1" type="range" min="0" max="50" step="1" value="20" data-field="shift_pct" data-unit="%"></label><button class="run" id="runBtn" data-i18n="run"></button>
<p class="mut" data-i18n="best"></p><div class="big" id="best">—</div>
<p class="mut"><span data-i18n="primary"></span>: <b id="primary">—</b><br><span data-i18n="secondary"></span>: <b id="secondary">—</b></p></section>
<section class="card"><h2 data-i18n="results"></h2><div id="rows"></div>
<h3 data-i18n="warnings"></h3><ul id="warn"></ul></section>
</main><footer data-i18n="footer"></footer>
<script>
var I18N={en:{run:"Recalculate",results:"Results",score:"Score",best:"Best pick",warnings:"Warnings",none:"No warnings for this scenario.",footer:"Local only · 127.0.0.1 · no account, no tracking, your data never leaves this machine.",lang:"Language",primary:"CO2 saved / day",secondary:"Street space freed",title:"Urban Mobility Lab",subtitle:"Slice the street and see who really takes the space.",hero:"Street cross-section: band width is space per person.",slider1:"Car trips shifted to bus+bike",v_efficient:"Space-efficient",v_balanced:"Middle of the street",v_hungry:"Space-hungry",w_car_space:"Cars take over half of all street space in this scenario.",w_slow_bus:"Buses average under 18 km/h — a dedicated lane would help."},pt:{run:"Recalcular",results:"Resultados",score:"Pontuação",best:"Melhor escolha",warnings:"Alertas",none:"Sem alertas neste cenário.",footer:"Só local · 127.0.0.1 · sem conta, sem rastreio, seus dados nunca saem desta máquina.",lang:"Idioma",primary:"CO2 economizado / dia",secondary:"Espaço de rua liberado",title:"Laboratório de Mobilidade Urbana",subtitle:"Fatie a rua e veja quem realmente ocupa o espaço.",hero:"Corte da rua: a largura da faixa é o espaço por pessoa.",slider1:"Viagens de carro para ônibus+bici",v_efficient:"Eficiente em espaço",v_balanced:"Meio da rua",v_hungry:"Devorador de espaço",w_car_space:"Carros ocupam mais da metade do espaço de rua neste cenário.",w_slow_bus:"Ônibus abaixo de 18 km/h de média — uma faixa exclusiva ajudaria."},es:{run:"Recalcular",results:"Resultados",score:"Puntuación",best:"Mejor opción",warnings:"Avisos",none:"Sin avisos en este escenario.",footer:"Solo local · 127.0.0.1 · sin cuenta, sin rastreo, tus datos nunca salen de esta máquina.",lang:"Idioma",primary:"CO2 ahorrado / día",secondary:"Espacio vial liberado",title:"Laboratorio de Movilidad Urbana",subtitle:"Corta la calle y mira quién ocupa realmente el espacio.",hero:"Corte de la calle: el ancho de la banda es el espacio por persona.",slider1:"Viajes en coche a bus+bici",v_efficient:"Eficiente en espacio",v_balanced:"Mitad de la calle",v_hungry:"Devorador de espacio",w_car_space:"Los coches ocupan más de la mitad del espacio vial en este escenario.",w_slow_bus:"Autobuses por debajo de 18 km/h de media — un carril exclusivo ayudaría."}};
var DEMO={"shift_pct":20,"modes":[{"name":"Car","trips":42000,"avg_km":8.5,"speed_kmh":24,"space_m2":12.5,"co2_g_pkm":171,"cost_per_trip":9.8},{"name":"Bus","trips":26000,"avg_km":7.2,"speed_kmh":17,"space_m2":1.8,"co2_g_pkm":68,"cost_per_trip":4.4},{"name":"Metro","trips":31000,"avg_km":9.6,"speed_kmh":34,"space_m2":0.9,"co2_g_pkm":29,"cost_per_trip":4.4},{"name":"Bike","trips":12000,"avg_km":3.4,"speed_kmh":15,"space_m2":1.2,"co2_g_pkm":0,"cost_per_trip":0.6},{"name":"Walk","trips":18000,"avg_km":1.1,"speed_kmh":4.8,"space_m2":0.8,"co2_g_pkm":0,"cost_per_trip":0}]};
var lang=localStorage.getItem("ara1876-lang")||"en"; if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function applyLang(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"));});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.className=b.getAttribute("data-lang")===lang?"on":"";});
 document.querySelectorAll("input[type=range]").forEach(function(s,i){document.getElementById("val"+(i+1)).textContent=s.value+s.getAttribute("data-unit");});}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.getAttribute("data-lang");localStorage.setItem("ara1876-lang",lang);applyLang();run();};});
function payload(){var p=JSON.parse(JSON.stringify(DEMO));
 document.querySelectorAll("input[type=range]").forEach(function(s){p[s.getAttribute("data-field")]=parseFloat(s.value);});return p;}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}
function run(){applyLang();
 var s=document.querySelector("input[type=range]");var mark=document.getElementById("heroMark");
 if(mark&&s){var f=(parseFloat(s.value)-parseFloat(s.min))/(parseFloat(s.max)-parseFloat(s.min)||1);
  if(mark.tagName==="circle")mark.setAttribute("cx",60+f*520);else mark.setAttribute("width",40+f*480);}
 fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
 .then(function(r){return r.json();}).then(function(d){
  document.getElementById("best").textContent=d.best;
  document.getElementById("primary").textContent=d.primary;
  document.getElementById("secondary").textContent=d.secondary;
  document.getElementById("rows").innerHTML=d.items.map(function(it){
   return '<div class="row"><b>'+esc(it.name)+'</b><span class="mut">'+esc(it.detail)+'</span><div class="bar"><i style="width:'+Math.max(0,Math.min(100,it.score))+'%"></i></div><span>'+t("score")+" "+it.score+'</span><span class="pill">'+esc(t("v_"+it.verdict))+"</span></div>";}).join("");
  document.getElementById("warn").innerHTML=d.warnings.length?d.warnings.map(function(w){return "<li>"+esc(t("w_"+w))+"</li>";}).join(""):"<li>"+esc(t("none"))+"</li>";
 }).catch(function(){document.getElementById("best").textContent="—";});}
document.getElementById("runBtn").onclick=run;
document.querySelectorAll("input[type=range]").forEach(function(s){s.oninput=run;});
applyLang();run();
</script></body></html>
`
