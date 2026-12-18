package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1548 — Strike Rights Explainer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#4a3803,transparent),radial-gradient(820px 520px at 112% 112%,#33270a,transparent),#141005;color:#fef9c3}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(250,204,21,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#fde68a;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#facc15,#f59e0b);color:#2a1e02}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#e7d488;max-width:760px;line-height:1.55}
.warn{margin-top:16px;padding:14px 18px;border-radius:18px;border:1px solid rgba(250,204,21,.55);background:rgba(250,204,21,.10);color:#fef3c7;line-height:1.55;font-weight:600}
.board{display:flex;flex-wrap:wrap;gap:26px;margin-top:30px;align-items:flex-start}
.sign{flex:1 1 300px;max-width:380px;display:flex;flex-direction:column;align-items:center}
.placard{width:100%;border-radius:14px;padding:20px 20px 16px;color:#241a02;background:linear-gradient(160deg,#fde047,#facc15 55%,#eab308);box-shadow:0 22px 44px rgba(0,0,0,.5);border:3px solid #713f12}
.sign:nth-child(odd) .placard{transform:rotate(-2.2deg)}
.sign:nth-child(even) .placard{transform:rotate(1.8deg)}
.sign:nth-child(3n) .placard{transform:rotate(-.8deg)}
.stick{width:16px;height:74px;background:linear-gradient(90deg,#92600f,#c98a2b,#92600f);border-radius:0 0 6px 6px;box-shadow:0 10px 18px rgba(0,0,0,.45)}
.placard .act{font-size:13px;font-weight:800;letter-spacing:.1em;text-transform:uppercase}
.placard .big{font-size:58px;font-weight:900;line-height:1.05}
.placard .verdict{font-size:21px;font-weight:900;text-transform:uppercase}
.placard .meta{font-size:14px;font-weight:600;line-height:1.5;margin-top:6px}
.grid{display:grid;grid-template-columns:minmax(290px,430px) 1fr;gap:18px;margin-top:26px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(250,204,21,.25);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35)}
label{display:block;font-size:13px;text-transform:uppercase;letter-spacing:.07em;color:#e7d488;margin:14px 0 6px}
select,input[type=date]{width:100%;border-radius:14px;border:1px solid rgba(250,204,21,.4);background:#1d1503;color:#fef9c3;padding:11px 13px;font-size:16px}
.check{display:flex;flex-wrap:wrap;gap:9px;align-items:center;margin-top:12px;font-size:15px}
.check input{width:20px;height:20px;accent-color:#facc15}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#facc15,#f59e0b);color:#2a1e02;cursor:pointer;margin-top:18px;margin-right:8px}
.btn.ghost{background:transparent;border:1px solid rgba(250,204,21,.6);color:#fde68a}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;align-items:center;padding:12px 15px;border-radius:15px;background:rgba(255,255,255,.05);margin-top:9px;border-left:6px solid #facc15}
.row.ok{border-color:#22c55e}.row.warnst{border-color:#f59e0b}.row.missing{border-color:#ef4444}
.badge{font-weight:800;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.timeline{display:flex;flex-wrap:wrap;gap:10px;margin-top:12px}
.mile{flex:1 1 150px;border-radius:16px;padding:13px;background:rgba(250,204,21,.09);border:1px solid rgba(250,204,21,.3)}
.mile b{display:block;font-size:19px}.mile span{font-size:13px;color:#e7d488;text-transform:uppercase;letter-spacing:.06em}
.note{color:#cbb96a;font-size:14px;line-height:1.55;margin-top:18px}
h2{margin:4px 0 8px;font-size:23px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 12px">ARA 1548</strong></div>
<div class="pill" id="langs"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></div></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="warn" data-i18n="disclaimer"></div>
<h2 style="margin-top:28px" data-i18n="board_title"></h2>
<div class="board" id="board"></div>
<div class="grid">
<section class="card"><h2 data-i18n="form_title"></h2>
<label data-i18n="activity"></label><select id="activity"></select>
<label data-i18n="notice_date"></label><input type="date" id="notice_date" value="2026-12-15">
<label data-i18n="planned_start"></label><input type="date" id="planned_start" value="2026-12-19">
<div id="checks"></div>
<button class="btn" id="explain" data-i18n="explain_btn"></button>
<button class="btn ghost" id="demo" data-i18n="demo_btn"></button>
<p class="note" id="err"></p></section>
<section class="card"><h2 data-i18n="checklist"></h2><div id="detail"></div>
<h2 style="margin-top:22px" data-i18n="timeline"></h2><div class="timeline" id="timeline"></div>
<h2 style="margin-top:22px" data-i18n="duties"></h2><div id="duties"></div>
<p class="note" data-i18n="privacy"></p></section>
</div></div>
<script>
var I18N={
en:{title:"Strike Rights Explainer",subtitle:"A picket-sign board that explains, step by step, the usual requirements for a lawful strike — assembly, negotiation, advance notice, essential services and peaceful picketing.",disclaimer:"Educational explainer only — not legal advice. It does not replace a lawyer, a union or an official body. Rules vary by category and jurisdiction; always check official sources for your concrete case.",board_title:"The picket board",form_title:"Explain my scenario",activity:"Activity",notice_date:"Notice given on",planned_start:"Planned start",explain_btn:"Explain scenario",demo_btn:"Show demo board",checklist:"Requirements checklist",timeline:"Deadline timeline",duties:"Duties while on strike",privacy:"Local and private: everything runs on 127.0.0.1:15480, nothing leaves your machine.",score:"readiness",required_notice:"required notice",notice_given_hours:"notice given",earliest:"earliest start",planned:"planned start",hours:"h",category_essential:"essential service",category_sensitive:"sensitive activity",category_standard:"standard activity",verdict_ready:"Ready",verdict_almost_ready:"Almost ready",verdict_not_ready:"Not ready yet",status_ok:"done",status_warn:"attention",status_missing:"missing",chk_assembly:"Assembly approval of the strike",chk_negotiation:"Prior negotiation attempt",chk_employer_notice:"Employer formally notified",chk_notice_period:"Advance-notice period respected",chk_public_notice:"Public / users notified",chk_minimum_staffing:"Minimum staffing plan for essential services",chk_peaceful_picket:"Peaceful picketing planned",tl_notice_given:"Notice given",tl_earliest_start:"Earliest lawful start",tl_planned_start:"Planned start",duty_minimum_service:"Keep minimum essential services running",duty_notify_public:"Warn the public/users in advance",duty_peaceful:"Picket peacefully, without violence or threats",duty_access:"Do not block access for those who want to work",error_msg:"Could not explain this scenario. Check the dates and try again.",act_hospital_health:"Hospital / health care",act_water_sewage:"Water and sewage",act_power_gas_fuel:"Power, gas and fuel",act_telecom:"Telecommunications",act_public_transport:"Public transport",act_food_distribution:"Food distribution",act_medicine_distribution:"Medicine distribution",act_funeral_services:"Funeral services",act_bank_clearing:"Bank clearing",act_education:"Education",act_public_admin:"Public administration",act_retail:"Retail / commerce",act_factory:"Factory / industry",act_office_services:"Office services"},
pt:{title:"Explicador do Direito de Greve",subtitle:"Um quadro de cartazes de piquete que explica, passo a passo, os requisitos usuais de uma greve regular — assembleia, negociação, aviso prévio, serviços essenciais e piquete pacífico.",disclaimer:"Explicador educacional apenas — não é orientação jurídica. Não substitui advogado, sindicato ou órgão oficial. As regras variam por categoria e jurisdição; confira sempre fontes oficiais para o seu caso concreto.",board_title:"O quadro de cartazes",form_title:"Explicar meu cenário",activity:"Atividade",notice_date:"Aviso dado em",planned_start:"Início planejado",explain_btn:"Explicar cenário",demo_btn:"Mostrar quadro demo",checklist:"Checklist de requisitos",timeline:"Linha do tempo de prazos",duties:"Deveres durante a greve",privacy:"Local e privado: tudo roda em 127.0.0.1:15480, nada sai da sua máquina.",score:"preparo",required_notice:"aviso exigido",notice_given_hours:"aviso dado",earliest:"início mais cedo",planned:"início planejado",hours:"h",category_essential:"serviço essencial",category_sensitive:"atividade sensível",category_standard:"atividade comum",verdict_ready:"Pronto",verdict_almost_ready:"Quase pronto",verdict_not_ready:"Ainda não está pronto",status_ok:"feito",status_warn:"atenção",status_missing:"faltando",chk_assembly:"Aprovação da greve em assembleia",chk_negotiation:"Tentativa prévia de negociação",chk_employer_notice:"Empregador notificado formalmente",chk_notice_period:"Prazo de aviso prévio respeitado",chk_public_notice:"Público / usuários avisados",chk_minimum_staffing:"Plano de equipe mínima nos serviços essenciais",chk_peaceful_picket:"Piquete pacífico planejado",tl_notice_given:"Aviso dado",tl_earliest_start:"Início regular mais cedo",tl_planned_start:"Início planejado",duty_minimum_service:"Manter os serviços essenciais mínimos funcionando",duty_notify_public:"Avisar o público/usuários com antecedência",duty_peaceful:"Fazer piquete pacífico, sem violência ou ameaças",duty_access:"Não bloquear o acesso de quem quer trabalhar",error_msg:"Não foi possível explicar este cenário. Confira as datas e tente de novo.",act_hospital_health:"Hospital / saúde",act_water_sewage:"Água e esgoto",act_power_gas_fuel:"Energia, gás e combustíveis",act_telecom:"Telecomunicações",act_public_transport:"Transporte público",act_food_distribution:"Distribuição de alimentos",act_medicine_distribution:"Distribuição de medicamentos",act_funeral_services:"Serviços funerários",act_bank_clearing:"Compensação bancária",act_education:"Educação",act_public_admin:"Administração pública",act_retail:"Comércio / varejo",act_factory:"Fábrica / indústria",act_office_services:"Serviços de escritório"},
es:{title:"Explicador del Derecho de Huelga",subtitle:"Un tablero de carteles de piquete que explica, paso a paso, los requisitos habituales de una huelga regular — asamblea, negociación, aviso previo, servicios esenciales y piquete pacífico.",disclaimer:"Explicador educativo solamente — no es asesoramiento jurídico. No sustituye a un abogado, un sindicato ni un organismo oficial. Las reglas varían por categoría y jurisdicción; consulte siempre fuentes oficiales para su caso concreto.",board_title:"El tablero de carteles",form_title:"Explicar mi escenario",activity:"Actividad",notice_date:"Aviso dado el",planned_start:"Inicio planificado",explain_btn:"Explicar escenario",demo_btn:"Mostrar tablero demo",checklist:"Lista de requisitos",timeline:"Línea de tiempo de plazos",duties:"Deberes durante la huelga",privacy:"Local y privado: todo funciona en 127.0.0.1:15480, nada sale de su máquina.",score:"preparación",required_notice:"aviso exigido",notice_given_hours:"aviso dado",earliest:"inicio más temprano",planned:"inicio planificado",hours:"h",category_essential:"servicio esencial",category_sensitive:"actividad sensible",category_standard:"actividad común",verdict_ready:"Listo",verdict_almost_ready:"Casi listo",verdict_not_ready:"Aún no está listo",status_ok:"hecho",status_warn:"atención",status_missing:"falta",chk_assembly:"Aprobación de la huelga en asamblea",chk_negotiation:"Intento previo de negociación",chk_employer_notice:"Empleador notificado formalmente",chk_notice_period:"Plazo de aviso previo respetado",chk_public_notice:"Público / usuarios avisados",chk_minimum_staffing:"Plan de personal mínimo en servicios esenciales",chk_peaceful_picket:"Piquete pacífico planificado",tl_notice_given:"Aviso dado",tl_earliest_start:"Inicio regular más temprano",tl_planned_start:"Inicio planificado",duty_minimum_service:"Mantener en funcionamiento los servicios esenciales mínimos",duty_notify_public:"Avisar al público/usuarios con antelación",duty_peaceful:"Hacer piquete pacífico, sin violencia ni amenazas",duty_access:"No bloquear el acceso de quienes quieren trabajar",error_msg:"No se pudo explicar este escenario. Revise las fechas e inténtelo de nuevo.",act_hospital_health:"Hospital / salud",act_water_sewage:"Agua y alcantarillado",act_power_gas_fuel:"Energía, gas y combustibles",act_telecom:"Telecomunicaciones",act_public_transport:"Transporte público",act_food_distribution:"Distribución de alimentos",act_medicine_distribution:"Distribución de medicamentos",act_funeral_services:"Servicios funerarios",act_bank_clearing:"Compensación bancaria",act_education:"Educación",act_public_admin:"Administración pública",act_retail:"Comercio / minorista",act_factory:"Fábrica / industria",act_office_services:"Servicios de oficina"}};
var ACTS=["hospital_health","water_sewage","power_gas_fuel","telecom","public_transport","food_distribution","medicine_distribution","funeral_services","bank_clearing","education","public_admin","retail","factory","office_services"];
var FIELDS=[["assembly_approved","chk_assembly",true],["negotiation_attempted","chk_negotiation",true],["employer_notified","chk_employer_notice",true],["public_notified","chk_public_notice",false],["minimum_staffing","chk_minimum_staffing",true],["peaceful_picket","chk_peaceful_picket",true]];
var lang=localStorage.getItem("ara1548-lang")||"en"; if(!I18N[lang])lang="en";
var reports=[];
function t(k){return I18N[lang][k]||k;}
function render(){
 document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.getAttribute("data-i18n"));});
 document.querySelectorAll("#langs button").forEach(function(b){b.className=b.getAttribute("data-lang")===lang?"on":"";});
 var sel=document.getElementById("activity"), cur=sel.value||"hospital_health";
 sel.innerHTML=ACTS.map(function(a){return '<option value="'+a+'">'+t("act_"+a)+"</option>";}).join("");
 sel.value=cur;
 document.getElementById("checks").innerHTML=FIELDS.map(function(f){
   var old=document.getElementById("f_"+f[0]); var checked=old?old.checked:f[2];
   return '<label class="check"><input type="checkbox" id="f_'+f[0]+'"'+(checked?" checked":"")+"> "+t(f[1])+"</label>";}).join("");
 document.getElementById("board").innerHTML=reports.map(function(r){
   return '<div class="sign"><div class="placard"><div class="act">'+t("act_"+r.activity)+" · "+t("category_"+r.category)+'</div><div class="big">'+r.score_percent+'%</div><div class="verdict">'+t("verdict_"+r.verdict)+'</div><div class="meta">'+t("notice_given_hours")+" "+r.notice_hours+t("hours")+" / "+t("required_notice")+" "+r.required_notice_hours+t("hours")+"<br>"+t("earliest")+" "+r.earliest_start+" · "+t("planned")+" "+r.planned_start+"</div></div><div class=\"stick\"></div></div>";}).join("");
 var r=reports[0]; if(!r)return;
 document.getElementById("detail").innerHTML=r.checklist.map(function(c){
   return '<div class="row '+(c.status==="warn"?"warnst":c.status)+'"><span>'+t("chk_"+c.code)+'</span><span class="badge">'+t("status_"+c.status)+"</span></div>";}).join("");
 document.getElementById("timeline").innerHTML=r.timeline.map(function(m){
   return '<div class="mile"><span>'+t("tl_"+m.code)+"</span><b>"+m.date+"</b></div>";}).join("");
 document.getElementById("duties").innerHTML=r.duties.map(function(d){
   return '<div class="row ok"><span>'+t("duty_"+d)+"</span></div>";}).join("");
}
function loadDemo(){fetch("/api/demo").then(function(x){return x.json();}).then(function(d){reports=d.reports;render();});}
document.querySelectorAll("#langs button").forEach(function(b){b.onclick=function(){lang=b.getAttribute("data-lang");localStorage.setItem("ara1548-lang",lang);render();};});
document.getElementById("demo").onclick=loadDemo;
document.getElementById("explain").onclick=function(){
 var s={activity:document.getElementById("activity").value,notice_date:document.getElementById("notice_date").value,planned_start:document.getElementById("planned_start").value};
 FIELDS.forEach(function(f){s[f[0]]=document.getElementById("f_"+f[0]).checked;});
 fetch("/api/explain",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({scenarios:[s]})})
 .then(function(x){if(!x.ok)throw new Error("bad");return x.json();})
 .then(function(d){document.getElementById("err").textContent="";reports=d.reports;render();})
 .catch(function(){document.getElementById("err").textContent=t("error_msg");});
};
render();loadDemo();
</script></body></html>
`
