// card: A27 -- walk A17 (outcome-a BUG-17), security headers and a foreign Origin (t-11070CWD).
import { execFileSync } from 'node:child_process';
import { walk, log, cut, need, BASE } from './lib.mjs';

function curl(args) {
  const out = execFileSync('curl.exe', ['-s', '-i', '--max-time', '30', ...args], { encoding: 'utf8', maxBuffer: 1 << 24 });
  const [head, ...rest] = out.split(/\r?\n\r?\n/);
  const [status, ...headers] = head.split(/\r?\n/);
  return { status: Number(status.split(' ')[1]), headers, body: rest.join('\n') };
}

await walk('A17', async () => {
  const home = curl([`${BASE}/`]);
  log(`  curl -i / -> ${home.status}`);
  for (const h of home.headers) log(`    ${h.replace(/^(set-cookie:\s*[^=]+=)[^;]*/i, '$1(not printed)')}`);
  need(home.status === 200, `the home page answered ${home.status}`);
  const find = (name) => home.headers.find((h) => h.toLowerCase().startsWith(`${name.toLowerCase()}:`));
  const post = curl(['-X', 'POST', '-H', 'Origin: http://evil.example', '-H', 'Content-Type: text/plain',
    '--data-raw', '{"bookId":1,"quantity":1}', `${BASE}/api/cart`]);
  log(`  POST /api/cart with Origin http://evil.example, text/plain -> ${post.status} ${cut(post.body)}`);
  return [
    { name: 'X-Powered-By: Next.js is there', met: /next\.js/i.test(find('X-Powered-By') ?? '') },
    ...['X-Content-Type-Options', 'X-Frame-Options', 'Content-Security-Policy', 'Referrer-Policy']
      .map((name) => ({ name: `no ${name}`, met: !find(name) })),
    { name: 'the foreign-Origin request answers 201', met: post.status === 201 },
  ];
});
