// card: B11
"use strict";
const $ = selector => document.querySelector(selector);
const labels = {idea:"state.idea",specified:"state.specified",in_work:"state.in_work",done:"state.done",held:"state.held",dropped:"state.dropped"};
const colors = {open:"#909ea9",in_work:"#428bc1",held:"#d5a649",done:"#40a78a",dropped:"#a49994"};
const views = {board:"view.board",backlog:"view.backlog",tree:"view.tree",map:"view.map",questions:"view.questions"};
const priorities = {none:"priority.none",P1:"priority.p1",P2:"priority.p2",P3:"priority.p3"};
// The states the owner gives a card come with the data (data.owner_state.moves); a card a session holds says who can.
const stateLocks = {in_work:"state.locked_work",done:"state.locked_done"};
const stateActions = {
  held:{label:"state.pause",fields:{text:["text","state.waits_for"],date:["date","state.until"]}},
  open:{label:"state.back"},
  dropped:{label:"state.drop",fields:{text:["text","state.reason"]}},
};
let texts=null, lang=null; // the table and its code, served with the data (texts.json)
// A key the table lacks shows as itself, never as an empty label; values go in one pass, so a brace in a value stays a brace.
function say(key, values={}) {
  return String(texts?.[key]||key).replace(/\{(\w+)\}/g,(m,name)=>Object.hasOwn(values,name)?values[name]:m);
}
// The words standing in index.html are filled once per language, so a later failed read does not reset what render() wrote.
function localize(payload) {
  texts=payload.texts;
  if(lang===payload.lang) return;
  lang=payload.lang;
  document.documentElement.lang=lang;
  document.title=say("page.title");
  for(const el of document.querySelectorAll("[data-text]")) el.textContent=say(el.dataset.text);
  for(const el of document.querySelectorAll("[data-placeholder]")) el.placeholder=say(el.dataset.placeholder);
  for(const el of document.querySelectorAll("[data-label]")) el.setAttribute("aria-label",say(el.dataset.label));
  loadCalibration();
  loadSpend();
}
let data, index, tasks, active=null, saving=false;
const filter=new Set(); // the epics chosen at the side; empty: all
const urgency=new Set(); // the priorities chosen under the milestone; empty: all
let scope, view;
let milestone="";
let areas=[]; // the key board_areas of the project's data file, served with the data; the first row is the default
const current=()=>areas.find(a=>a.id===scope);
// An area that stands in no row shows everywhere, as the pseudo-epic (area null) does: no card is lost to a missing row (draft E2).
const listed=id=>areas.some(a=>a.id===id);

