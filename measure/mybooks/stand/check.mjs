// card: C0-2, C0-4
// Read-only application checks through the locked test client's request API.
import { createHash } from 'node:crypto'
import { existsSync, lstatSync, mkdirSync, readFileSync, realpathSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { join } from 'node:path'
import { parseEnv } from 'node:util'

process.umask(0o077)
const [action, root] = process.argv.slice(2)
function check(ok, reason) { if (!ok) throw new Error(reason) }
check(['up', 'check'].includes(action) && realpathSync(root) === root, 'Use stand.sh up or check')
const read = file => readFileSync(file, 'utf8')
function configure(dir, base, inbox) {
  const tests = join(dir, 'test-automation-framework')
  const settings = parseEnv(read(join(dir, 'MyBooks/.env.local')))
  const values = {
    NODE_ENV: 'prod', BASE_URL: base, API_URL: base + '/api', MAILPIT_URL: inbox,
    EMAIL_USER: settings.ADMIN_EMAIL, EMAIL_PASS: settings.ADMIN_PASSWORD,
    USER_EMAIL: settings.USER_EMAIL, USER_PASSWORD: settings.USER_PASSWORD, TEST_SECRET: settings.TEST_SECRET
  }
  check(settings.NEXTAUTH_URL === base && Object.values(values).every(v => v && !/[\r\n#]/.test(v)), 'Wrong local settings')
  const file = join(tests, '.env')
  const content = Object.entries(values).map(([k, v]) => k + '=' + v + '\n').join('')
  if (action === 'up' && !existsSync(file)) {
    writeFileSync(file, content, { flag: 'wx' })
    mkdirSync(join(tests, 'storage-state'), { recursive: true })
  }
  check(lstatSync(file).isFile() && !(lstatSync(file).mode & 0o077) && read(file) === content,
    'Test configuration differs or is not private')
  return createRequire(join(tests, 'package.json'))('playwright').request
}

async function probe(arm, port, mailPort) {
  const dir = join(root, 'runtime', arm)
  const base = 'http://127.0.0.1:' + port
  const inbox = 'http://127.0.0.1:' + mailPort
  const build = read(join(dir, 'MyBooks/.next/BUILD_ID')).trim()
  const request = configure(dir, base, inbox)
  const client = await request.newContext({ maxRedirects: 0, timeout: 10000 })
  try {
    const books = await client.get(base + '/api/books?pageSize=50')
    const messages = await client.get(inbox + '/api/v1/messages')
    check(books.status() === 200 && messages.status() === 200, arm + ' catalog or mail service unavailable')
    const { items, total } = await books.json()
    const mail = await messages.json()
    check(Number.isInteger(mail.total) && mail.total >= 0, arm + ' invalid inbox')
    check(build && total === 38 && items.length === total, arm + ' unexpected seed size')
    const snapshot = items.map(({ id, isbn, title, author, price, stockQuantity }) =>
      [id, isbn, title, author, price, stockQuantity]).sort((a, b) => a[0] - b[0])
    const digest = createHash('sha256').update(JSON.stringify(snapshot)).digest('hex')
    console.log(arm, 'build', build, 'books', total, 'mail', mail.total, 'catalog SHA-256', digest)
    return { build, digest }
  } finally { await client.dispose() }
}

const first = await probe('factory', 3000, 8025)
const second = await probe('free', 3001, 8026)
check(first.build === second.build && first.digest === second.digest, 'Build IDs or catalog snapshots differ')
