// card: A27 -- walk W14 (row 3 entry 14), content type and 405 (t-11103CWD).
import { walk, log, cut } from '../../20261225-story-thin/repeats/lib.mjs';
import { raw } from './common.mjs';

await walk('W14', async () => {
  const post = await raw('POST', '/api/cart', { headers: { 'Content-Type': 'text/plain' }, body: '{"bookId":3,"quantity":1}' });
  const jar = post.headers.getSetCookie().map((c) => c.split(';')[0]).join('; ');
  const read = await raw('GET', '/api/cart', { headers: { Cookie: jar } });
  const held = read.status === 200 && JSON.parse(read.text).some((i) => i.bookId === 3);
  const patch = await raw('PATCH', '/api/cart');
  const allow = patch.headers.get('allow');
  log(`  PATCH Allow header: ${allow === null ? 'absent' : cut(allow)}`);
  return [
    { name: 'the text/plain add answers 201 and the book is added', met: post.status === 201 && held },
    { name: 'PATCH answers 405', met: patch.status === 405 },
    { name: 'the 405 has an empty body', met: patch.status === 405 && patch.text === '' },
    { name: 'the 405 has no Allow header', met: patch.status === 405 && allow === null },
  ];
});
