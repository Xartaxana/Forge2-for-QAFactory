// card: B11
"use strict";
const $ = selector => document.querySelector(selector);
const labels = {idea:"Идея",specified:"Спека готова",in_work:"В работе",done:"Готово",held:"На паузе",dropped:"Снято"};
const colors = {open:"#909ea9",in_work:"#428bc1",held:"#d5a649",done:"#40a78a",dropped:"#a49994"};
const views = {board:"Доска задач",backlog:"Бэклог",tree:"Дерево целей",map:"Карта эпиков",questions:"Вопросы"};
const areas = {factory:"Фабрика",forge:"Forge"};
const priorities = {none:"Не задан",P1:"P1 · Высокий",P2:"P2 · Средний",P3:"P3 · Низкий"};
let data, index, tasks, active=null, filter=null, saving=false;
let scope, view;
let checkpoint="",phase="";
function readRoute() {
  const [first,second]=location.hash.slice(1).split("/");
  const previous=scope;
  scope=Object.hasOwn(areas,first)?first:"factory";
  const section=Object.hasOwn(areas,first)?(second||"map"):first;
  view=Object.hasOwn(views,section)?section:"board";
  if(previous && scope!==previous) {
    filter=null;
    checkpoint="";phase="";
    $("#search").value="";
    $("#notice").textContent="";
  }
}
readRoute();
const expanded = new Set(["accept","manual"]);
const replyDrafts = new Map();
const replyTypes = {approve:"Одобрено",answer:"Ответ",clarify:"Уточнение",defer:"Отложено"};

