package main

const I18NJSON = `{"en": {"title": "Oral Health Support", "subtitle": "Practical support for everyday oral care: kit gaps, a timed routine that fits your day, and a calm checklist.", "heroTitle": "Today's kit checklist", "heroText": "Tick what you have done. Small, finished steps beat a perfect plan you never start.", "progressTitle": "Kit progress", "kitDone": "Kit complete — you are set!", "kitGoing": "Keep going, one item at a time.", "pillFloss": "Floss", "pillBrush": "Soft brush", "pillTimer": "2-min timer", "item1": "Soft toothbrush", "item2": "Fluoride toothpaste", "item3": "Dental floss", "item4": "Interdental brush", "item5": "Tongue cleaner", "item6": "Two-minute timer", "stat1": "Kit ready", "stat2": "Missing items", "stat3": "Minutes / day", "stat4": "Steps today", "tryTitle": "Build my plan", "tryText": "Tell it your goal, what you own, minutes per day and flags (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Build plan", "runDemo": "Run demo", "result": "Your plan", "disclaimer": "Not medical advice. Pain, swelling, fever or bleeding that does not stop: see a dentist promptly.", "footer": "ARA 1148 · Local & private · 127.0.0.1:11480 · No account, no telemetry, no cloud."}, "pt": {"title": "Apoio de Saúde Bucal", "subtitle": "Suporte prático para o cuidado bucal do dia a dia: o que falta no kit, uma rotina cronometrada que cabe no seu dia e um checklist calmo.", "heroTitle": "Checklist do kit de hoje", "heroText": "Marque o que já fez. Passos pequenos e concluídos vencem um plano perfeito que nunca começa.", "progressTitle": "Progresso do kit", "kitDone": "Kit completo — você está pronto!", "kitGoing": "Continue, um item de cada vez.", "pillFloss": "Fio dental", "pillBrush": "Escova macia", "pillTimer": "Timer de 2 min", "item1": "Escova de dentes macia", "item2": "Pasta com flúor", "item3": "Fio dental", "item4": "Escova interdental", "item5": "Limpador de língua", "item6": "Timer de dois minutos", "stat1": "Kit pronto", "stat2": "Itens faltando", "stat3": "Minutos / dia", "stat4": "Passos hoje", "tryTitle": "Monte meu plano", "tryText": "Conte seu objetivo, o que você tem, minutos por dia e flags (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Montar plano", "runDemo": "Rodar demo", "result": "Seu plano", "disclaimer": "Não é aconselhamento médico. Dor, inchaço, febre ou sangramento que não para: procure um dentista prontamente.", "footer": "ARA 1148 · Local e privado · 127.0.0.1:11480 · Sem conta, sem telemetria, sem nuvem."}, "es": {"title": "Apoyo de Salud Bucal", "subtitle": "Apoyo práctico para el cuidado bucal diario: qué falta en el kit, una rutina cronometrada que encaja en tu día y una lista tranquila.", "heroTitle": "Lista del kit de hoy", "heroText": "Marca lo que ya hiciste. Pasos pequeños y terminados vencen a un plan perfecto que nunca empiezas.", "progressTitle": "Progreso del kit", "kitDone": "Kit completo — ¡ya estás listo!", "kitGoing": "Sigue, un ítem a la vez.", "pillFloss": "Hilo dental", "pillBrush": "Cepillo suave", "pillTimer": "Temporizador 2 min", "item1": "Cepillo de dientes suave", "item2": "Pasta con flúor", "item3": "Hilo dental", "item4": "Cepillo interdental", "item5": "Limpiador de lengua", "item6": "Temporizador de dos minutos", "stat1": "Kit listo", "stat2": "Ítems faltantes", "stat3": "Minutos / día", "stat4": "Pasos hoy", "tryTitle": "Arma mi plan", "tryText": "Cuéntale tu objetivo, qué tienes, minutos por día y banderas (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Armar plan", "runDemo": "Ejecutar demo", "result": "Tu plan", "disclaimer": "No es consejo médico. Dolor, hinchazón, fiebre o sangrado que no se detiene: acude pronto a un dentista.", "footer": "ARA 1148 · Local y privado · 127.0.0.1:11480 · Sin cuenta, sin telemetría, sin nube."}}`

