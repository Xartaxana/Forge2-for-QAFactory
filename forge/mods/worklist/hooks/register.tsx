// card: B11
import { atom, read, update } from 'claude-code'
import type { Register } from 'claude-code'

import type { WorkRecord, WorkState } from '../types'

// The pane of the forge 2 work list. Carried from the old backlog pane; its data source is swapped to
// `python -B forge/tools/worklist.py view --json`. The pane computes, sorts, filters and counts nothing: every figure and
// order is the tool's. No timer: read at session start, after this session's tool call naming worklist.py, and on «обновить».
// Its only write is the owner's controls, through `worklist.py owner-set ... --by pane` (a plugin process, never an agent
// tool call, so C1-5's hook rule does not see it).
const SCRIPT = 'forge/tools/worklist.py'
const PANE = 'worklist'
const TITLE = 'Список работы'
const EMPTY: WorkState = { view: null, error: '', updatedAt: '', releaseOnly: false }
const READY_TEXT = 'готовься к компакту'

const state = atom({ plugin: 'worklist', key: 'state' } as const, EMPTY, { shape: 'state-1' })
const open = atom({ plugin: 'worklist', key: 'open' } as const, [] as string[], { shape: 'open-1' })

// the old pane's three colours, carried
const PRIO_COLOR: Record<string, string> = { P1: '#e5534b', P2: '#e0a030', P3: '#5b8def' }
const PRIO_LABEL: Record<string, string> = { P1: 'П1', P2: 'П2', P3: 'П3' }
const RED = '#e5534b'

async function run($: any, args: string[]): Promise<{ ok: boolean; out: string }> {
  const ran = await $.process.run(['python', '-B', SCRIPT, ...args], { timeoutMs: 120000 })
  return { ok: ran.exitCode === 0, out: ran.exitCode === 0 ? ran.stdout : (ran.stdout + ran.stderr || `${SCRIPT} failed`).slice(-400) }
}

// keep: an error that must survive this refresh (a refused owner-set; t-2103 finding 10: a good read wiped it at once)
async function refresh($: any, releaseOnly?: boolean, keep = ''): Promise<void> {
  const both = (e: string) => (keep ? `${keep}
${e}` : e)
  try {
    const only = releaseOnly ?? (await read($, state)).releaseOnly
    const got = await run($, ['view', '--json', ...(only ? ['--release'] : [])])
    if (!got.ok) {
      await update($, state, s => ({ ...s, view: null, error: both(got.out) }))
      return
    }
    await update($, state, () => ({ view: JSON.parse(got.out), error: keep, updatedAt: new Date().toLocaleTimeString(), releaseOnly: only }))
  } catch (err) {
    await update($, state, s => ({ ...s, view: null, error: both(String(err).slice(0, 400)) }))
  }
}

async function ownerSet($: any, id: string, flag: string, value: string): Promise<void> {
  const got = await run($, ['owner-set', id, flag, value, '--by', 'pane'])
  await refresh($, undefined, got.ok ? '' : got.out)
}

function toggle(list: string[], key: string): string[] {
  return list.includes(key) ? list.filter(k => k !== key) : [...list, key]
}

// AR-27/28: an unreadable list or a read not yet done is never `пусто`; `пусто` only for the tool's `no records yet`
// (t-2103 finding 9)
function countText(s: WorkState): string {
  const v = s.view
  if (s.error) return `Список: ошибка -- ${s.error.split('\n')[0].slice(0, 120)}`
  if (!v) return 'Список: не прочитан'
  if (!v.counts) return v.empty === 'no records yet' ? 'Список: пусто' : `Список: ${v.empty ?? 'не прочитан'}`
  const p = v.counts.per_priority
  return `Список: ${v.counts.total} открыто · П1 ${p.P1} · Архитектору ${v.counts.for_architect} · ${v.counts.redecide} пересмотреть`
}