function node(tag, cls, text) {
  const el=document.createElement(tag);
  if(cls) el.className=cls;
  if(text!==undefined) el.textContent=text;
  return el;
}
function button(cls, text, action) {
  const b=node("button",cls,text);
  b.type="button"; b.onclick=action;
  return b;
}
function install(payload) {
  data=payload;
  index=new Map(data.epics.flatMap(e=>e.features.map(f=>[f.id,{e,f}])));
  const queued=new Set(data.backlog);
  const counts=new Map();
  tasks=data.tasks.map(t=>{
    const {e,f}=index.get(t.feature);
    let position;
    if(queued.has(t.id)){
      position=(counts.get(e.area)||0)+1;
      counts.set(e.area,position);
    }
    const raw=t.state||"open";
    const state=["done","dropped","held"].includes(raw)?raw:
      (raw==="in_work" && t.stage!=="idea"?"in_work":t.stage||(raw==="specified"?"specified":"idea"));
    return {...t,e,f,position,state};
  });
}
function tag(e) {
  const el=node("span","tag "+e.id);
  el.append(node("i","epdot"),e.label);
  return el;
}
function priority(t) {
  const p=node("span","priority "+(t.priority||""),t.priority ? priorities[t.priority] : "Без приоритета");
  return p;
}
function sidebar(overview) {
  for(const a of $("#areas").children) {
    a.href="#"+a.dataset.area+"/"+view;
    a.setAttribute("aria-current",a.dataset.area===scope?"page":"false");
  }
  for(const b of document.querySelectorAll("[data-view]")) {
    b.setAttribute("aria-pressed",b.dataset.view===view);
    b.onclick=()=>{location.hash=scope+"/"+b.dataset.view;};
  }
  const area=$("#epics"); area.replaceChildren();
  $("#filterLabel").hidden=overview;
  if(overview) return;
  for(const e of data.epics.filter(e=>e.area===scope && tasks.some(t=>t.e===e))) {
    const b=button(e.id,"",()=>{filter=filter===e.id?null:e.id; render();});
    b.append(node("i","epdot"),e.label); b.setAttribute("aria-pressed",filter===e.id);
    area.append(b);
  }
}
function card(t) {
  const el=button("card","",()=>show(t));
  const meta=node("div","meta");
  meta.append(node("span","key",t.id),priority(t));
  const tags=node("div","tagrow");
  tags.append(tag(t.e),node("span","",t.f.title));
  el.append(meta,node("strong","card-title",t.title),tags);
  if(t.milestones?.length) el.append(node("small","milestone-tags",milestoneNames(t)));
  return el;
}
function board(items) {
  const wrap=node("div","");
  const area=node("div","board");
  const states=["idea","specified","in_work","done"];
  area.style.setProperty("--cols",states.length);
  for(const s of states) {
    const column=node("section","column"), head=node("div","columnhead");
    const group=items.filter(t=>t.state===s);
    head.style.setProperty("--status",colors[s]||"#8598ae");
    head.append(node("h3","",labels[s]),node("span","count",group.length));
    column.append(head,...group.map(card));
    if(!group.length) column.append(node("p","empty","Нет задач"));
    area.append(column);
  }
  wrap.append(area);
  for(const s of ["held","dropped"]) {
    const group=items.filter(t=>t.state===s);
    if(group.length) {
      const d=node("details","outside-flow");d.open=true;d.append(node("summary","",labels[s]+" · "+group.length));
      const cards=node("div","epic-grid");cards.append(...group.map(card));d.append(cards);wrap.append(d);
    }
  }
  return wrap;
}
function backlog(items) {
  const area=node("div","backlog");
  area.append(node("p","hint","Рабочий порядок плана. Независимые задачи можно вести параллельно. Позиция меняется в карточке или перетаскиванием строки."));
  for(const t of items) {
    const row=button("row","",()=>show(t));
    const title=node("span","");
    title.append(node("strong","",t.title),node("small","",[t.id,t.f.title,labels[t.state],milestoneNames(t)].filter(Boolean).join(" · ")));
    row.append(node("span","rank",String(t.position).padStart(2,"0")),title,tag(t.e),priority(t));
    row.draggable=true;
    row.ondragstart=ev=>ev.dataTransfer.setData("application/x-forge-task",t.id);
    row.ondragover=ev=>{if(ev.dataTransfer.types.includes("application/x-forge-task")) ev.preventDefault();};
    row.ondrop=ev=>{
      ev.preventDefault();
      const id=ev.dataTransfer.getData("application/x-forge-task");
      if(id!==t.id && tasks.some(x=>x.id===id && x.e.area===scope)) change({id,action:"position",area:scope,position:t.position});
    };
    area.append(row);
  }
  return area;
}
function milestoneNames(t) {
  return (data.milestones||[]).filter(m=>t.milestones?.includes(m.id)).map(m=>m.title).join(" · ");
}
function milestoneControls(overview) {
  $("#milestoneBar").hidden=overview;
  for(const [kind,value] of [["checkpoint",checkpoint],["phase",phase]]) {
    const select=$("#"+kind);
    select.replaceChildren(new Option(kind==="phase"?"Все фазы":"Все контрольные точки",""));
    for(const m of data.milestones||[]) if(m.kind===kind) select.add(new Option(m.title,m.id));
    select.add(new Option(kind==="phase"?"Без фазы":"Без контрольной точки","unassigned"));
    select.value=value;
    select.onchange=()=>{if(kind==="phase") phase=select.value; else checkpoint=select.value;render();};
  }
}
function matchesMilestone(t,kind,selected) {
  if(!selected) return true;
  if(selected==="unassigned") return !(data.milestones||[]).some(m=>m.kind===kind && t.milestones?.includes(m.id));
  return t.milestones?.includes(selected);
}
function branch(id, title, force) {
  const d=node("details","");
  d.open=expanded.has(id)||force;
  d.append(node("summary","",title));
  d.ontoggle=()=>{if(d.isConnected && !force){if(d.open) expanded.add(id); else expanded.delete(id);}};
  return d;
}
function tree(items, searching) {
  const root=node("div","tree");
  root.append(node("h3","",scope==="factory"?"Повышать качество выпускаемого продукта":"Создавать и развивать лёгкую QA-фабрику"));
  for(const e of data.epics) {
    if(!items.some(t=>t.e===e)) continue;
    const epic=branch(e.id,e.title,searching||filter===e.id);
    epic.append(node("p","","Цель эпика — "+e.goal[0].toLowerCase()+e.goal.slice(1)));
    for(const f of e.features) {
      const subset=items.filter(t=>t.f===f);
      if(!subset.length) continue;
      const feature=branch(f.id,f.title+" · "+subset.length,searching);
      for(const t of subset) feature.append(button("leaf",t.id+" · "+t.title,()=>show(t)));
      epic.append(feature);
    }
    root.append(epic);
  }
  return root;
}
function responseEntry(r) {
  const entry=node("div","reply-entry");
  entry.append(node("strong","",replyTypes[r.mode]+(r.superseded?" · заменено":"")),
    node("small","",r.wordId+" · "+r.date.replace("~"," ")),
    node("p","reply-text",r.text));
  return entry;
}
function replyForm(q,showHistory=true) {
  const form=node("form","reply-form");
  form.onsubmit=ev=>ev.preventDefault();
  const draft=replyDrafts.get(q.key)||{comment:"",option:null,expanded:false};
  replyDrafts.set(q.key,draft);
  const decision=q.when==="decision";
  const textBox=node("textarea","");
  textBox.rows=2;textBox.value=draft.comment;
  const label=node("label","reply-label");
  const caption=node("span","");
  label.append(caption,textBox);
  function setCaption() {
    const choice=q.options?.find(o=>o.id===draft.option);
    caption.textContent=choice?.commentPrompt||(decision?"Комментарий или уточнение":draft.option?"Комментарий к варианту":"Ваш ответ");
    textBox.placeholder=decision||draft.option&&!choice?.commentPrompt?"Необязательно":"Напишите своими словами";
  }
  textBox.oninput=()=>{draft.comment=textBox.value;textBox.setCustomValidity("");};
  if(q.options?.length) {
    const details=node("details","reply-options");details.open=draft.expanded;
    details.append(node("summary","","Варианты ответа"));
    details.ontoggle=()=>{if(details.isConnected)draft.expanded=details.open;};
    for(const o of [...q.options,{id:null,label:"Свой ответ"}]) {
      const line=node("label","reply-option"),radio=node("input","");
      radio.type="radio";radio.name="choice";radio.checked=o.id===draft.option;
      radio.onchange=()=>{draft.option=o.id;setCaption();textBox.setCustomValidity("");};
      const body=node("span","");
      body.append(node("strong","",o.label));
      if(o.pro)body.append(node("span","tradeoff","Плюс · "+o.pro));
      if(o.con)body.append(node("span","tradeoff","Минус · "+o.con));
      if(o.recommendation)body.append(node("span","recommend",o.recommendation));
      line.append(radio,body);details.append(line);
    }
    form.append(details);
  }
  setCaption();form.append(label);
  const controls=node("div","reply-actions");
  const feedback=node("p","reply-feedback");feedback.setAttribute("role","status");
  async function submit(mode) {
    if(saving)return;
    const option=q.options?.find(o=>o.id===draft.option);
    if(!draft.comment.trim() && (mode==="clarify"||mode==="answer"&&(!option||option.commentPrompt))) {
      textBox.setCustomValidity(option?.commentPrompt||"Напишите ответ или выберите вариант.");
      textBox.reportValidity();return;
    }
    controls.querySelectorAll("button").forEach(b=>b.disabled=true);
    feedback.textContent="Сохраняется…";
    const ok=await change({action:"answer",id:q.id,mode,option:draft.option,comment:draft.comment},feedback,q.key);
    if(!ok) controls.querySelectorAll("button").forEach(b=>b.disabled=false);
  }
  if(decision) {
    const approve=button("approve","Одобрить",()=>submit("approve"));
    const tick=node("span","tick","✓");tick.setAttribute("aria-hidden","true");approve.prepend(tick);
    controls.append(approve,button("clarify","Отправить уточнение",()=>submit("clarify")));
  } else controls.append(button("save","Отправить ответ",()=>submit("answer")));
  form.append(controls,feedback);
  for(const r of data.responses||[]) if(showHistory && r.task===q.id && r.question===q.key)
    form.append(responseEntry(r));
  return form;
}
function render() {
  const overview=view==="map";
  const isQuestions=view==="questions";
  sidebar(overview||isQuestions);
  document.querySelector("h1").textContent=scope==="factory"?"План фабрики":"План Forge";
  milestoneControls(overview||isQuestions);
  $(".goal").textContent=scope==="forge"?"Forge создаёт и поддерживает инструменты для разработки фабрики.":"Цель фабрики — повышать качество выпускаемого продукта.";
  $(".search").hidden=overview||isQuestions;
  const byId=new Map(tasks.map(t=>[t.id,t]));
  const questions=(data.questions||[]).filter(q=>!byId.has(q.id)||byId.get(q.id).e.area===scope);
  $("#questionCount").textContent=questions.filter(q=>q.when!=="later").length;
  if(isQuestions) {
    $("#context").replaceChildren();
    $("#viewTitle").textContent="Вопросы к вам";
    $("#total").textContent=$("#questionCount").textContent;
    const list=node("div","question-list");
    for(const [type,title] of [["now","Ждут ответа"],["decision","Предварительные решения на подтверждение"],["later","После подготовки"]]) {
      const group=questions.filter(q=>(q.when||"now")===type);
      if(type==="now" && !questions.some(q=>q.when!=="later"))
        list.append(node("p","question-empty","Сейчас открытых вопросов к вам нет."));
      if(!group.length) continue;
      list.append(node("h3","",title+" · "+group.length));
      for(const q of group) {
        const t=byId.get(q.id), article=node("article","epic-card");
        article.append(node("strong","",q.text));
        if(q.context) article.append(node("p","hint",q.context));
        if(t) {
          article.append(tag(t.e),button("question-link",t.id+" · "+t.title,()=>show(t)));
          const related=byId.get(q.related);
          if(related) article.append(button("question-link",related.id+" · "+related.title,()=>show(related)));
        } else article.append(sourceLink("worklist.yaml",q.id+" · Запись в реестре, эпик ещё не назначен"));
        article.append(replyForm(q));list.append(article);
      }
    }
    const history=(data.responses||[]).filter(r=>r.scope===scope||r.scope==="unknown");
    if(history.length) {
      const log=node("details","reply-log");
      log.append(node("summary","","Ваши ответы · "+history.length));
      for(const r of history.slice().reverse()) {
        const row=node("article","epic-card"),t=byId.get(r.task);
        row.append(node("strong","",r.asked.split("\n")[0]),responseEntry(r));
        if(t)row.append(button("question-link",t.id+" · "+t.title,()=>show(t)));
        else row.append(node("span","key",r.task));
        log.append(row);
      }
      list.append(log);
    }
    $("#content").replaceChildren(list);
    return;
  }
  if(overview) {
    const epics=data.epics.filter(e=>e.area===scope);
    $("#context").replaceChildren();
    $("#viewTitle").textContent=scope==="factory"?"Эпики фабрики":"Эпики Forge";
    $("#total").textContent=epics.length;
    const grid=node("div","epic-grid");
    for(const e of epics) {
      const article=node("article","epic-card");
      article.append(node("h3","",e.title),node("p","",e.goal));
      const details=node("details","");
      details.append(node("summary","","Что входит"),node("p","",e.examples));
      const link=node("a","source","Основание в репозитории");
      link.href="/source?path="+encodeURIComponent(e.source);link.target="_blank";link.rel="noopener";
      details.append(link);article.append(details);grid.append(article);
    }
    $("#content").replaceChildren(grid);
    return;
  }
  const search=$("#search").value.trim().toLocaleLowerCase("ru");
  const items=tasks.filter(t=>t.e.area===scope && (view!=="backlog"||t.position!==undefined) && (!filter||t.e.id===filter) &&
    matchesMilestone(t,"checkpoint",checkpoint) && matchesMilestone(t,"phase",phase) &&
    [t.title,t.id,t.e.title,t.e.label,t.f.title,t.priority,milestoneNames(t),...(t.ownerIds||[]),
     ...(t.refs||[]).map(r=>r.id+" "+r.title)].join(" ").toLocaleLowerCase("ru").includes(search));
  $("#viewTitle").textContent=views[view];
  $("#total").textContent=items.length;
  const context=$("#context"); context.replaceChildren();
  const selectedPhase=(data.milestones||[]).find(m=>m.id===phase);
  if(selectedPhase?.note) {
    const d=node("details","phase-note");
    d.append(node("summary","","Результат и зависимости фазы"),node("p","hint",selectedPhase.note),sourceLink(selectedPhase.source,"Порядок фаз в плане"));
    context.append(d);
  }
  if(filter) {
    const e=data.epics.find(x=>x.id===filter);
    context.append(button("filter",e.label+" ×",()=>{filter=null;render();}),node("p","hint",e.goal));
  }
  const area=$("#content");
  if(!items.length){area.replaceChildren(node("p","empty","Подходящих задач нет."));return;}
  area.replaceChildren(view==="board"?board(items):view==="backlog"?backlog(items):tree(items,Boolean(search)));
}
function section(holder,title,text) {
  holder.append(node("h3","",title),node("p","",text));
}
function sourceLink(path,title) {
  const link=node("a","source",title);
  link.href="/source?path="+encodeURIComponent(path);link.target="_blank";link.rel="noopener";return link;
}
function show(t) {
  active=t.id;
  const dlg=$("#detail"), box=$("#detailBody"); box.replaceChildren();
  const first=node("div","headline");
  const close=button("close","×",()=>dlg.close()); close.setAttribute("aria-label","Закрыть");
  first.append(node("span","key",t.id+" · "+labels[t.state]),close);
  box.append(first,node("h2","",t.title),tag(t.e));
  section(box,"Цель эпика",t.e.goal);
  section(box,"Фича",t.f.title);
  for(const q of data.questions||[]) if(q.id===t.id||q.related===t.id) {
    section(box,q.when==="later"?"Вопрос после подготовки":"Вопрос к вам",q.text);
    if(q.context)box.append(node("p","hint",q.context));
    box.append(replyForm(q,false));
  }
  if(t.responses?.length) {
    box.append(node("h3","","Ваши ответы по задаче"));
    for(const r of t.responses) {
      box.append(node("p","",r.asked.split("\n")[0]),responseEntry(r));
    }
  }
  if(t.question?.resolved) section(box,"Ответ или изменение решения",t.question.resolved);
  const ms=node("details","milestone-edit");
  ms.append(node("summary","",milestoneNames(t)||"Назначить вехи"));
  for(const kind of ["checkpoint","phase"]) {
    const group=node("fieldset","");
    group.append(node("legend","",kind==="phase"?"Фазы проекта":"Контрольные точки"));
    for(const m of data.milestones||[]) if(m.kind===kind) {
      const label=node("label","option"), input=node("input","");
      input.type="checkbox";input.value=m.id;input.checked=Boolean(t.milestones?.includes(m.id));
      label.append(input,m.title);group.append(label);
    }
    ms.append(group);
  }
  ms.append(button("save","Сохранить вехи",()=>change({action:"milestones",id:t.id,
    milestones:[...ms.querySelectorAll("input:checked")].map(el=>el.value)})));
  box.append(node("h3","","Вехи"),ms);
  if(t.refs?.length) {
    const d=node("details","references");
    d.append(node("summary","","Пункты плана и спецификации · "+t.refs.length));
    for(const r of t.refs) d.append(sourceLink(r.source,r.id+" · "+r.title));
    box.append(d);
  }
  if(t.decisions?.length) {
    const d=node("details",""); d.append(node("summary","","Исходные поручения и решения · "+t.decisions.length));
    for(const r of t.decisions) {section(d,r.id,r.title);if(r.detail)d.append(node("p","hint",r.detail));}
    box.append(d);
  }
  if(t.note) section(box,"Что нужно сделать",t.note);
  if(t.original) {
    const d=node("details",""); d.open=!t.note;
    d.append(node("summary","","Запись "+t.id+" в реестре Forge"),node("p","",t.original));
    box.append(d);
  }
  const line=node("div","formline");
  const lp=node("label","","Приоритет"), sel=node("select","");
  sel.setAttribute("aria-label","Приоритет");
  for(const [k,v] of Object.entries(priorities)){const o=node("option","",v);o.value=k;sel.append(o);}
  sel.value=t.priority||"none";
  lp.append(sel);
  sel.onchange=()=>change({action:"priority",id:t.id,priority:sel.value});
  line.append(lp);
  if(t.position!==undefined) {
    const length=tasks.filter(x=>x.e.area===t.e.area && x.position!==undefined).length;
    section(box,"Место в бэклоге · "+areas[t.e.area],t.position+" из "+length+". Задач выше в очереди: "+(t.position-1)+".");
    const lr=node("label","","Позиция"), pos=node("input","");
    pos.type="number";pos.min=1;pos.max=length;pos.value=t.position;pos.required=true;lr.append(pos);
    line.append(lr,button("save","Переместить",()=>{
      if(pos.reportValidity()) change({action:"position",area:t.e.area,id:t.id,position:pos.valueAsNumber});
    }));
  }
  const source=node("a","source","Открыть источник в репозитории");
  source.href="/source?path="+encodeURIComponent(t.source||t.f.source);source.target="_blank";source.rel="noopener";
  const status=node("p","hint");status.id="detailStatus";status.setAttribute("role","status");
  box.append(line,status,source);
  if(!dlg.open) dlg.showModal();
}
function message(text,error=false) {
  const el=$("#detail").open ? $("#detailStatus") : $("#notice");
  el.textContent=text;el.className=error?"error":"hint";
}
async function change(action,feedback,draftKey) {
  if(saving) return;
  saving=true;
  try{
    const res=await fetch("/api/board",{method:"POST",headers:{"Content-Type":"application/json"},
      body:JSON.stringify({...action,revision:data.revision})});
    const payload=await res.json();
    if(!res.ok) throw Error(payload.error||"Ошибка сохранения");
    if(draftKey)replyDrafts.delete(draftKey);
    install(payload);render();
    if(active && $("#detail").open) show(tasks.find(t=>t.id===active));
    message(draftKey?"Ответ записан в карточку и реестр Forge.":"Сохранено в репозитории.");
    return true;
  }catch(err){if(feedback){feedback.textContent=err.message;feedback.className="error";}else message(err.message,true);return false;}
  finally{saving=false;}
}
async function load() {
  try{
    const res=await fetch("/api/board"), payload=await res.json();
    if(!res.ok) throw Error(payload.error||"Не удалось прочитать реестр.");
    install(payload);render();
  }catch(err){message(err.message,true);}
}
$("#search").oninput=()=>{if(data) render();};
function displayCalibration(info,now=new Date()) {
  const el=$("#calibration");
  el.dataset.level="normal";
  if(!info?.complete) {el.textContent="Калибровка · данные журнала неполны";return;}
  if(!info.last) {
    el.textContent="Калибровка ещё не проводилась";
    el.dataset.level="late";return;
  }
  const last=new Date(info.last);
  const year=last.getFullYear(),month=last.getMonth();
  const next=new Date(year,month+1,Math.min(last.getDate(),new Date(year,month+2,0).getDate()));
  const day=d=>Date.UTC(d.getFullYear(),d.getMonth(),d.getDate());
  const left=(day(next)-day(now))/86400000;
  const fmt=d=>d.toLocaleDateString("ru-RU",{day:"2-digit",month:"2-digit",year:"numeric"});
  const status=left<0?"просрочена с "+fmt(next):left===0?"срок сегодня":"следующая "+fmt(next);
  el.textContent="Последняя калибровка "+fmt(last)+" · "+status;
  el.dataset.level=left<0?"late":left<=7?"soon":"normal";
}
async function loadCalibration() {
  try {
    const response=await fetch("/api/calibration");
    displayCalibration(response.ok?await response.json():null);
  } catch {displayCalibration(null);}
}
loadCalibration();
window.addEventListener("focus",loadCalibration);
setInterval(()=>{if(!document.hidden)loadCalibration();},60000);
$("#detail").onclose=()=>{active=null;if(view==="questions" && data)render();};
window.addEventListener("hashchange",()=>{readRoute();if($("#detail").open)$("#detail").close();if(data)render();});
window.addEventListener("focus",()=>{if(!saving&&!$("#detail").open)load();});
load();
