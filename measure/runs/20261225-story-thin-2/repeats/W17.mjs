// card: A27 -- walk W17 (row 3 entry 17), the guest session id in the answers (t-11103CWD).
import { walk, log, need } from '../../20261225-story-thin/repeats/lib.mjs';
import { raw } from './common.mjs';

await walk('W17', async () => {
  const post = await raw('POST', '/api/cart', { headers: { 'Content-Type': 'application/json' }, body: '{"bookId":3,"quantity":1}' });
  need(post.status === 201, `the add answered ${post.status}`);
  const set = post.headers.getSetCookie().find((c) => c.startsWith('bookstore_session_id='));
  need(set, 'no cookie bookstore_session_id was set');
  const value = set.split(';')[0].slice('bookstore_session_id='.length);
  const httpOnly = /;\s*httponly/i.test(set);
  const equal = JSON.parse(post.text).sessionId === value;
  log(`  cookie bookstore_session_id = ${value} httpOnly=${httpOnly}; sessionId in the body equals it: ${equal}`);
  return [
    { name: 'sessionId in the body equals the cookie', met: equal },
    { name: 'the cookie is HttpOnly', met: httpOnly },
  ];
});