const Pagina = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1148 · Oral Health Support</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(900px 500px at 90% -10%,#4a2118,#1c0f14 60%);color:#eef6f5;min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:22px 18px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(28px,5vw,46px);margin:4px 0;line-height:1.05}h1 .n{color:#ff7a59}
.sub{color:#b9cdc9;max-width:640px;line-height:1.5;margin:6px 0}
.langs{display:flex;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);padding:5px;border-radius:999px;backdrop-filter:blur(8px)}
.langs button{border:0;background:transparent;color:#cfe3df;padding:7px 14px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#ff7a59;color:#06231f}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px;margin-top:18px}
.card{background:linear-gradient(160deg,rgba(255,255,255,.09),rgba(255,255,255,.03));border:1px solid rgba(255,255,255,.13);border-radius:22px;padding:20px;box-shadow:0 18px 40px rgba(0,0,0,.35)}
.big{font-size:44px;font-weight:800;color:#ff7a59;line-height:1}
.lbl{color:#a9c2bd;font-size:13px;text-transform:uppercase;letter-spacing:.08em;margin-top:6px}
button.act{background:linear-gradient(90deg,#ff7a59,#ffc24b);color:#052723;border:0;border-radius:999px;padding:12px 22px;font-weight:800;cursor:pointer;font-size:15px}
button.ghost{background:rgba(255,255,255,.08);color:#eef6f5;border:1px solid rgba(255,255,255,.2);border-radius:999px;padding:11px 18px;font-weight:700;cursor:pointer}
textarea{width:100%;min-height:170px;background:rgba(0,0,0,.35);color:#dff3ef;border:1px solid rgba(255,255,255,.18);border-radius:14px;padding:12px;font-family:ui-monospace,monospace;font-size:13px}
pre{white-space:pre-wrap;word-break:break-word;background:rgba(0,0,0,.35);border-radius:14px;padding:14px;font-size:13px;max-height:380px;overflow:auto}
.warn{border-left:4px solid #ffb454;background:rgba(255,180,84,.1);padding:12px 16px;border-radius:12px;line-height:1.5}
.pill{display:inline-block;padding:5px 12px;border-radius:999px;background:rgba(255,255,255,.09);border:1px solid rgba(255,255,255,.16);margin:3px;font-size:13px}
footer{color:#8fa8a3;font-size:13px;margin-top:26px;line-height:1.6}
.kit{display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:18px}@media(max-width:760px){.kit{grid-template-columns:1fr}}
.check{display:grid;gap:10px}.item{display:flex;gap:12px;align-items:center;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.14);border-radius:16px;padding:14px;cursor:pointer}
.item input{width:22px;height:22px;accent-color:#ff7a59}
.bar{height:16px;background:rgba(255,255,255,.1);border-radius:999px;overflow:hidden}
.bar i{display:block;height:100%;width:0;background:linear-gradient(90deg,#ff7a59,#ffc24b);transition:width .3s}
</style></head><body><div class="wrap">
<header><div><div class="pill">ARA 1148 · 11xx · 127.0.0.1:11480</div>
<h1><span class="n">1148</span> <span data-i="title"></span></h1>
<p class="sub" data-i="subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="kit"><div class="card"><h2 data-i="heroTitle"></h2><p class="sub" data-i="heroText"></p>
<div class="check" id="check"></div></div>
<div class="card"><h2 data-i="progressTitle"></h2><div class="big" id="pct">0%</div>
<div class="bar"><i id="barFill"></i></div><p class="sub" id="kitMsg"></p>
<p><span class="pill" data-i="pillFloss"></span><span class="pill" data-i="pillBrush"></span><span class="pill" data-i="pillTimer"></span></p></div></section>
<section class="grid">
<div class="card"><div class="big" id="s1">—</div><div class="lbl" data-i="stat1"></div></div>
<div class="card"><div class="big" id="s2">—</div><div class="lbl" data-i="stat2"></div></div>
<div class="card"><div class="big" id="s3">—</div><div class="lbl" data-i="stat3"></div></div>
<div class="card"><div class="big" id="s4">—</div><div class="lbl" data-i="stat4"></div></div>
</section>
<section class="grid" style="grid-template-columns:repeat(auto-fit,minmax(300px,1fr))">
<div class="card"><h2 data-i="tryTitle"></h2><p class="sub" data-i="tryText"></p>
<textarea id="input" aria-label="JSON"></textarea>
<p><button class="act" id="run" data-i="analyze"></button> <button class="ghost" id="demoBtn" data-i="runDemo"></button></p></div>
<div class="card"><h2 data-i="result"></h2><pre id="out">…</pre></div>
</section>
<p class="warn" data-i="disclaimer"></p>
<footer data-i="footer"></footer>
</div>
<script>
const I18N={"en": {"title": "Oral Health Support", "subtitle": "Practical support for everyday oral care: kit gaps, a timed routine that fits your day, and a calm checklist.", "heroTitle": "Today's kit checklist", "heroText": "Tick what you have done. Small, finished steps beat a perfect plan you never start.", "progressTitle": "Kit progress", "kitDone": "Kit complete — you are set!", "kitGoing": "Keep going, one item at a time.", "pillFloss": "Floss", "pillBrush": "Soft brush", "pillTimer": "2-min timer", "item1": "Soft toothbrush", "item2": "Fluoride toothpaste", "item3": "Dental floss", "item4": "Interdental brush", "item5": "Tongue cleaner", "item6": "Two-minute timer", "stat1": "Kit ready", "stat2": "Missing items", "stat3": "Minutes / day", "stat4": "Steps today", "tryTitle": "Build my plan", "tryText": "Tell it your goal, what you own, minutes per day and flags (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Build plan", "runDemo": "Run demo", "result": "Your plan", "disclaimer": "Not medical advice. Pain, swelling, fever or bleeding that does not stop: see a dentist promptly.", "footer": "ARA 1148 · Local & private · 127.0.0.1:11480 · No account, no telemetry, no cloud."}, "pt": {"title": "Apoio de Saúde Bucal", "subtitle": "Suporte prático para o cuidado bucal do dia a dia: o que falta no kit, uma rotina cronometrada que cabe no seu dia e um checklist calmo.", "heroTitle": "Checklist do kit de hoje", "heroText": "Marque o que já fez. Passos pequenos e concluídos vencem um plano perfeito que nunca começa.", "progressTitle": "Progresso do kit", "kitDone": "Kit completo — você está pronto!", "kitGoing": "Continue, um item de cada vez.", "pillFloss": "Fio dental", "pillBrush": "Escova macia", "pillTimer": "Timer de 2 min", "item1": "Escova de dentes macia", "item2": "Pasta com flúor", "item3": "Fio dental", "item4": "Escova interdental", "item5": "Limpador de língua", "item6": "Timer de dois minutos", "stat1": "Kit pronto", "stat2": "Itens faltando", "stat3": "Minutos / dia", "stat4": "Passos hoje", "tryTitle": "Monte meu plano", "tryText": "Conte seu objetivo, o que você tem, minutos por dia e flags (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Montar plano", "runDemo": "Rodar demo", "result": "Seu plano", "disclaimer": "Não é aconselhamento médico. Dor, inchaço, febre ou sangramento que não para: procure um dentista prontamente.", "footer": "ARA 1148 · Local e privado · 127.0.0.1:11480 · Sem conta, sem telemetria, sem nuvem."}, "es": {"title": "Apoyo de Salud Bucal", "subtitle": "Apoyo práctico para el cuidado bucal diario: qué falta en el kit, una rutina cronometrada que encaja en tu día y una lista tranquila.", "heroTitle": "Lista del kit de hoy", "heroText": "Marca lo que ya hiciste. Pasos pequeños y terminados vencen a un plan perfecto que nunca empiezas.", "progressTitle": "Progreso del kit", "kitDone": "Kit completo — ¡ya estás listo!", "kitGoing": "Sigue, un ítem a la vez.", "pillFloss": "Hilo dental", "pillBrush": "Cepillo suave", "pillTimer": "Temporizador 2 min", "item1": "Cepillo de dientes suave", "item2": "Pasta con flúor", "item3": "Hilo dental", "item4": "Cepillo interdental", "item5": "Limpiador de lengua", "item6": "Temporizador de dos minutos", "stat1": "Kit listo", "stat2": "Ítems faltantes", "stat3": "Minutos / día", "stat4": "Pasos hoy", "tryTitle": "Arma mi plan", "tryText": "Cuéntale tu objetivo, qué tienes, minutos por día y banderas (sensitive, braces, dryMouth, pain, swelling).", "analyze": "Armar plan", "runDemo": "Ejecutar demo", "result": "Tu plan", "disclaimer": "No es consejo médico. Dolor, hinchazón, fiebre o sangrado que no se detiene: acude pronto a un dentista.", "footer": "ARA 1148 · Local y privado · 127.0.0.1:11480 · Sin cuenta, sin telemetría, sin nube."}};
const EXAMPLE={
  "goal": "build_habit",
  "owned": [
    "soft_brush",
    "fluoride_paste",
    "floss",
    "timer"
  ],
  "minutesPerDay": 8,
  "sensitive": true,
  "braces": false,
  "dryMouth": false,
  "pain": false,
  "swelling": false
};
let lang=localStorage.getItem("ara1148-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k}
function apply(){
 document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i]").forEach(e=>e.textContent=t(e.dataset.i));
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(window.onLang)window.onLang();
}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1148-lang",lang);apply();});
document.getElementById("input").value=JSON.stringify(EXAMPLE,null,2);
async function show(url,opts){
 const r=await fetch(url,opts);const d=await r.json();
 document.getElementById("out").textContent=JSON.stringify(d,null,2);
 const s=d.summary||d;
 ["s1","s2","s3","s4"].forEach((id,i)=>{const v=s["stat"+(i+1)];if(v!==undefined)document.getElementById(id).textContent=v;});
 return d;
}
document.getElementById("run").onclick=()=>show("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
document.getElementById("demoBtn").onclick=()=>show("/api/demo");
const ITEMS=["item1","item2","item3","item4","item5","item6"];
const check=document.getElementById("check");
ITEMS.forEach(k=>{const l=document.createElement("label");l.className="item";
 l.innerHTML="<input type='checkbox'><span data-item='"+k+"'></span>";
 l.querySelector("input").onchange=paintKit;check.appendChild(l)});
function paintKit(){document.querySelectorAll("[data-item]").forEach(e=>e.textContent=t(e.dataset.item));
 const boxes=[...check.querySelectorAll("input")];const done=boxes.filter(b=>b.checked).length;
 const pct=Math.round(done/boxes.length*100);
 document.getElementById("pct").textContent=pct+"%";
 document.getElementById("barFill").style.width=pct+"%";
 document.getElementById("kitMsg").textContent=pct===100?t("kitDone"):t("kitGoing");}
window.onLang=paintKit;
apply();show("/api/demo");
</script></body></html>
`