export const register: Register = on => {
  on('session.start', async ($, e, next) => {
    const started = await next(e)
    // Only in a forge 2 checkout: elsewhere the mod stays silent.
    if (!(await $.fs.exists(SCRIPT))) return started
    await $.command.register({ name: 'worklist', description: 'Открыть панель «Список работы»' })
    void $.ui.open({ id: PANE, title: TITLE })
    void refresh($)
    return started
  })

  on('command.run', { command: 'worklist' }, async $ => {
    await $.ui.open({ id: PANE, title: TITLE })
    void refresh($)
    return { text: 'Панель «Список работы» открыта.' }
  })

  on('tool.call', async ($, e, next) => {
    const ran = await next(e)
    if (JSON.stringify((e as any).input ?? {}).includes('worklist.py')) void refresh($)
    return ran
  })

  // The count row above the prompt: always shown in a forge 2 checkout, with its three buttons; it puts itself BELOW what
  // the plugins beneath draw (the cost band stays first), carried ordering.
  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    const below = await next(e)
    if (e.props?.hasSurvey) return below
    if (!(await $.fs.exists(SCRIPT))) return below
    const s = await read($, state)
    const { Box, Text, Button } = $.ui.resolve(e)
    return (
      <Box flexDirection="column">
        {below}
        <Box flexDirection="row">
          {s.error ? <Text color={RED}>{countText(s)}{'  '}</Text> : <Text dimColor>{countText(s)}{'  '}</Text>}
          <Button key="worklist-open" label="Открыть" onPress={() => { void $.ui.open({ id: PANE, title: TITLE }); void refresh($) }} />
          <Box flexGrow={1} />
          <Button
            key="worklist-ready"
            label="Be ready to compact"
            onPress={async () => {
              try {
                await $.prompt.submit({ text: READY_TEXT, asUser: true })
              } catch (err) {
                $.ui.toast(`Be ready to compact: ${String((err as Error)?.message ?? err)}`)
              }
            }}
          />
          <Button
            key="worklist-compact"
            label="/compact"
            onPress={async () => {
              try {
                await $.command.run({ command: 'compact', args: '' })
              } catch (err) {
                $.ui.toast(`/compact: ${String((err as Error)?.message ?? err)}`)
              }
            }}
          />
        </Box>
      </Box>
    )
  })

  on('ui.render', { component: 'Pane', requestId: PANE }, async ($, e) => {
    const { Box, Text, Button } = $.ui.resolve(e)
    const s = await read($, state)
    const opened = await read($, open)
    const flip = (key: string) => () => void update($, open, list => toggle(list, key))
    const row = (r: WorkRecord) => {
      const color = (r.priority && PRIO_COLOR[r.priority]) || '#999999'
      // hers drawn filled, an agent's hollow
      const mark = r.priority ? (r.priority_by === 'owner' ? '●' : '○') : '·'
      const src = r.owner_source ? Object.entries(r.owner_source).map(([k, v]) => `${k}: ${v}`).join(' · ') : ''
      return (
        <Box flexDirection="column" key={r.id} paddingLeft={2}>
          <Box flexDirection="row">
            <Text mono color={color}>{mark} {r.id}{' '}</Text>
            <Text dimColor>{r.kind_label} {r.state}{r.by ? ` (${r.by})` : ''}{r.due ? ' · пересмотреть' : ''}{r.release_passed ? ` · релиз ${r.release_passed} прошёл` : ''}{' '}</Text>
            <Text>{r.text}</Text>
          </Box>
          <Box flexDirection="row" paddingLeft={2}>
            {src && <Text dimColor size="caption">{src}{'  '}</Text>}
            {['P1', 'P2', 'P3'].map(p => (
              <Button key={`${r.id}-${p}`} plain onPress={() => void ownerSet($, r.id, '--priority', p)}>{PRIO_LABEL[p]}{' '}</Button>
            ))}
            <Button key={`${r.id}-none`} plain onPress={() => void ownerSet($, r.id, '--priority', 'none')}>—{' '}</Button>
            <Button key={`${r.id}-yes`} plain onPress={() => void ownerSet($, r.id, '--release', 'yes')}>в релиз{' '}</Button>
            <Button key={`${r.id}-no`} plain onPress={() => void ownerSet($, r.id, '--release', 'no')}>не в релиз</Button>
          </Box>
        </Box>
      )
    }
    return (
      <Box flexDirection="column">
        <Box flexDirection="row">
          <Text weight="semibold" color={s.error ? RED : undefined}>{countText(s)}{'  '}</Text>
          <Button key="release-filter" plain onPress={() => void refresh($, !s.releaseOnly)}>{s.releaseOnly ? '[В релиз]' : 'В релиз'}{' '}</Button>
        </Box>
        <Box flexDirection="row">
          <Text dimColor size="caption">обновлено {s.updatedAt || '—'}{'  '}</Text>
          <Button key="refresh" plain onPress={() => void refresh($)}>обновить</Button>
        </Box>
        {s.error && <Text color={RED}>{s.error}</Text>}
        {s.view?.release_error && <Text color={RED}>release: unknown -- {s.view.release_error.split('\n')[0]}</Text>}
        {s.view?.empty && <Text dimColor>{s.view.empty}</Text>}
        {(s.view?.groups ?? []).map(g => {
          const key = `g:${g.key}`
          const folded = opened.includes(key)
          return (
            <Box flexDirection="column" key={key}>
              <Button key={key} plain onPress={flip(key)}>
                {folded ? '▸ ' : '▾ '}
                <Text weight="semibold">{g.label}</Text>
                <Text dimColor> · {g.records.length}</Text>
              </Button>
              {!folded && g.records.map(row)}
            </Box>
          )
        })}
      </Box>
    )
  })
}
