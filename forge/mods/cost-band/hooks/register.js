// card: B12
// cost-band: a band above the prompt with the model, tokens per scope, the list price, the cache hit rate and the time until the
// cache goes cold. Every figure is `python -B forge/tools/band.py <session id>`'s (B4's one source); this pane computes no price,
// rate or ratio. Its only arithmetic is the countdown (last_ts + ttl_ms - now): display arithmetic, named in card B12.
// The settings row that turns this plugin on (`<plugin>@<marketplace name>: true`) is placed by the Lead; before that the plugin is inert.

const REFRESH_MS = 5000
const TICK_MS = 1000
const WAIT_MS = 60000 // a transcript not found after this long names the root: the waiting text never hides a wrong root
const SCRIPT = 'forge/tools/band.py'

let data = null
let error = null
let root = ''
let isHidden = false
let isBusy = false
let startedAt = 0

const fmtTokens = (n) =>
  n >= 1e9 ? (n / 1e9).toFixed(2) + 'B' : n >= 1e6 ? (n / 1e6).toFixed(1) + 'M' : n >= 1e3 ? Math.round(n / 1e3) + 'K' : String(n)

const tokensOf = (t) => t.in + t.out + t.cache_read + t.cache_write_5m + t.cache_write_1h

// the price label: band.py's figure, its tariff date(s), the short form of F100's "not checked against the harness"
function priceText(d) {
  if (d.unknown_rate) return 'тариф неизвестен: ' + d.unknown_rate.join(', ')
  if (d.no_rates) return 'цена: нет тарифов -- ' + d.no_rates
  if (d.price === undefined) return null
  const amount = d.price >= 100 ? d.price.toFixed(0) : d.price.toFixed(2)
  const date = d.tariff_from === d.tariff_to ? 'по тарифу ' + d.tariff_from : 'по тарифам ' + d.tariff_from + '..' + d.tariff_to
  return amount + ' ' + d.currency + ' ' + date + ', не сверено'
}

function coolLine(now) {
  if (data?.last_ts == null) return null
  const left = Date.parse(data.last_ts) + data.ttl_ms - now
  if (left <= 0) return { text: 'кэш остыл', color: 'red' }
  const ttl = data.ttl_ms >= 3600000 ? '1ч' : '5м'
  const s = Math.floor(left / 1000)
  return { text: 'остынет через ' + Math.floor(s / 60) + ':' + String(s % 60).padStart(2, '0') + ' (' + ttl + ')', color: left < 120000 ? 'yellow' : undefined }
}

function waitText() {
  if (error === 'transcript not found') {
    return Date.now() - startedAt > WAIT_MS ? 'cost-band: транскрипт не найден в ' + root : 'cost-band: жду первого ответа модели'
  }
  return error ? 'cost-band: ' + error : 'cost-band: считаю…'
}

async function refresh($) {
  if (isBusy) return // a run still busy skips the tick
  isBusy = true
  try {
    const sid = await $.session.id()
    let r
    try {
      r = await $.process.run(['python', '-B', SCRIPT, String(sid)])
    } catch {
      error = 'python не найден' // no retry loop
      return
    }
    // the exit code is read as B11's pane does: a traceback or the Store python alias (9009) is an error line, never data = {}
    if (r.exitCode !== 0) {
      error = ((r.stderr || '').trim().split('\n').pop() || 'band.py exit ' + r.exitCode).slice(0, 200)
      return
    }
    const parsed = JSON.parse(r.stdout.trim().split('\n').pop() || '{}')
    if (parsed.error) {
      error = parsed.error
      root = parsed.root ?? root
    } else if (!parsed.main || !parsed.sub) {
      error = 'band.py: no figures'
    } else {
      data = parsed
      error = null
    }
  } catch (err) {
    error = String(err?.message ?? err).slice(0, 200)
  } finally {
    isBusy = false
    $.ui.invalidate('ui.render')
  }
}

export function register(on) {
  on('session.start', async ($, e, next) => {
    data = null
    error = null
    startedAt = Date.now()
    $.clock.every(REFRESH_MS, () => refresh($))
    $.clock.every(TICK_MS, () => {
      if (!isHidden && data !== null) $.ui.invalidate('ui.render')
    })
    void refresh($)
    try {
      await $.command.register({
        name: 'cost-band',
        description: 'Show or hide the cost band above the prompt; "json" prints the raw object',
        argumentHint: '[json]',
        immediate: true,
      })
    } catch {}
    return next(e)
  })

  on('turn.complete', async ($, e, next) => {
    void refresh($)
    return next(e)
  })

  on('command.run', { command: 'cost-band' }, async ($, e) => {
    if (e.args.trim() === 'json') {
      for (let i = 0; i < 60 && isBusy; i++) await $.clock.sleep(500)
      await refresh($)
      return { text: '```json\n' + JSON.stringify({ data, error }, null, 2) + '\n```' }
    }
    isHidden = !isHidden
    $.ui.invalidate('ui.render')
    return { text: isHidden ? 'cost band hidden' : 'cost band shown' }
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    if (isHidden || e.props.hasSurvey) return next(e)
    const { Box, Text } = $.ui.resolve(e)
    let rows
    if (data === null) {
      rows = [Text({ dimColor: true, wrap: 'truncate-end', children: [waitText()] })]
    } else {
      const hit = data.cache_hit === null ? '—' : Math.round(data.cache_hit * 100) + '%'
      const cool = coolLine(Date.now())
      const money = priceText(data)
      const top = [
        Text({ bold: true, children: [String(data.model ?? '?').replace(/^claude-/, '')] }), // a non-str model never throws (review 2 N1)
        Text({ dimColor: true, children: [' · сессия '] }),
        Text({ children: [fmtTokens(tokensOf(data.main))] }),
        Text({ dimColor: true, children: [' · сабагенты (' + data.agents + ') '] }),
        Text({ children: [fmtTokens(tokensOf(data.sub))] }),
      ]
      if (money) top.push(Text({ color: data.price === undefined ? 'yellow' : undefined, children: [' · ' + money] }))
      top.push(Text({ dimColor: true, children: [' · кэш ' + hit] }))
      if (data.bad_lines > 0) top.push(Text({ color: 'yellow', children: [' · битых строк: ' + data.bad_lines] }))
      // a failure after a good run: the old figures stay, the error beside them says they are stale (review 2 N2)
      if (error) top.push(Text({ color: 'yellow', children: [' · cost-band: ' + error] }))
      if (cool !== null) {
        top.push(Text({ dimColor: true, children: [' · '] }))
        top.push(cool.color ? Text({ color: cool.color, children: [cool.text] }) : Text({ children: [cool.text] }))
      }
      rows = [Box({ flexDirection: 'row', children: top })]
    }
    const theirs = await next(e)
    if (theirs) rows.push(theirs)
    return Box({ flexDirection: 'column', children: rows })
  })
}
