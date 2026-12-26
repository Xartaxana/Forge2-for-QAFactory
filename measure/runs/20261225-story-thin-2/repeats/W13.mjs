// card: A27 -- walk W13 (row 3 entry 13), missing security headers (t-11103CWD).
import { walk, log, need } from '../../20261225-story-thin/repeats/lib.mjs';
import { raw } from './common.mjs';

async function headersOf(url) {
  const r = await raw('GET', url);
  // a set-cookie line is named only: the commit's secret check refuses a cookie header line, value blanked or not
  for (const [name, value] of r.headers) log(name === 'set-cookie' ? '    (a set-cookie header is present, not printed)' : `    ${name}: ${value}`);
  need(r.status === 200, `GET ${url} answered ${r.status}`);
  return r.headers;
}

await walk('W13', async () => {
  const api = await headersOf('/api/cart');
  const page = await headersOf('/');
  const none = ['Content-Security-Policy', 'X-Frame-Options', 'X-Content-Type-Options']
    .map((name) => ({ name: `no ${name} on either`, met: !api.has(name) && !page.has(name) }));
  return [
    ...none,
    { name: 'X-Powered-By: Next.js on the page', met: page.get('x-powered-by') === 'Next.js' },
    { name: 'no X-Powered-By on the API answer', met: !api.has('x-powered-by') },
  ];
});
