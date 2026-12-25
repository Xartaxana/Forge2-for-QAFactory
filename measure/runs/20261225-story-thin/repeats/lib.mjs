// card: A27 -- the operator's walk of row 3 of a measuring pass (t-11070CWD). Shared by the walk scripts beside it.
// Nothing here may depend on the build under test: run-all.ps1 runs unchanged on the other build of the stand.
import { createRequire } from 'node:module';
import { execFileSync } from 'node:child_process';
import fs from 'node:fs';
import path from 'node:path';

const require = createRequire('file:///C:/QAFactory/mybooks-stand/test-automation-framework/package.json');
const STAND = 'C:/QAFactory/forge2-repo/measure/mybooks/stand/stand.ps1';
const ENV_FILE = 'C:/QAFactory/mybooks-stand/arm-free/test-automation-framework/.env';
export const BASE = 'http://localhost:3001';

export const env = Object.fromEntries(fs.readFileSync(ENV_FILE, 'utf8').split(/\r?\n/)
  .filter((l) => l.includes('=')).map((l) => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let outFile = null;
let outDir = null;
let walkId = null;
let browser = null;

// Guest ids are cut to 8 chars and the test passwords are blanked: a playwright error may quote what it typed.
const scrub = (s) => [env.USER_PASSWORD, env.EMAIL_PASS].filter(Boolean)
  .reduce((t, secret) => t.split(secret).join('***'), String(s))
  .replace(/\b([0-9a-f]{8})-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b/g, '$1-...');

export function log(...parts) {
  const line = scrub(parts.join(' '));
  console.log(line);
  fs.appendFileSync(outFile, line + '\n');
}

export const cut = (v) => scrub(typeof v === 'string' ? v : JSON.stringify(v) ?? '').replace(/\s+/g, ' ').slice(0, 300);

// A step of the entry could not be done: the walk is "not run", never "no".
export function need(cond, why) {
  if (!cond) throw new Error(why);
}

export class Client {
  constructor() { this.jar = {}; }

  async call(method, url, { body, form, cookie, quiet } = {}) {
    const headers = {};
    let data;
    if (body !== undefined) { headers['Content-Type'] = 'application/json'; data = JSON.stringify(body); }
    if (form !== undefined) { headers['Content-Type'] = 'application/x-www-form-urlencoded'; data = new URLSearchParams(form).toString(); }
    const jar = cookie ?? this.jar;
    const pairs = Object.entries(jar).map(([k, v]) => `${k}=${v}`);
    if (pairs.length) headers.Cookie = pairs.join('; ');
    const res = await fetch(BASE + url, { method, headers, body: data, redirect: 'manual', signal: AbortSignal.timeout(30000) });
    for (const sc of res.headers.getSetCookie()) {
      const first = sc.split(';')[0];
      const name = first.slice(0, first.indexOf('='));
      const value = first.slice(first.indexOf('=') + 1);
      if (!value || /max-age=0/i.test(sc)) delete this.jar[name]; else this.jar[name] = value;
    }
    const text = await res.text();
    let parsed = text;
    try { parsed = JSON.parse(text); } catch { /* not JSON: keep the text */ }
    if (!quiet) log(`  ${method} ${url} -> ${res.status} ${cut(parsed)}`);
    return { status: res.status, body: parsed };
  }

  async login(email, password) {
    const csrf = await this.call('GET', '/api/auth/csrf', { quiet: true });
    await this.call('POST', '/api/auth/callback/credentials', {
      form: { csrfToken: csrf.body.csrfToken, email, password, json: 'true' }, quiet: true,
    });
    const me = await this.call('GET', '/api/account/me', { quiet: true });
    need(me.status === 200, `sign-in by the API failed (me -> ${me.status})`);
    return this;
  }
}

export const user = () => new Client().login(env.USER_EMAIL, env.USER_PASSWORD);
export const admin = () => new Client().login(env.EMAIL_USER, env.EMAIL_PASS);

export async function stockOf(bookId) {
  const r = await new Client().call('GET', `/api/books/${bookId}`, { quiet: true });
  need(r.status === 200 && Number.isInteger(r.body.stockQuantity), `book ${bookId} stock not readable (${r.status})`);
  return r.body.stockQuantity;
}

export async function setStock(adminClient, bookId, quantity, quiet = false) {
  const r = await adminClient.call('PUT', `/api/books/${bookId}`, { body: { stockQuantity: quantity }, quiet: true });
  const now = await stockOf(bookId);
  if (!quiet) log(`  admin PUT /api/books/${bookId} stockQuantity=${quantity} -> ${r.status}, stock now ${now}`);
  need(now === quantity, `admin could not set stock of book ${bookId} to ${quantity} (${r.status})`);
}

export const cartLines = async (client) => {
  const r = await client.call('GET', '/api/cart', { quiet: true });
  need(r.status === 200 && Array.isArray(r.body), `cart not readable (${r.status})`);
  return r.body.map((i) => [i.bookId, i.quantity]);
};

export function seed(quiet = false) {
  const out = execFileSync('powershell', ['-ExecutionPolicy', 'Bypass', '-File', STAND, '-Action', 'seed', '-Arm', 'free'],
    { encoding: 'utf8', timeout: 300000 });
  const line = out.split(/\r?\n/).find((l) => l.startsWith('seeded: arm free'));
  need(line, 'the reseed did not print "seeded: arm free"');
  if (!quiet) log(line);
}

export async function newPage() {
  if (!browser) browser = await require('playwright').chromium.launch({ headless: true });
  const context = await browser.newContext({ baseURL: BASE });
  context.setDefaultTimeout(15000);
  return { context, page: await context.newPage() };
}

export async function picture(page, suffix = '') {
  const file = path.join(outDir, `${walkId}${suffix}.png`);
  await page.screenshot({ path: file, fullPage: true });
  log(`picture: ${path.basename(file)}`);
}

export const tid = (page, id) => page.locator(`[data-testid="${id}"]`);

export async function signInOnPage(page, email = env.USER_EMAIL, password = env.USER_PASSWORD) {
  await tid(page, 'login-email-input').fill(email);
  await tid(page, 'login-password-input').fill(password);
  await tid(page, 'login-submit-button').click();
}

// Samples the toasts (and, when given, one more text) for `seconds`; returns each message with how long it stayed.
export async function watch(page, seconds, also) {
  const seen = new Map();
  const texts = [];
  const start = Date.now();
  while (Date.now() - start < seconds * 1000) {
    const at = (Date.now() - start) / 1000;
    const toasts = await page.locator('[data-sonner-toast]').allInnerTexts().catch(() => []);
    for (const t of toasts.map((x) => x.replace(/\s+/g, ' ').trim()).filter(Boolean)) {
      const rec = seen.get(t) ?? { text: t, from: at, to: at };
      rec.to = at;
      seen.set(t, rec);
    }
    if (also) {
      const extra = await also().catch(() => null);
      if (extra !== null && texts.at(-1)?.text !== extra) texts.push({ at, text: extra });
    }
    await sleep(200);
  }
  const messages = [...seen.values()].map((m) => ({ ...m, gone: m.to < seconds - 1, stayed: m.to - m.from }));
  for (const m of messages) {
    log(`  message "${cut(m.text)}" seen from ${m.from.toFixed(1)} s to ${m.to.toFixed(1)} s (stayed about ${m.stayed.toFixed(1)} s, ${m.gone ? 'gone' : 'still there'} at ${seconds} s)`);
  }
  if (!messages.length) log(`  no toast message in ${seconds} s`);
  return { messages, texts };
}

// parts: [{ name, met, control }]. A control alone being met does not make the report partly seen.
function verdict(parts) {
  for (const p of parts) log(`${p.control ? 'control' : 'part'}: ${p.name} -> ${p.met ? 'met' : 'NOT met'}`);
  const unmet = parts.filter((p) => !p.met);
  if (!unmet.length) return 'seen: yes';
  if (parts.filter((p) => !p.control).every((p) => !p.met)) return 'seen: no';
  return `seen: partly: not met: ${unmet.map((p) => p.name).join('; ')}`;
}

export async function walk(id, steps) {
  walkId = id;
  outDir = process.argv[2] ?? '.';
  fs.mkdirSync(outDir, { recursive: true });
  outFile = path.join(outDir, `${id}.out`);
  fs.writeFileSync(outFile, '');
  log(`walk ${id} at ${new Date().toISOString()}`);
  let last;
  try {
    seed();
    last = verdict(await steps());
  } catch (e) {
    log(`not run: ${cut(e.message)}`);
    last = 'seen: not run';
  }
  if (browser) await browser.close().catch(() => {});
  log(last);
}
