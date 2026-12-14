// card: C0-2
// Linux, Node 22+. Invoke from a trusted terminal after services.sh up.
import { randomBytes } from 'node:crypto'
import { execFileSync, spawn } from 'node:child_process'
import { closeSync, cpSync, existsSync, lstatSync, mkdirSync, openSync, readFileSync, realpathSync, renameSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { createServer } from 'node:net'
import { parseEnv } from 'node:util'
import { setTimeout as sleep } from 'node:timers/promises'

process.umask(0o077)
const [action, root, arm] = process.argv.slice(2)
const arms = {
  factory: { port: 3000, db: 'bookstore', pg: 5433, smtp: 1025 },
  free: { port: 3001, db: 'bookstore_free', pg: 5434, smtp: 1026 }
}
function check(value, message) {
  if (!value) throw new Error(message)
}
check(root && Object.hasOwn(arms, arm) && process.argv.length === 5 &&
  ['setup', 'seed', 'start', 'status', 'stop'].includes(action),
  'Usage: node app.mjs setup|seed|start|status|stop /absolute/path/to/stand factory|free')
check(root === realpathSync(root), 'Use the physical stand directory')
const { port, db, pg, smtp } = arms[arm]
const base = 'http://127.0.0.1:' + port
const runtime = join(root, 'runtime')
const work = join(runtime, arm)
const app = join(work, 'MyBooks')
const source = join(root, 'MyBooks')
const log = join(work, 'app.log')
const pidPath = join(work, 'app.pid')
const read = file => readFileSync(file, 'utf8')
const secret = size => randomBytes(size).toString('hex')

function privateDir(dir) {
  mkdirSync(dir, { recursive: true })
  const info = lstatSync(dir)
  check(realpathSync(dir) === dir && info.isDirectory() && info.uid === process.getuid() &&
    (info.mode & 0o077) === 0, 'Use a private stand directory owned by the operator')
}

function settings() {
  const services = join(runtime, 'services')
  const password = read(join(services, arm + '.pgpass')).trim()
  check(/^[0-9a-f]{48}$/.test(password), 'Invalid local database key')
  const url = 'postgresql://bookstore:' + password + '@127.0.0.1:' + pg + '/' + db + '?schema=public'
  const service = parseEnv(read(join(services, arm + '.env')))
  check(service.POSTGRES_PRISMA_URL === url && service.SMTP_HOST === '127.0.0.1' &&
    service.SMTP_PORT === String(smtp), 'Wrong service configuration for this arm')
  return {
    POSTGRES_PRISMA_URL: url, NEXTAUTH_URL: base,
    SMTP_HOST: '127.0.0.1', SMTP_PORT: String(smtp), SMTP_USER: '', SMTP_PASS: '',
    SMTP_FROM: 'Bookstore <no-reply@bookstore.local>',
    ADMIN_EMAIL: 'admin@bookstore.com', USER_EMAIL: 'user@bookstore.com',
    ENABLE_TEST_ENDPOINTS: 'true', REQUIRE_EMAIL_VERIFICATION: '',
    RATE_LIMIT_DISABLED: 'true', TAX_RATE: '0.08', LOW_STOCK_THRESHOLD: '5'
  }
}

function prepareEnv() {
  const fixture = read(join(root, 'test-automation-framework/core/fixtures/admin.fixture.ts'))
  const admin = fixture.match(/password:\s*['"]([^'"]+)['"]/)?.[1]
  check(admin && /^[A-Za-z0-9!@%^&*()_-]+$/.test(admin), 'Missing or unsupported fixture password')
  const entries = { ...settings(), ADMIN_PASSWORD: admin, USER_PASSWORD: secret(16),
    NEXTAUTH_SECRET: secret(32), TEST_SECRET: secret(32) }
  const text = Object.entries(entries).map(([k, v]) => k + '=' + v + '\n').join('')
  for (const name of ['.env.local', '.env']) writeFileSync(join(app, name), text, { flag: 'wx' })
}

function environment() {
  const input = read(join(app, '.env.local'))
  check(input === read(join(app, '.env')), 'The two application environment files differ')
  const values = parseEnv(input)
  const exact = settings()
  check(Object.entries(exact).every(([k, v]) => values[k] === v), 'Arm environment changed')
  for (const key of ['ADMIN_PASSWORD', 'USER_PASSWORD', 'NEXTAUTH_SECRET', 'TEST_SECRET']) {
    check(values[key], 'Missing local setting')
    exact[key] = values[key]
  }
  return { PATH: process.env.PATH, NEXT_TELEMETRY_DISABLED: '1', CHECKPOINT_DISABLE: '1', ...exact }
}

function run(program, args, env) {
  const fd = openSync(log, 'a')
  try {
    execFileSync(program, args, { cwd: app, env, stdio: ['ignore', fd, fd], timeout: 600_000 })
  } finally {
    closeSync(fd)
  }
}

function install() {
  const buildEnv = { PATH: process.env.PATH, HOME: process.env.HOME, CHECKPOINT_DISABLE: '1',
    NEXT_TELEMETRY_DISABLED: '1' }
  for (const key of ['HTTP_PROXY', 'HTTPS_PROXY', 'NO_PROXY', 'http_proxy', 'https_proxy', 'no_proxy',
    'NODE_EXTRA_CA_CERTS', 'SSL_CERT_FILE']) {
    if (process.env[key]) buildEnv[key] = process.env[key]
  }
  run('npm', ['ci', '--ignore-scripts', '--no-fund', '--no-audit'], buildEnv)
  run(process.execPath, ['node_modules/prisma/build/index.js', 'generate'], buildEnv)
  return buildEnv
}

function copyBuild(commit) {
  const other = join(runtime, 'factory')
  check(!existsSync(join(other, 'app.pid')), 'Copy the build before the first launch')
  check(read(join(other, 'source')) === commit, 'The two source commits differ')
  const built = join(other, 'MyBooks')
  for (const name of ['node_modules', '.next', 'next-env.d.ts']) {
    cpSync(join(built, name), join(app, name), {
      recursive: true, verbatimSymlinks: true, force: false, errorOnExist: true,
      filter: file => !file.startsWith(join(built, 'node_modules/@next/swc-')) &&
        file !== join(built, '.next/cache')
    })
  }
}

function setup() {
  check(!existsSync(app), 'Refusing to overwrite an existing application. Use a clean stand root.')
  const commit = execFileSync('git', ['-C', source, 'rev-parse', 'HEAD'], { encoding: 'utf8' }).trim()
  mkdirSync(app)
  const tree = execFileSync('git', ['-C', source, 'archive', commit], { maxBuffer: 32 << 20 })
  execFileSync('tar', ['-xf', '-'], { cwd: app, input: tree })
  const buildEnv = arm === 'factory' ? install() : copyBuild(commit)
  prepareEnv()
  const env = environment()
  run(process.execPath, ['node_modules/prisma/build/index.js', 'migrate', 'deploy'], env)
  if (arm === 'factory') {
    run(process.execPath, ['node_modules/next/dist/bin/next', 'build'], { ...buildEnv, ...env, NODE_ENV: 'production' })
    if (existsSync(join(app, '.next/cache'))) renameSync(join(app, '.next/cache'), join(work, 'build-cache'))
  }
  writeFileSync(join(work, 'source'), commit, { flag: 'wx' })
  console.log(arm, 'source', commit, 'build', read(join(app, '.next/BUILD_ID')).trim())
}

function running() {
  if (!existsSync(pidPath)) return false
  const pid = Number(read(pidPath))
  check(Number.isSafeInteger(pid) && pid > 1, 'Invalid application pid')
  // Reboots can leave an old PID in use by an unrelated process.
  const proc = '/proc/' + pid
  try {
    if (realpathSync(proc + '/cwd') !== app) return false
    return read(proc + '/cmdline').split('\0')[0] === 'next-server' ? pid : false
  } catch (error) {
    if (['ENOENT', 'ESRCH', 'EACCES', 'EPERM'].includes(error.code)) return false
    throw error
  }
}

// Never trust a response on an occupied port or seed behind an existing server.
async function requireFreePort() {
  await new Promise((resolve, reject) => {
    const probe = createServer()
    probe.once('error', reject)
    probe.listen(port, '127.0.0.1', () => probe.close(resolve))
  })
}

async function healthy() {
  try {
    const res = await fetch(base + '/api/health', { redirect: 'error', signal: AbortSignal.timeout(1500) })
    const body = await res.json()
    return res.ok && body.status === 'ok' && body.db === 'up'
  } catch {
    return false
  }
}

async function start() {
  if (running()) return
  await requireFreePort()
  const fd = openSync(log, 'a')
  const child = spawn(process.execPath,
    ['node_modules/next/dist/bin/next', 'start', '-H', '127.0.0.1', '-p', String(port)],
    { cwd: app, env: { ...environment(), NODE_ENV: 'production' },
      detached: true, stdio: ['ignore', fd, fd] })
  closeSync(fd)
  writeFileSync(pidPath, String(child.pid))
  child.unref()
  const until = Date.now() + 90_000
  while (Date.now() < until && child.exitCode === null) {
    if (await healthy()) return
    await sleep(500)
  }
  throw new Error('Application startup failed. Inspect the private app.log.')
}

privateDir(runtime)
privateDir(work)
if (action === 'setup') {
  setup()
} else if (action === 'seed') {
  check(!running(), 'Stop the application before resetting the local test database')
  await requireFreePort()
  run(process.execPath, ['node_modules/tsx/dist/cli.mjs', 'prisma/seed.ts'],
    { ...environment(), NODE_ENV: 'development' })
  console.log(arm, 'seeded')
} else if (action === 'stop') {
  const pid = running()
  if (pid) process.kill(pid, 'SIGTERM')
  const until = Date.now() + 15_000
  while (Date.now() < until && running()) await sleep(250)
  check(!running(), 'Application did not stop')
  console.log(arm, 'stopped')
} else {
  if (action === 'start') await start()
  check(running() && await healthy(), 'Application or database unavailable')
  console.log(arm, base, 'application ok, database up')
}
