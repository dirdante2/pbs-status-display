import { t, has, date, day, message } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, back, panel, pairs, note, details, refresh, busy, confirm } from './ui.js'
import { firmwareText } from './device.js'
import { device as displayName } from './names.js'

const running = r => r && !['ok', 'failed', 'rolled_back'].includes(r.Step)
const flashing = r => r?.Step == 'ok' && ['waiting', 'running'].includes(r.Firmware)

// Lücke zwischen fertiger Installation und Beginn der Display-Aktualisierung
const settling = r => r?.Step == 'ok' && !r.Firmware && Date.now() / 1000 - r.Time < 30

// Texte der Änderungsliste sind deutsch, `…` darin ist Code
const text = s => s.split('`').map((x, i) => i % 2 ? h('code', x) : x)
const changes = c => h('ul.changes', c.Items.map(x => h('li', x.Kind && h('span.kind.' + x.Kind, t(`change.${x.Kind}`)), h('span', { lang: 'de' }, text(x.Text)))))
const release = c => h('div.release', h('h3', c.Version ? t('version.n', { version: c.Version }) : t('changes.unreleased'), c.Date && h('span.muted', day(c.Date))), changes(c))
const outside = (href, label) => h('a', { href, target: '_blank', rel: 'noopener' }, label)

export default async function update(box, app) {
  const out = h('div.stack')
  let timer, closed = false, last, waiting = false, tried = false
  box.append(back('#/settings', t('nav.settings')), head(t('set.update'), t('set.update.text')), out)

  function progress(d) {
    const r = d.Run
    if (running(r)) return note('info', h('strong', t('update.runs', { version: r.Version })), h('progress', { 'aria-label': t('update.runs', { version: r.Version }) }), h('p', t(`update.step.${r.Step}`)), h('p.small', t('update.keep')))
    if (flashing(r) || settling(r)) return note('info', h('strong', t('update.firmware')), h('progress', d.Job.Running ? { max: '100', value: String(d.Job.Percent), 'aria-label': t('update.firmware') } : { 'aria-label': t('update.firmware') }), h('p.small', t('job.keep')))
    // Ergebnisse nur zeigen, solange sie frisch sind
    if (!r || Date.now() / 1000 - r.Time > 86400) return null
    if (r.Step == 'rolled_back') return note('warn', h('p', t('update.rolled_back', { version: r.Version, old: r.From })), h('p.small', t('update.reason', { reason: has(`update.error.${r.Error}`) ? t(`update.error.${r.Error}`) : r.Error })))
    if (r.Step == 'failed') return note('bad', h('p', t('update.failed', { version: r.Version })), h('p.small', t('update.reason', { reason: has(`update.error.${r.Error}`) ? t(`update.error.${r.Error}`) : r.Error })))
    if (r.Version != d.Version && !app.session.Demo) return null
    if (r.Firmware == 'failed') return note('warn', h('p', t('update.ok.nofirmware', { version: r.Version })), h('div', link('display', t('set.device'), '#/settings/device')))
    return note('good', h('p', t('update.ok', { version: r.Version })))
  }
  // Firmware der angeschlossenen Displays; aufgespielt wird sie auf der Seite des Displays
  function displays(d) {
    const old = d.Displays.filter(x => x.Outdated).length || Number(d.Firmware.Outdated)
    return panel('display', t('version.firmware'), old > 0 && note('info', h('p', old > 1 ? t('firmware.outdated.many', { n: old, version: d.Firmware.Bundled }) : t('firmware.outdated', { version: d.Firmware.Bundled }))),
      d.Displays.length ? pairs(d.Displays.map(x => [displayName(x.Path), firmwareText(x, d.Firmware.Bundled)])) : h('p.muted', d.Firmware.Installed || t('found.nothing')),
      h('div.btns', link('display', t('found.open'), '#/settings/device', old ? '.main' : '')))
  }
  // Schalter für die Automatik: speichert sofort
  function toggle(d, key, name, err, off) {
    const b = h('button.switch', { type: 'button', role: 'switch', 'aria-checked': String(d[key]), 'aria-label': t(name), 'data-key': key, onclick: async () => {
      await busy(b, err, async () => { await post('config', { [key]: !d[key] }); await load() })
      out.querySelector(`[data-key=${key}]`)?.focus({ preventScroll: true })
    } })
    b.disabled = off
    return h('div.option', h('div', h('strong', t(name)), h('p.small.muted', t(name + '.text'))), b)
  }
  function build(d) {
    const go = button('update', t('update.go', { version: d.Available }), async () => {
      if (await confirm(t('update.go', { version: d.Available }), [t('update.ask'), t('update.ask.alarm')], t('update.start'))) busy(go, err, async () => { await post('update/install'); tried = true; await load() })
    }, '.main'), err = h('p.err', { role: 'alert' })
    const check = button('refresh', t('update.check'), () => busy(check, err, async () => { await post('update/check'); await load() }))
    check.disabled = d.Checking
    // Aufgeklappt: die laufende Version samt eigenen, noch nicht veröffentlichten Änderungen
    const cut = d.Changelog.findIndex(c => c.Version) + 1, now = d.Changelog.slice(0, cut), earlier = d.Changelog.slice(cut)
    const active = running(d.Run) || flashing(d.Run) || settling(d.Run)
    const fresh = d.Available && !active
    return [progress(d),
      // Ganz oben: neue und installierte Version samt Knopf, darunter erst die Änderungen
      panel('update', fresh ? t('update.new', { version: d.Available }) : !d.Error && !d.Available && d.Latest && !d.Checking ? t('update.none') : t('versions'),
        pairs([fresh && [t('version.new'), h('strong.ok', d.Available)], [t('version.installed'), h('strong', d.Version)]], '.versions'),
        d.Error && h('p.err', message(d.Error)), fresh && !d.Supported && note('info', h('p', message({ Code: 'update_unsupported' }))),
        !active && h('div.btns', fresh && d.Supported && go, check), err,
        pairs([[t('version.checked'), d.Checking ? t('update.checking') : d.Checked ? date(d.Checked) : t('never')]]),
        h('div.options', toggle(d, 'AutoUpdate', 'auto.app', err, !d.Supported), toggle(d, 'AutoFirmware', 'auto.display', err, !d.Supported || !d.AutoUpdate)),
        h('p.small.muted', !d.Supported && !fresh ? message({ Code: 'update_unsupported' }) : d.AutoUpdate ? t('update.auto.on') : t('update.auto'))),
      displays(d),
      fresh && panel('info', t('update.changes', { version: d.Available }), d.Latest.Changes.filter(c => c.Items.length).map(release), d.Latest.URL && h('p', outside(d.Latest.URL, t('update.page')))),
      panel('pages', t('changes'), now.map(release), earlier.length > 0 && details(t('changes.earlier'), earlier.map(release)), h('p', outside(d.Project + '/blob/main/CHANGELOG.md', t('about.changelog')))),
      panel('info', t('about'), h('p', t('about.text')), h('p', t('about.github')),
        h('ul.links', h('li', outside(d.Project, t('about.link'))), h('li', outside(d.Project + '/issues', t('about.issues')))))]
  }
  async function load() {
    const d = await get('update', 5000)
    if (closed) return false
    // Neue Version läuft: Seite mit deren Dateien neu laden
    if (last && last.Version != d.Version) { location.reload(); return false }
    last = d
    waiting = running(d.Run)
    refresh(out, d, () => build(d))
    for (const e of out.querySelectorAll('.panel>*+*:not(h2)')) e.style.marginTop = '.75rem'
    return d.Checking || running(d.Run) || flashing(d.Run) || settling(d.Run)
  }
  async function run() {
    let fast = waiting
    try { if (!document.hidden) fast = await load() } catch (e) {
      if (!e.Code) throw e
      if (waiting && e.Code == 'offline') refresh(out, 'restart', () => note('info', h('strong', t('update.runs', { version: last.Run.Version })), h('progress', { 'aria-label': t('update.restart') }), h('p', t('update.restart'))))
    }
    if (!closed) timer = setTimeout(run, fast ? 1000 : 10000)
  }
  await run()
  return { close() { closed = true; clearTimeout(timer) } }
}
