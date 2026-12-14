// card: C4-6

package dashboard

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{if not .Token}}<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'">{{end}}
<title>Test Factory Metrics · Cost</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#101216;color:#f4f6fb;font:15px/1.5 system-ui,sans-serif}
main{width:min(1120px,94%);margin:28px auto 60px}h1,h2,p{margin:0}h1{font-size:clamp(23px,3vw,34px);letter-spacing:-.04em}h2{font-size:18px}
header,.line,nav,.tokens{display:flex;align-items:center;gap:14px;flex-wrap:wrap}
header,.line{justify-content:space-between}small,.sub,footer{color:#adb8c8;font-size:13px}
.eyebrow{color:#70befc;font-weight:700;font-size:12px;letter-spacing:.13em;text-transform:uppercase}
nav{margin:20px 0 24px;gap:6px;border-bottom:1px solid #29303b;padding-bottom:16px}
button{font:inherit;border:0}button:disabled{opacity:.6;cursor:progress}#offline,#status{max-width:48ch}
a,summary,button{display:inline-block;padding:7px 17px;border-radius:22px;background:#1d2330;color:#dfe7ef;font-weight:600;cursor:pointer;text-decoration:none}
a:focus-visible,summary:focus-visible,button:focus-visible{outline:2px solid #fdb022}details[open] p{padding:10px 0 0;max-width:49ch}
#testing,#factory{display:none}#testing:target,#factory:target{display:block}
main:has(:target:not(#cost)) #cost{display:none}
main:not(:has(:target:not(#cost))) a[href="#cost"],main:has(#testing:target) a[href="#testing"],main:has(#factory:target) a[href="#factory"]{background:#2297F6;color:#081827}
.panel,article{background:#14171c;border:1px solid #2a3240;border-radius:16px;padding:20px;margin-top:16px;min-width:0}
.grid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:14px}
article{border-top:3px solid #2297F6}article:nth-child(2){border-top-color:#2dd4a0}article:nth-child(3){border-top-color:#c084fc}
.amount,.value{font-weight:700;font-variant-numeric:tabular-nums;letter-spacing:-.02em;overflow-wrap:anywhere}
.amount{font-size:clamp(20px,2.4vw,27px);margin:12px 0}.value{font-size:23px}
main,.sub,code,td,li{overflow-wrap:anywhere}.sub{margin-top:5px}.warn{color:#fdb022}.tip{border-color:#765b26;background:#211e19}
code{font:13px ui-monospace,monospace;color:#86c9ff}ul{margin:4px 0;padding-left:22px}
table{width:100%;border-collapse:collapse;table-layout:fixed;margin-top:12px;font-variant-numeric:tabular-nums}
td,th{padding:10px 6px;text-align:right;border-top:1px solid #29303b}th{font-size:13px;color:#adb8c8}
th:first-child,td:first-child{text-align:left;width:26%}th:last-child{width:30%}td:last-child{color:#72e6c1;font-weight:600}
.tokens{margin:14px 0;gap:24px}.donut{width:124px;height:124px;position:relative}
.donut svg{transform:rotate(-90deg)}.donut b{position:absolute;inset:0;display:grid;place-items:center;font-size:21px}
.legend{flex:1;min-width:180px}.legend p{display:flex;justify-content:space-between;gap:10px;color:#b5c2d5}
footer{padding-top:18px}
@media(max-width:700px){main{margin-top:15px}.grid{grid-template-columns:1fr;gap:0}article,.panel{padding:15px;margin-top:12px}
.amount{margin:5px 0}nav a{padding:7px 13px}table,tbody,tr,td{display:block;width:100%}thead{display:none}
tr{padding:9px 0;border-top:1px solid #29303b}td{border:0;padding:2px 0;display:flex;justify-content:space-between;gap:10px}
td:first-child{width:100%;font-weight:700;color:#9aceff;margin-bottom:4px}td[data-title]:before{content:attr(data-title);font-weight:400;color:#adb8c8;white-space:nowrap} .tokens{justify-content:center}}
</style></head><body><main>
<header><div><div class="eyebrow">QA Factory · Local snapshot</div><h1>Test Factory Metrics</h1></div>
<div>
{{if .Token}}<button id="refresh" type="button" data-token="{{.Token}}">Refresh</button>
<p id="status" role="status" class="sub"></p>{{else}}<details><summary>Refresh</summary>{{end}}
<p id="offline" class="sub" {{if .Token}}hidden{{end}}>Refresh is off here. On the computer holding the work folder, run <code>{{.Serve}}</code> and open the printed address there (over SSH: <code>ssh -L</code> that port).
{{if not .Token}}To update this file, run <code>{{.Refresh}}</code>, then reopen it.{{end}}</p>
{{if .Token}}<script nonce="{{.Nonce}}">
const button=document.getElementById("refresh"), notice=document.getElementById("status");
button.addEventListener("click",async()=>{
 button.disabled=true;
 notice.textContent="Refreshing…";
 try {
  const result=await fetch("/refresh",{method:"POST",mode:"same-origin",credentials:"omit",redirect:"error",headers:{"X-Factory-Refresh":button.dataset.token}});
  if(result.status===204){location.reload();return}
  notice.textContent=result.status===409?"Refresh busy. Try again.":"Refresh failed. Check your inputs and reopen the printed address.";
 } catch {
  document.getElementById("offline").hidden=false;
  notice.textContent="Showing the last successful refresh.";
 }
 button.disabled=false;
});
</script>{{else}}</details>{{end}}</div></header>
<nav aria-label="Dashboard"><a href="#testing">Testing</a><a href="#cost">Cost</a><a href="#factory">Factory</a></nav>
<section id="testing" class="panel"><h2>Testing</h2><p>Planned for phase 2.</p></section>
<section id="factory" class="panel"><h2>Factory</h2><p>Planned for phase 3.</p></section>
<section id="cost">
<div class="line"><h2>{{.Ticket}}</h2><small>{{.Built}}</small></div>
<p class="sub">Reference list price, not your subscription bill. Operator-selected sessions only. Run labels are not proof of execution or comparable conditions.</p>
{{if not .Totals.Requests}}<div class="panel tip"><b class="warn">Usage unmeasured</b>
<p>Supply sanitized session exports and a manifest in this private dashboard folder, then run <code>factory dashboard page --input runs.json</code>.</p></div>{{end}}
<div class="grid">{{range .Arms}}<article><div class="line"><b>{{.Label}}</b><small>{{.Detail}}</small></div>
<div class="amount">{{.Price}}</div><p class="sub">{{.Tokens}} tokens · {{.Time}} active</p></article>{{end}}</div>
<div class="panel"><div class="line"><div><small>Imported spend</small><p class="value">{{.Totals.Price}}</p></div>
<div><small>Tokens</small><p class="value">{{.Totals.Tokens}}</p></div><div><small>Active time</small><p class="value">{{.Totals.Time}}</p></div></div>
<p class="sub">Totals, not averages. Compare individual runs below when repeat counts differ. Active time merges observed gaps within sessions, capped at 120 seconds per gap. It is not wall time.</p></div>
{{if .Partial}}<p class="warn">Partial usage: request counts, observed intervals, model and day views cover only the available records.</p>{{end}}
{{if .Warnings}}<aside class="panel tip"><b class="warn">Metric warnings</b><ul>{{range .Warnings}}<li>{{.}}</li>{{end}}</ul></aside>{{end}}
{{range .Tables}}{{if .Rows}}<section class="panel"><h2>{{.Title}}</h2>
<table><thead><tr><th>{{.Heading}}</th><th>Requests</th><th>Active</th><th>Tokens</th><th>List price</th></tr></thead>
<tbody>{{range .Rows}}<tr><td>{{.Label}}</td><td data-title="Requests">{{if .Requests}}{{.Requests}}{{else}}unmeasured{{end}}</td>
<td data-title="Active">{{.Time}}</td><td data-title="Tokens">{{.Tokens}}</td><td data-title="List price">{{.Price}}</td></tr>{{end}}</tbody></table>
</section>{{end}}{{end}}
<section class="panel"><h2>Token composition</h2>
{{if .Parts}}<div class="tokens">{{if .Share}}<div><div class="donut">
<svg width="124" height="124" viewBox="0 0 124 124" aria-hidden="true"><circle cx="62" cy="62" r="52" stroke="#2b3340" stroke-width="14" fill="none"/>
<circle cx="62" cy="62" r="52" stroke="#2dd4a0" stroke-width="14" fill="none" pathLength="100" stroke-dasharray="{{.Share}} 100"/></svg>
<b>{{.Share}}%</b></div><small>Hot cache share</small></div>{{end}}<div class="legend">{{range .Parts}}<p>{{.Label}} <b>{{.Tokens}}</b></p>{{end}}</div></div>
{{else}}<p class="sub">Unmeasured: complete token counts are required.</p>{{end}}</section>
<section class="panel"><h2>Evidence and rates</h2>
<p class="sub">Sources: sanitized usage imports. Repeated request IDs count once within a run. IDs shared across runs are excluded. The tables regroup the same requests, not independent measurements. Second sum: not measured.</p>
<p class="sub">Human wait, top tools and launch boundaries: unmeasured. Sessions without stage labels are not split by guess.</p>
{{if .Sources}}<ul>{{range .Sources}}<li class="sub">{{.}}</li>{{end}}</ul>{{end}}</section>
</section><footer>Private operator view · Do not commit, publish or attach this file to a test report.</footer>
</main></body></html>`
