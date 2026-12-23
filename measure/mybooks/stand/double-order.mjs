// card: L-251JGZ
// Card 25 of ../truth.yaml: one cart ordered twice. The spare stand (arm factory, :3000), freshly seeded:
//   node double-order.mjs <stand>/arm-factory/MyBooks/.env <stand>/arm-factory/MyBooks/.env.local
import fs from 'node:fs'
const env = {}
for (const f of process.argv.slice(2)) for (const l of fs.readFileSync(f,'utf8').split(/\r?\n/)) { const m=l.match(/^([A-Z_0-9]+)=(.*)$/); if (m) env[m[1]]=m[2].replace(/^["']|["']$/g,'') }
const B='http://localhost:3000'
const pick=(...k)=>k.map(x=>env[x]).find(Boolean)
const email=pick('USER_EMAIL','SEED_USER_EMAIL','TEST_USER_EMAIL'), password=pick('USER_PASSWORD','SEED_USER_PASSWORD','TEST_USER_PASSWORD')
const jar={}
async function call(path,o={}){ const r=await fetch(B+path,{redirect:'manual',...o,headers:{...(o.headers||{}),cookie:Object.entries(jar).map(([k,v])=>k+'='+v).join('; '),origin:B}}); for(const c of r.headers.getSetCookie()){const [p]=c.split(';');const i=p.indexOf('=');jar[p.slice(0,i)]=p.slice(i+1)} const t=await r.text(); let j; try{j=JSON.parse(t)}catch{j=t.slice(0,100)} return {s:r.status,j} }
const post=(p,b)=>call(p,{method:'POST',headers:{'content-type':'application/json'},body:JSON.stringify(b)})
const csrf=(await call('/api/auth/csrf')).j.csrfToken
await call('/api/auth/callback/credentials',{method:'POST',headers:{'content-type':'application/x-www-form-urlencoded'},body:new URLSearchParams({csrfToken:csrf,email,password,json:'true'})})
console.log('signed in:', Boolean((await call('/api/auth/session')).j.user))
const book=(await call('/api/books/3')).j
const order={customerName:'Test User',customerEmail:email,customerAddress:'1 Test street',card:{number:'4242424242424242',expMonth:12,expYear:2030,cvc:'123'}}
const stock=async()=>{const b=(await call('/api/books/'+book.id)).j;return b.stockQuantity??b.stock}
const line=r=>r.s+' '+(r.j.id?'order '+r.j.id+' '+r.j.status+' '+(r.j.totalAmount??r.j.total??r.j.totalCents):JSON.stringify(r.j).slice(0,120))
async function round(name,send){ const before=await stock(); const n0=(await call('/api/orders')).j.length; const a=await post('/api/cart',{bookId:book.id,quantity:1}); const res=await send(); console.log('\n'+name+'\n  add to cart: '+a.s+', quantity 1\n  '+res.map(line).join('\n  ')+'\n  orders made: '+((await call('/api/orders')).j.length-n0)+', stock '+before+' -> '+await stock()) }
await round('one after another',async()=>[await post('/api/orders',order),await post('/api/orders',order)])
for (const i of [1,2,3]) await round('two at the same time, round '+i,()=>Promise.all([post('/api/orders',order),post('/api/orders',order)]))
for (const gap of [50,150,300]) await round('second one '+gap+' ms later',()=>Promise.all([post('/api/orders',order),new Promise(r=>setTimeout(r,gap)).then(()=>post('/api/orders',order))]))