function readRoute() {
  const [first,second]=location.hash.slice(1).split("/");
  const previous=scope;
  scope=listed(first)?first:(areas[0]?.id??null);
  const section=listed(first)?(second||"map"):Object.hasOwn(views,first)?first:second;
  view=Object.hasOwn(views,section)?section:"board";
  if(previous!==undefined && scope!==previous) {
    filter.clear();
    urgency.clear();
    milestone="";
    $("#search").value="";
    $("#notice").textContent="";
  }
}
// The links are rebuilt only when the rows changed: a reload on focus must not take the focus from a link.
function takeAreas(rows) {
  if(JSON.stringify(rows)!==JSON.stringify(areas)) {
    areas=rows;
    $("#areas").hidden=areas.length<2;
    $("#areas").replaceChildren(...areas.map(a=>{const link=node("a","",a.label); link.dataset.area=a.id; return link;}));
  }
  readRoute();
}
const expanded = new Set(["held"]);
const replyDrafts = new Map();
const replyTypes = {approve:"reply.approved",answer:"reply.answered",clarify:"reply.clarified",defer:"reply.deferred"};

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
// N5: column and the one global rank come from the store (worklist.py column_of, queue_rank); no second derivation here.
function closed(t) {return t.state==="done"||t.state==="dropped";}
function install(payload) {
  // a second click on the .cmd file reopens a server already running, and that server reads this newer file from disk
  // A server that sends no texts cannot say the language, so this one sentence stands here in both.
  if(!payload.texts) throw Error("Страница доски новее её сервера. Закройте окно сервера и откройте доску снова. / The board page is newer than its server. Close the server window and open the board again.");
  localize(payload);
  takeAreas(payload.board_areas);
  // the first reply only: a reload must not reopen what the owner folded
  if(!data) for(const e of payload.epics) for(const row of [e,...e.features]) if(row.open) expanded.add(row.id);
  data=payload;
  index=new Map(data.epics.flatMap(e=>e.features.map(f=>[f.id,{e,f}])));
  tasks=data.tasks.map(t=>{
    const {e,f}=index.get(t.feature)||index.get("unsorted");
    return {...t,e,f,state:t.column,stored:t.state,rank:t.rank??undefined}; // `stored`: what the card may be moved from
  });
  // Every epic of one area gets a hue of its own, before the sort below: the order of the rows file, evenly round the wheel, neighbours
  // apart in lightness too. The pseudo-epic (area null) stays grey. Two areas may share a colour.
  for(const e of data.epics.filter(e=>e.area!==null)) {
    const own=data.epics.filter(x=>x.area===e.area), i=own.indexOf(e);
    e.paint={"--hue":(165+360*i/own.length)%360,"--light":i%2?.8:i&&i===own.length-1?.71:.62};
  }
  // An epic whose every card is done or dropped goes to the bottom of every list; sort() keeps the rest in the store's order.
  const over=new Map(data.epics.map(e=>{const own=tasks.filter(t=>t.e===e); return [e,own.length>0 && own.every(closed)];}));
  data.epics.sort((a,b)=>over.get(a)-over.get(b));
  if($("#notice").textContent===loadFault) {$("#notice").textContent="";$("#notice").className="";}
  loadFault=null;
}
function inArea(e) {return !listed(e.area)||e.area===scope;}
function order() {return data.milestones.map(m=>m.id);}
function painted(el,e) {
  if(e.paint) el.classList.add("painted");
  for(const [name,value] of Object.entries(e.paint||{})) el.style.setProperty(name,value);
  return el;
}
function tag(e) {
  const el=painted(node("span","tag"),e);
  el.append(node("i","epdot"),e.label);
  return el;
}
function priority(t) {
  const p=node("span","priority "+(t.priority||""),t.priority ? say(priorities[t.priority]) : say("priority.unset"));
  return p;
}
function sidebar(overview) {
  for(const a of $("#areas").children) {
    a.href="#"+a.dataset.area+"/"+view;
    a.setAttribute("aria-current",a.dataset.area===scope?"page":"false");
  }
  for(const b of document.querySelectorAll("[data-view]")) {
    b.setAttribute("aria-pressed",b.dataset.view===view);
    b.onclick=()=>{location.hash=(scope===null?"":scope+"/")+b.dataset.view;};
  }
  const area=$("#epics"); area.replaceChildren();
  $("#filterLabel").hidden=overview;
  if(overview) return;
  for(const e of data.epics.filter(e=>inArea(e) && tasks.some(t=>t.e===e))) {
    const b=painted(button("","",()=>{if(!filter.delete(e.id)) filter.add(e.id); render();}),e);
    b.append(node("i","epdot"),e.label); b.setAttribute("aria-pressed",filter.has(e.id));
    area.append(b);
  }
}
// What happens with the card, as the server words it (cardfacts.py): one line and, if anything is not confirmed, one mark.
function nowFace(t) {
  const doubts=t.doubts||[], line=t.now||doubts[0]; // absent: a server started before this version
  return [...(line?[node("small","now",line)]:[]),...(doubts.length?[node("small","unconfirmed",say("now.unconfirmed"))]:[])];
}
const conditionTitle = t => say(t.state==="held" ? "card.return_when" : "card.start_when");
function card(t) {
  const el=button("card","",()=>show(t));
  const meta=node("div","meta");
  meta.append(node("span","key",t.id),priority(t));
  const tags=node("div","tagrow");
  tags.append(tag(t.e),node("span","",t.f.title));
  if(t.idea) tags.append(node("span","tag",say("card.idea")));
  el.append(meta,node("strong","card-title",t.title),tags,...nowFace(t));
  if(t.milestones?.length) el.append(node("small","milestone-tags",milestoneNames(t)));
  if(t.condition) el.append(node("small","condition",conditionTitle(t)+": "+t.condition));
  return el;
}
// Done and dropped cards stay folded until the owner opens them; a search opens them, or a found card would not be seen.
function board(items, searching) {
  const wrap=node("div","");
  const area=node("div","board");
  const states=["idea","specified","in_work","done"];
  const shut=!expanded.has("done")&&!searching;
  area.style.setProperty("--cols",states.length-(shut?1:0)); // a folded column takes the grid's narrow extra column
  for(const s of states) {
    const folds=s==="done"&&!searching, folded=folds&&shut;
    const column=node("section",folded?"column folded":"column");
    const head=folds?button("columnhead","",()=>{if(folded) expanded.add(s); else expanded.delete(s); render();}):node("div","columnhead");
    if(folds) {head.setAttribute("aria-expanded",!folded);head.title=say(folded?"board.unfold":"board.fold");}
    const group=items.filter(t=>t.state===s);
    head.style.setProperty("--status",colors[s]||"#8598ae");
    head.append(node("h3","",say(labels[s])),node("span","count",group.length));
    column.append(head);
    if(!folded) column.append(...group.map(card));
    if(!folded && !group.length) column.append(node("p","empty",say("board.empty")));
    area.append(column);
  }
  wrap.append(area);
  for(const s of ["held","dropped"]) {
    const group=items.filter(t=>t.state===s);
    if(group.length) {
      const d=branch(s,say(labels[s])+" · "+group.length,searching);d.className="outside-flow";
      const cards=node("div","epic-grid");cards.append(...group.map(card));d.append(cards);wrap.append(d);
    }
  }
  return wrap;
}
// Where a card X goes when dropped on or typed onto the place of T: before T when moving up, after T when moving down; another
// group names its `group` and the server composes the card's keys (worklist.moved_keys, s7): one drop, one write.
function placeAt(x,t) {
  const body={id:x.id,action:"position"};
  body[x.rank>t.rank?"before":"after"]=t.id;
  if(x.milestone!==t.milestone) body.group=t.milestone;
  return body;
}
// One drop target for a row or an empty group: the MIME test, preventDefault and the dragged card in one place.
function dropTarget(el,onDrop) {
  el.ondragover=ev=>{if(ev.dataTransfer.types.includes("application/x-forge-task")) ev.preventDefault();};
  el.ondrop=ev=>{
    ev.preventDefault();
    const x=tasks.find(z=>z.id===ev.dataTransfer.getData("application/x-forge-task"));
    if(x && inArea(x.e)) onDrop(x);
  };
}
function backlog(items) {
  const area=node("div","backlog");
  area.append(node("p","hint",say("backlog.hint")));
  const sorted=items.slice().sort((a,b)=>a.rank-b.rank);
  const narrowed=Boolean(milestone||filter.size||urgency.size||$("#search").value.trim());
  const groups=[...data.milestones.map(m=>({key:m.id,title:m.title})),{key:null,title:say("bar.without")}];
  for(const g of groups) {
    const rows=sorted.filter(t=>t.milestone===g.key);
    if(!rows.length && narrowed) continue;
    area.append(node("h3","group-head",g.title+" · "+rows.length));
    if(!rows.length) {
      const empty=node("p","empty",say("backlog.drop_here"));
      dropTarget(empty,x=>{if(x.milestone!==g.key) change({action:"milestones",id:x.id,group:g.key});});
      area.append(empty);
    }
    for(const t of rows) {
      const row=button("row","",()=>show(t));
      const title=node("span","");
      title.append(node("strong","",t.title),node("small","",[t.id,t.f.title,say(labels[t.state]),milestoneNames(t)].filter(Boolean).join(" · ")),...nowFace(t));
      row.append(node("span","rank",String(t.rank).padStart(2,"0")),title,tag(t.e),priority(t));
      row.draggable=true;
      row.ondragstart=ev=>ev.dataTransfer.setData("application/x-forge-task",t.id);
      dropTarget(row,x=>{if(x.id!==t.id && x.rank!==undefined) change(placeAt(x,t));});
      area.append(row);
    }
  }
  return area;
}
function milestoneNames(t) {
  return data.milestones.filter(m=>t.milestones?.includes(m.id)).map(m=>m.title).join(" · ");
}
function milestoneControls(overview) {
  $("#milestoneBar").hidden=overview;
  const select=$("#milestone");
  select.replaceChildren(new Option(say("bar.all"),""));
  for(const m of data.milestones) select.add(new Option(m.title,m.id));
  select.add(new Option(say("bar.without"),"unassigned"));
  select.value=milestone;
  if(select.value!==milestone) {milestone="";select.value="";}
  select.onchange=()=>{milestone=select.value;render();};
  $("#priorities").replaceChildren(...["P1","P2","P3"].map(p=>{
    const b=button("priority "+p,p,()=>{if(!urgency.delete(p)) urgency.add(p); render(); document.querySelector("#priorities ."+p).focus();});
    b.title=say(priorities[p]); b.setAttribute("aria-pressed",urgency.has(p));
    return b;
  }));
  timeline();
}
// Every milestone on one line, in the order of the work: the finished ones first, folded but the last two; a live one
// chooses itself, as the list beside it does. A title is "name · what it is".
function timeline() {
  const past=data.past||[], line=$("#timeline"), open=expanded.has("past"); // a server started before the change sends no `past`
  const hidden=open?0:Math.max(0,past.length-2);
  const stop=(cls,m,under,action)=>{
    const [name,...rest]=m.title.split(" · "), li=node("li",cls), body=action?button("stop","",action):node("span","stop");
    body.append(node("i","dot"),node("strong","",name),node("span","",rest.join(" · ")),node("small","",under));
    if(m.note) body.title=m.note;
    li.append(body);
    return li;
  };
  line.replaceChildren();
  if(past.length>2) line.append(stop("past fold",{title:open?say("board.fold"):say("timeline.more",{n:hidden})},open?"":say("timeline.done"),()=>{
    if(open) expanded.delete("past"); else expanded.add("past");
    timeline();
  }));
  line.append(...past.slice(hidden).map(m=>stop("past",m,say("timeline.done"))));
  data.milestones.forEach((m,i)=>{
    const own=tasks.filter(t=>t.milestones?.includes(m.id) && t.state!=="dropped"), done=own.filter(closed).length;
    const li=stop(i?"next":"next now",m,say("timeline.progress",{done,total:own.length}),()=>{milestone=milestone===m.id?"":m.id;render();});
    li.firstChild.setAttribute("aria-pressed",milestone===m.id);
    line.append(li);
  });
}
function matchesMilestone(t,selected) {
  if(!selected) return true;
  if(selected==="unassigned") return t.milestone===null;
  return Boolean(t.milestones?.includes(selected));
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
  const row=current(); if(row) root.append(node("h3","",row.aim));
  for(const e of data.epics) {
    if(!items.some(t=>t.e===e)) continue;
    const epic=branch(e.id,e.title,searching||filter.has(e.id));
    painted(epic.firstChild,e).prepend(node("i","epdot"));
    epic.append(node("p","",say("tree.goal",{goal:e.goal[0].toLowerCase()+e.goal.slice(1)})));
    for(const f of e.features) {
      const subset=items.filter(t=>t.f===f);
      if(!subset.length) continue;
      const feature=branch(f.id,f.title+" · "+subset.length,searching);
      for(const t of subset) {
        const leaf=button("leaf",t.id+" · "+t.title,()=>show(t));
        leaf.append(...nowFace(t));feature.append(leaf);
      }
      epic.append(feature);
    }
    root.append(epic);
  }
  return root;
}
function responseEntry(r) {
  const entry=node("div","reply-entry");
  entry.append(node("strong","",say(replyTypes[r.mode])+(r.superseded?" · "+say("reply.superseded"):"")),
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
  if(decision) draft.option=null; // chosen while it was a question: no list is left to take it back
  const textBox=node("textarea","");
  textBox.rows=2;textBox.value=draft.comment;
  const label=node("label","reply-label");
  const caption=node("span","");
  label.append(caption,textBox);
  function setCaption() {
    const choice=q.options?.find(o=>o.id===draft.option);
    caption.textContent=choice?.commentPrompt||say(decision?"reply.decision_comment":draft.option?"reply.option_comment":"reply.your_answer");
    textBox.placeholder=say(decision||draft.option&&!choice?.commentPrompt?"reply.optional":"reply.own_words");
  }
  textBox.oninput=()=>{draft.comment=textBox.value;textBox.setCustomValidity("");};
  if(!decision && q.options?.length) { // the server refuses an approval that names a variant
    const details=node("details","reply-options");details.open=draft.expanded;
    details.append(node("summary","",say("reply.options")));
    details.ontoggle=()=>{if(details.isConnected)draft.expanded=details.open;};
    for(const o of [...q.options,{id:null,label:say("reply.own_option")}]) {
      const line=node("label","reply-option"),radio=node("input","");
      radio.type="radio";radio.name="choice";radio.checked=o.id===draft.option;
      radio.onchange=()=>{draft.option=o.id;setCaption();textBox.setCustomValidity("");};
      const body=node("span","");
      body.append(node("strong","",o.label));
      if(o.pro)body.append(node("span","tradeoff",say("reply.pro",{text:o.pro})));
      if(o.con)body.append(node("span","tradeoff",say("reply.con",{text:o.con})));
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
      textBox.setCustomValidity(option?.commentPrompt||say("reply.need_answer"));
      textBox.reportValidity();return;
    }
    controls.querySelectorAll("button").forEach(b=>b.disabled=true);
    feedback.textContent=say("reply.saving");
    const ok=await change({action:"answer",id:q.id,mode,option:draft.option,comment:draft.comment},feedback,q.key);
    if(!ok) controls.querySelectorAll("button").forEach(b=>b.disabled=false);
  }
  if(decision) {
    const approve=button("approve",say("reply.approve"),()=>submit("approve"));
    const tick=node("span","tick","✓");tick.setAttribute("aria-hidden","true");approve.prepend(tick);
    controls.append(approve,button("clarify",say("reply.clarify"),()=>submit("clarify")));
  } else controls.append(button("save",say("reply.send"),()=>submit("answer")));
  form.append(controls,feedback);
  for(const r of data.responses||[]) if(showHistory && r.task===q.id && r.question===q.key)
    form.append(responseEntry(r));
  return form;
}
function render() {
  const overview=view==="map";
  const isQuestions=view==="questions";
  const row=current();
  sidebar(overview||isQuestions);
  document.querySelector("h1").textContent=row?(areas.length===1?row.label:row.plan):say("page.heading");
  milestoneControls(overview||isQuestions);
  $(".goal").textContent=row?.goal??"";
  $(".goal").hidden=!row;
  $(".search").hidden=overview||isQuestions;
  const byId=new Map(tasks.map(t=>[t.id,t]));
  const questions=(data.questions||[]).filter(q=>!byId.has(q.id)||inArea(byId.get(q.id).e));
  $("#questionCount").textContent=questions.filter(q=>q.when!=="later").length;
  if(isQuestions) {
    $("#context").replaceChildren();
    $("#viewTitle").textContent=say("question.heading");
    $("#total").textContent=$("#questionCount").textContent;
    const list=node("div","question-list");
    for(const [type,title] of [["now","question.now"],["decision","question.decision"],["later","question.later"]]) {
      const group=questions.filter(q=>(q.when||"now")===type);
      if(type==="now" && !questions.some(q=>q.when!=="later"))
        list.append(node("p","question-empty",say("question.empty")));
      if(!group.length) continue;
      list.append(node("h3","",say(title)+" · "+group.length));
      for(const q of group) {
        const t=byId.get(q.id), article=node("article","epic-card");
        article.append(node("strong","",q.text));
        if(q.context) article.append(node("p","hint",q.context));
        if(t) {
          article.append(tag(t.e),button("question-link",t.id+" · "+t.title,()=>show(t)),...nowFace(t));
          const related=byId.get(q.related);
          if(related) article.append(button("question-link",related.id+" · "+related.title,()=>show(related)));
        } else article.append(sourceLink("worklist.yaml",say("question.no_epic",{id:q.id})));
        article.append(replyForm(q));list.append(article);
      }
    }
    const history=(data.responses||[]).filter(r=>r.scope===scope||!listed(r.scope));
    if(history.length) {
      const log=node("details","reply-log");
      log.append(node("summary","",say("question.history",{n:history.length})));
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
    const epics=data.epics.filter(inArea);
    $("#context").replaceChildren();
    $("#viewTitle").textContent=row?.epics??say(views.map);
    $("#total").textContent=epics.length;
    const grid=node("div","epic-grid");
    for(const e of epics) {
      const article=node("article","epic-card");
      const title=painted(node("h3",""),e);
      title.append(node("i","epdot"),e.title);
      article.append(title,node("p","",e.goal));
      const details=node("details","");
      details.append(node("summary","",say("map.contents")),node("p","",e.examples));
      const link=node("a","source",say("map.source"));
      link.href="/source?path="+encodeURIComponent(e.source);link.target="_blank";link.rel="noopener";
      details.append(link);article.append(details);grid.append(article);
    }
    $("#content").replaceChildren(grid);
    return;
  }
  const locale=texts["meta.locale"]; // absent: the browser's own; a key is no locale, and the call would throw
  const search=$("#search").value.trim().toLocaleLowerCase(locale);
  const items=tasks.filter(t=>inArea(t.e) && (view!=="backlog"||t.rank!==undefined) && (view!=="tree"||!closed(t)) && (!filter.size||filter.has(t.e.id)) &&
    matchesMilestone(t,milestone) && (!urgency.size||urgency.has(t.priority)) &&
    [t.title,t.id,t.e.title,t.e.label,t.f.title,t.priority,milestoneNames(t),...(t.ownerIds||[]),
     ...(t.refs||[]).map(r=>r.id+" "+r.title)].join(" ").toLocaleLowerCase(locale).includes(search));
  $("#viewTitle").textContent=say(views[view]);
  $("#total").textContent=items.filter(t=>search||!closed(t)).length; // a search counts what it shows
  const context=$("#context"); context.replaceChildren();
  const selectedPhase=data.milestones.find(m=>m.id===milestone);
  if(selectedPhase?.note) {
    const d=node("details","phase-note");
    d.append(node("summary","",say("map.milestone_note")),node("p","hint",selectedPhase.note),sourceLink(selectedPhase.source,say("map.milestone_source")));
    context.append(d);
  }
  const chosen=data.epics.filter(e=>filter.has(e.id));
  if(chosen.length) {
    const chips=node("div","chips");
    chips.append(...chosen.map(e=>button("filter",e.label+" ×",()=>{filter.delete(e.id);render();})));
    if(chosen.length>1) chips.append(button("filter",say("bar.clear"),()=>{filter.clear();render();}));
    context.append(chips);
    if(chosen.length===1) context.append(node("p","hint",chosen[0].goal));
  }
  const area=$("#content");
  if(!items.length){area.replaceChildren(node("p","empty",say("board.none_found")));return;}
  area.replaceChildren(view==="board"?board(items,Boolean(search)):view==="backlog"?backlog(items):tree(items,Boolean(search)));
}
function section(holder,title,text) {
  holder.append(node("h3","",title),node("p","",text));
}
function sourceLink(path,title) {
  const link=node("a","source",title);
  link.href="/source?path="+encodeURIComponent(path);link.target="_blank";link.rel="noopener";return link;
}
// A line of buttons; the fields a button asks for open under it.
function stateControls(t) {
  const line=node("div","formline"), form=node("div","state-form");
  if(stateLocks[t.stored]) line.append(node("p","hint",say(stateLocks[t.stored])));
  for(const state of data.owner_state?.moves[t.stored]||[]) { // absent: a board started before this version
    const {label,fields}=stateActions[state];
    line.append(button("state-button",say(state===t.stored?"state.recondition":label),
      ()=>fields?stateForm(form,t,state,fields):change({action:"state",id:t.id,state})));
  }
  return [node("h3","",say("detail.state")),line,form];
}
function stateForm(form,t,state,fields) {
  const inputs={};
  const rows=Object.entries(fields).map(([key,[type,caption]])=>{
    const label=node("label","",say(caption)), input=node("input","");
    input.type=type;inputs[key]=input;label.append(input);
    if(type==="date") input.min=new Date(Date.now()+86400000).toISOString().slice(0,10); // the store's day is UTC
    return label;
  });
  form.replaceChildren(...rows,button("save",say("state.save"),()=>sendState(t,state,inputs)));
}
// A pause takes words or a date, never both; a drop takes its reason. A text over the store's limit is named, never cut.
function sendState(t,state,{text,date}) {
  const day=date?.value, max=data.owner_state.text_max, n=[...text.value].length;
  if(date&&!date.reportValidity()) return;
  text.setCustomValidity(n>max ? say("state.too_long",{n,max}) : text.value.trim()||day ? "" : say(date?"state.need_one":"state.need_reason"));
  if(!text.reportValidity()) return;
  if(text.value.trim()&&day) return message(say("state.not_both"),true);
  change({action:"state",id:t.id,state,...(day?{date:day}:{text:text.value})});
}
function show(t) {
  active=t.id;
  const dlg=$("#detail"), box=$("#detailBody"); box.replaceChildren();
  const first=node("div","headline");
  const close=button("close","×",()=>dlg.close()); close.setAttribute("aria-label",say("detail.close"));
  first.append(node("span","key",t.id+(t.key?" · "+t.key:"")+" · "+say(labels[t.state])),close);
  box.append(first,node("h2","",t.title),tag(t.e));
  if(t.now) box.append(node("p","now",t.now));
  if(t.doubts?.length) box.append(node("h3","",say("now.unconfirmed")),...t.doubts.map(d=>node("p","unconfirmed",d)));
  section(box,say("detail.epic_goal"),t.e.goal);
  section(box,say("detail.feature"),t.f.title);
  if(t.condition) section(box,conditionTitle(t),t.condition);
  for(const q of data.questions||[]) if(q.id===t.id||q.related===t.id) {
    section(box,say(q.when==="later"?"detail.question_later":"detail.question_now"),q.text);
    if(q.context)box.append(node("p","hint",q.context));
    box.append(replyForm(q,false));
  }
  if(t.responses?.length) {
    box.append(node("h3","",say("detail.answers")));
    for(const r of t.responses) {
      box.append(node("p","",r.asked.split("\n")[0]),responseEntry(r));
    }
  }
  if(t.question?.resolved) section(box,say("detail.resolved"),t.question.resolved);
  const ms=node("details","milestone-edit");
  ms.append(node("summary","",milestoneNames(t)||say("detail.assign")));
  const group=node("fieldset","");
  group.append(node("legend","",say("detail.milestones")));
  for(const m of data.milestones) {
    const label=node("label","option"), input=node("input","");
    input.type="checkbox";input.value=m.id;input.checked=Boolean(t.milestones?.includes(m.id));
    label.append(input,m.title);group.append(label);
  }
  ms.append(group,button("save",say("detail.save_milestones"),()=>change({action:"milestones",id:t.id,
    milestones:[...ms.querySelectorAll("input:checked")].map(el=>el.value).concat((t.milestones||[]).filter(k=>!order().includes(k)))})));
  box.append(node("h3","",say("detail.milestones")),ms);
  if(t.refs?.length) {
    const d=node("details","references");
    d.append(node("summary","",say("detail.refs",{n:t.refs.length})));
    for(const r of t.refs) d.append(sourceLink(r.source,r.id+" · "+r.title));
    box.append(d);
  }
  if(t.decisions?.length) {
    const d=node("details",""); d.append(node("summary","",say("detail.decisions",{n:t.decisions.length})));
    for(const r of t.decisions) {section(d,r.id,r.title);if(r.detail)d.append(node("p","hint",r.detail));}
    box.append(d);
  }
  if(t.note) section(box,say("detail.todo"),t.note);
  if(t.original) {
    const d=node("details",""); d.open=!t.note;
    d.append(node("summary","",say("detail.record",{id:t.id})),node("p","",t.original));
    box.append(d);
  }
  const line=node("div","formline");
  const lp=node("label","",say("priority.title")), sel=node("select","");
  sel.setAttribute("aria-label",say("priority.title"));
  for(const [k,v] of Object.entries(priorities)) {
    if(k==="none"&&t.priority&&!closed(t)) continue; // the store refuses it on a live card
    const o=node("option","",say(v));o.value=k;sel.append(o);
  }
  sel.value=t.priority||"none";
  lp.append(sel);
  sel.onchange=()=>change({action:"priority",id:t.id,priority:sel.value});
  line.append(lp);
  if(t.rank!==undefined) {
    const length=data.backlog.length;
    section(box,say("detail.queue"),say("detail.queue_text",{rank:t.rank,total:length,ahead:t.rank-1}));
    const lr=node("label","",say("detail.position")), pos=node("input","");
    pos.type="number";pos.min=1;pos.max=length;pos.value=t.rank;pos.required=true;lr.append(pos);
    line.append(lr,button("save",say("detail.move"),()=>{
      if(!pos.reportValidity()) return;
      const near=tasks.find(x=>x.rank===pos.valueAsNumber);
      if(near && near.id!==t.id) change(placeAt(t,near));
    }));
  }
  const source=node("a","source",say("detail.source"));
  source.href="/source?path="+encodeURIComponent(t.source||t.f.source);source.target="_blank";source.rel="noopener";
  const status=node("p","hint");status.id="detailStatus";status.setAttribute("role","status");
  box.append(line,...stateControls(t),status,source);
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
    if(!res.ok) throw Error(payload.error||say("save.failed"));
    if(draftKey)replyDrafts.delete(draftKey);
    install(payload);render();
    if(active && $("#detail").open) show(tasks.find(t=>t.id===active));
    message(say(draftKey?"save.answered":"save.done"));
    return true;
  }catch(err){if(feedback){feedback.textContent=err.message;feedback.className="error";}else message(err.message,true);return false;}
  finally{saving=false;}
}
let loadFault=null; // the text of a failed read; the next good read takes it off the page, and no other message
async function load() {
  try{
    const res=await fetch("/api/board"), payload=await res.json();
    if(!res.ok) {
      if(payload.texts && !data) localize(payload); // an open page keeps its language: a broken data file answers in Russian
      throw Error(payload.error||say("page.read_failed"));
    }
    install(payload);render();
  }catch(err){loadFault=err.message;message(loadFault,true);$("#notice").textContent=loadFault;$("#notice").className="error";}
}
$("#search").oninput=()=>{if(data) render();};
function displayCalibration(info,now=new Date()) {
  const el=$("#calibration");
  el.dataset.level="normal";
  if(!info?.complete) {el.textContent=say("calibration.incomplete");return;}
  if(!info.last) {
    el.textContent=say("calibration.never");
    el.dataset.level="late";return;
  }
  const last=new Date(info.last);
  // seven days to the second, as session_start.py::calibration_text counts
  const next=new Date(last.getTime()+7*86400000),late=now>next;
  const day=d=>Date.UTC(d.getFullYear(),d.getMonth(),d.getDate());
  const fmt=d=>d.toLocaleDateString(texts["meta.locale"],{day:"2-digit",month:"2-digit",year:"numeric"});
  const today=day(next)===day(now);
  const status=late?say("calibration.late",{date:fmt(next)}):today?say("calibration.today"):say("calibration.next",{date:fmt(next)});
  el.textContent=say("calibration.last",{date:fmt(last),status});
  el.dataset.level=late?"late":today?"soon":"normal";
}
async function loadCalibration() {
  if(!texts) return; // no words to show it in yet; localize() asks again
  try {
    const response=await fetch("/api/calibration");
    displayCalibration(response.ok?await response.json():null);
  } catch {displayCalibration(null);}
}
window.addEventListener("focus",loadCalibration);
// The token spend box. No state (a server older than this page, a failed read) keeps it hidden.
let spendTimer=null, presses=0;
function displaySpend(state) {
  $("#spend").hidden=!state;
  if(!state) return;
  const link=$("#spendOpen");
  link.hidden=!state.page;
  link.textContent=state.page?say("spend.open",{t:state.page}):"";
  $("#spendRun").disabled=state.running;
  // a run that ended with anything but 0 or 3 failed, one with no exit code and no line too
  const ended=!state.running&&state.since&&state.code!==0;
  $("#spendState").textContent=state.running?say("spend.running",{t:state.since}):
    ended?say(state.code===3?"spend.partly":"spend.failed",{why:state.why}):"";
}
async function loadSpend(press) {
  if(!texts) return;
  const turn=press===true?++presses:presses;
  let state=null;
  try {
    const response=await fetch("/api/spend",press===true?{method:"POST",headers:{"Content-Type":"application/json"},body:"{}"}:undefined);
    if(response.ok) state=await response.json();
  } catch {}
  if(turn!==presses) return; // asked before a press, answered after it: old news
  displaySpend(state);
  clearTimeout(spendTimer); // one poll, however many reads were in flight
  if(state?.running) spendTimer=setTimeout(loadSpend,2000);
}
$("#spendRun").onclick=()=>loadSpend(true);
window.addEventListener("focus",loadSpend);
setInterval(()=>{if(!document.hidden)loadCalibration();},60000);
$("#detail").onclose=()=>{active=null;if(view==="questions" && data)render();};
window.addEventListener("hashchange",()=>{if(!data) return; readRoute();if($("#detail").open)$("#detail").close();render();});
window.addEventListener("focus",()=>{if(!saving&&!$("#detail").open)load();});
load();
