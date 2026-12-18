package main

// Page is the trilingual dashboard (EN default, PT, ES).
const Page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 2032 — Smart Home Autonomy Notebook</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#f8fafc;background:radial-gradient(900px 520px at 8%% -10%%,#fbbf2455,transparent),radial-gradient(760px 520px at 108%% 112%%,#fbbf2433,transparent),#070b14}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:12px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e2e8f0;font-weight:800;cursor:pointer}
.pill button.on{background:#fbbf24;color:#0b0f1a}.brand{padding:8px 12px;font-weight:900;letter-spacing:.04em}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 6px;line-height:1.05}.sub{color:#cbd5e1;max-width:760px;line-height:1.55;font-size:17px}
.layout{display:grid;grid-template-columns:minmax(0,6fr) minmax(0,6fr);gap:18px}.hero{text-align:center}
@media(max-width:820px){.layout{grid-template-columns:1fr}.hero{grid-row:auto;order:0}}
.card{background:rgba(255,255,255,.065);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);margin-top:18px;min-width:0}
.hero-art{width:100%%;max-width:460px;height:auto}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:12px}
.kpi{border-radius:20px;padding:16px;background:linear-gradient(150deg,rgba(255,255,255,.1),rgba(255,255,255,.03));border:1px solid #fbbf2466;min-width:0}
.kpi b{display:block;font-size:clamp(24px,4vw,38px);color:#fbbf24;overflow-wrap:anywhere}.kpi span{color:#cbd5e1;font-size:13px;line-height:1.35;display:block}
.row{display:flex;flex-wrap:wrap;gap:8px 14px;justify-content:space-between;align-items:center;padding:14px 16px;border-radius:18px;background:rgba(255,255,255,.055);margin-top:10px}
.row .det{color:#cbd5e1;font-size:14px;flex:1 1 260px;line-height:1.45}
.badge{border-radius:999px;padding:5px 12px;font-weight:800;font-size:13px;background:rgba(255,255,255,.1)}
.badge.good{color:#4ade80}.badge.watch{color:#facc15}.badge.critical{color:#f87171}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;flex:1 1 120px;min-width:90px}.bar i{display:block;height:100%%;background:linear-gradient(90deg,#fbbf24,#fff)}
textarea{width:100%%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.22);background:#0a0f1c;color:#f1f5f9;padding:14px;font-family:ui-monospace,monospace;font-size:13px}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:900;background:#fbbf24;color:#0b0f1a;cursor:pointer;margin:12px 8px 0 0}
.btn.ghost{background:rgba(255,255,255,.1);color:#f8fafc}.note{color:#a8b6c8;font-size:14px;line-height:1.6;margin-top:16px}
h2{margin:0 0 14px;font-size:22px}
</style></head><body><div class="wrap">
<header><div class="pill"><span class="brand">ARA 2032</span><span class="brand" data-i18n="local"></span></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="layout">
<section class="card hero"><svg viewBox="0 0 380 190" class="hero-art" aria-hidden="true"><path d="M70 104 L190 24 L310 104 V172 H70 Z" fill="rgba(255,255,255,.06)" stroke="#fbbf24" stroke-width="5" stroke-linejoin="round"/><line x1="190" y1="104" x2="190" y2="38" stroke="#fbbf24" stroke-width="3" opacity=".7"/><line x1="190" y1="104" x2="96" y2="104" stroke="#fbbf24" stroke-width="3" opacity=".7"/><line x1="190" y1="104" x2="284" y2="104" stroke="#fbbf24" stroke-width="3" opacity=".7"/><line x1="190" y1="104" x2="140" y2="158" stroke="#fbbf24" stroke-width="3" opacity=".7"/><line x1="190" y1="104" x2="240" y2="158" stroke="#fbbf24" stroke-width="3" opacity=".7"/><circle cx="190" cy="38" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/><circle cx="96" cy="104" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/><circle cx="284" cy="104" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/><circle cx="140" cy="158" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/><circle cx="240" cy="158" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/><circle cx="190" cy="104" r="11" fill="#111827" stroke="#fbbf24" stroke-width="5"/></svg></section>
<section class="card"><h2 data-i18n="metrics"></h2><div class="kpis" id="kpis"></div></section>
<section class="card"><h2 data-i18n="items"></h2><div id="rows"></div></section>
</div>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" spellcheck="false"></textarea><br>
<button class="btn" id="run" data-i18n="run"></button><button class="btn ghost" id="demoBtn" data-i18n="demo"></button>
<p id="msg" class="note" role="status"></p></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={"en": {"title": "Smart Home Autonomy Notebook", "subtitle": "Rules, sensors and failure modes — what still works when a sensor goes silent.", "metrics": "Key numbers", "items": "Breakdown", "score": "score", "good": "good", "watch": "watch", "critical": "critical", "tryhint": "Paste JSON like the example file and run it locally — nothing leaves this machine.", "run": "Run scenario", "demo": "Reload demo", "limits": "Honest limits: a local notebook audit of rules you describe. It does not control devices, is not a security or fire-safety system, and does not replace professional installation or official safety guidance.", "ok": "Scenario updated.", "err": "Invalid JSON or scenario.", "local": "Local only · 127.0.0.1", "try": "Try your own scenario", "m_sensors": "Sensors", "m_rules": "Rules", "m_conflicts": "Rule conflicts", "m_uncovered_critical": "Uncovered critical", "m_fallback_coverage_pct": "Fallback coverage (%)"}, "pt": {"title": "Caderno de Autonomia da Casa Inteligente", "subtitle": "Regras, sensores e modos de falha — o que continua funcionando quando um sensor silencia.", "metrics": "Números-chave", "items": "Detalhamento", "score": "nota", "good": "bom", "watch": "atenção", "critical": "crítico", "tryhint": "Cole um JSON como o do arquivo de exemplo e rode localmente — nada sai desta máquina.", "run": "Rodar cenário", "demo": "Recarregar demo", "limits": "Limites honestos: auditoria local de um caderno de regras descrito por você. Não controla dispositivos, não é sistema de segurança nem de incêndio, e não substitui instalação profissional nem orientações oficiais de segurança.", "ok": "Cenário atualizado.", "err": "JSON ou cenário inválido.", "local": "Só local · 127.0.0.1", "try": "Teste seu próprio cenário", "m_sensors": "Sensores", "m_rules": "Regras", "m_conflicts": "Conflitos de regras", "m_uncovered_critical": "Críticos sem cobertura", "m_fallback_coverage_pct": "Cobertura de alternativas (%)"}, "es": {"title": "Cuaderno de Autonomía del Hogar Inteligente", "subtitle": "Reglas, sensores y modos de fallo — qué sigue funcionando cuando un sensor se silencia.", "metrics": "Cifras clave", "items": "Detalle", "score": "nota", "good": "bueno", "watch": "atención", "critical": "crítico", "tryhint": "Pega un JSON como el del archivo de ejemplo y ejecútalo localmente — nada sale de esta máquina.", "run": "Ejecutar escenario", "demo": "Recargar demo", "limits": "Límites honestos: auditoría local de un cuaderno de reglas que describes. No controla dispositivos, no es un sistema de seguridad ni contra incendios, y no sustituye la instalación profesional ni las indicaciones oficiales de seguridad.", "ok": "Escenario actualizado.", "err": "JSON o escenario no válido.", "local": "Solo local · 127.0.0.1", "try": "Prueba tu propio escenario", "m_sensors": "Sensores", "m_rules": "Reglas", "m_conflicts": "Conflictos de reglas", "m_uncovered_critical": "Críticos sin cobertura", "m_fallback_coverage_pct": "Cobertura de alternativas (%)"}};
const DEMO_INPUT={"sensors": [{"name": "front-door", "kind": "contact", "critical": true}, {"name": "smoke-hall", "kind": "smoke", "critical": true}, {"name": "temp-living", "kind": "temperature", "critical": false}, {"name": "leak-bath", "kind": "water", "critical": true}, {"name": "motion-yard", "kind": "motion", "critical": false}], "rules": [{"name": "Lock at night", "sensor": "front-door", "target": "lock", "effect": "on", "fallback": "keypad code"}, {"name": "Smoke alarm", "sensor": "smoke-hall", "target": "alarm", "effect": "on", "fallback": "battery siren"}, {"name": "Heat on cold", "sensor": "temp-living", "target": "heater", "effect": "on", "fallback": ""}, {"name": "Heat off warm", "sensor": "temp-living", "target": "heater", "effect": "off", "fallback": ""}, {"name": "Shut water on leak", "sensor": "leak-bath", "target": "valve", "effect": "off", "fallback": "manual valve"}, {"name": "Yard light", "sensor": "motion-yard", "target": "yard-light", "effect": "on", "fallback": "timer"}], "scenarios": [{"name": "Door sensor offline", "offline": ["front-door"]}, {"name": "Smoke + leak offline", "offline": ["smoke-hall", "leak-bath"]}, {"name": "Comfort sensors offline", "offline": ["temp-living", "motion-yard"]}, {"name": "All online", "offline": []}]};
let lang=localStorage.getItem("ara2032-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c];});}
function fmt(v){return (typeof v==="number")?(Math.round(v*100)/100).toString():String(v);}
function render(){if(!data)return;const t=I18N[lang];
 document.getElementById("kpis").innerHTML=Object.keys(data.metrics).map(function(k){
  return '<div class="kpi"><b>'+esc(fmt(data.metrics[k]))+'</b><span>'+esc(t["m_"+k]||k)+'</span></div>';}).join("");
 document.getElementById("rows").innerHTML=data.items.map(function(it){
  const sc=Math.max(0,Math.min(100,it.score));
  return '<div class="row"><strong>'+esc(it.name)+'</strong><span class="badge '+esc(it.status)+'">'+esc(t[it.status]||it.status)+' · '+t.score+' '+fmt(it.score)+'</span><span class="bar"><i style="width:'+sc+'%"></i></span><span class="det">'+esc(it.detail)+'</span></div>';}).join("");}
function apply(){document.documentElement.lang=(lang==="pt"?"pt-BR":lang);
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n]||"";});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 render();}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara2032-lang",lang);apply();};});
function loadDemo(){fetch("/api/demo").then(function(r){return r.json();}).then(function(d){data=d;apply();});}
document.getElementById("demoBtn").onclick=loadDemo;
document.getElementById("run").onclick=function(){
 fetch("/api/audit",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value})
 .then(function(r){if(!r.ok)throw new Error("bad");return r.json();})
 .then(function(d){data=d;render();document.getElementById("msg").textContent=I18N[lang].ok;})
 .catch(function(){document.getElementById("msg").textContent=I18N[lang].err;});};
document.getElementById("input").value=JSON.stringify(DEMO_INPUT,null,2);
apply();loadDemo();
</script></body></html>
`
