import { t, value, bytes, num, message, time } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, note, panel, pairs, details, refresh, busy, toast, announce } from './ui.js'
import { canvas, draw } from './display.js'
import * as names from './names.js'

const alarmed = (s, code, name) => s.Alarms.some(a => a.Active && a.Code == code && (name == null || (a.Arg ?? '') == name || (a.Arg ?? '').startsWith(name + ' ')))
const chip = (kind, text) => h('span.chip.' + kind, text)
const wait = () => h('p.muted', t('checking'))

// Fehlgeschlagene Prüfungen: Ohne sie wäre „Alles in Ordnung“ zu viel versprochen
const blind = s => (s.Notes ?? []).filter(n => n.Code.endsWith('_unreadable') || n.Code == 'tasks_format' || n.Code == 'smart_unknown')

// Laufzeit einer PBS-Aufgabe nach der Uhr des Servers
function runtime(a, s) {
  const m = Math.max(0, Math.floor((Date.parse(s.Updated) / 1000 - a.Start) / 60))
  return m < 1 ? t('runtime.new') : m < 60 ? t('runtime.min', { m }) : t('runtime.hours', { h: Math.floor(m / 60), m: m % 60 })
}
const jobs = f => (f.Active ?? []).filter(a => a.Start > 0)
function activityRow(a, s) {
  const rest = a.Rest >= 0 && t('pool.rest', { h: Math.floor(a.Rest / 3600), m: Math.floor(a.Rest / 60) % 60 })
  return h('li', h('strong', t(`activity.${a.Kind}`, { name: a.Name }).trim()), a.Pct >= 0 && h('span', `${num(a.Pct)} %`, rest && `, ${rest}`), a.Start > 0 && h('span.muted', runtime(a, s)))
}
const activityCard = s => s.Facts.Active?.length > 0 && h('section.panel.activity', h('h2', icon('refresh'), t('activity')), h('ul.rows', s.Facts.Active.map(a => activityRow(a, s))))

function stateCard(s) {
  const active = s.Alarms.filter(a => a.Active), open = s.Alarms.filter(a => a.Pending)
  const kind = (s.Facts.Starting || !s.Facts.SlowDone) && !s.Alarms.length ? 'wait' : active.length ? 'bad' : open.length || blind(s).length ? 'warn' : 'good'
  const title = { wait: t('state.wait'), good: t('state.good'), warn: open.length ? t('state.solved') : t('state.blind'), bad: active.length == 1 ? t('state.one') : t('state.many', { n: active.length }) }[kind]
  const ack = open.length > 0 && button('check', t('ack'), e => busy(e.currentTarget, null, async () => { await post('ack'); toast(t('ack.done')) }), '.main')
  if (ack && !s.Remote) { ack.disabled = true; ack.title = message({ Code: 'no_remote' }) }
  return [
    h('section.state.' + kind, h('div.mark', icon(kind == 'good' ? 'check' : kind == 'wait' ? 'refresh' : 'warn')),
      h('div', h('h1', title), h('p.meta', kind == 'wait' ? t('state.wait.text') : kind == 'good' ? t('state.good.text') : kind == 'warn' && open.length ? t('state.solved.text') : kind == 'bad' && open.length ? t('state.open.text') : '')), ack),
    blind(s).length > 0 && h('ul.panel.alarmlist', blind(s).map(n => h('li', message(n)))),
    s.Alarms.length > 0 && h('ul.panel.alarmlist', s.Alarms.map(a => h('li', h('strong', names.alarm(a)),
      !a.Active ? chip('ok', t('alarm.solved')) : null, a.Pending ? chip('warn', t('alarm.pending')) : s.Remote && chip('', t('alarm.seen'))))),
  ]
}

function displayNote(s) {
  const c = s.USB.Code
  if (c == 'virtual' || c == 'connected' || c == 'checking') {
    return s.Firmware.Outdated && note('info', h('p', t('firmware.outdated', s.Firmware.Bundled ? { version: s.Firmware.Bundled } : {})), h('div', link('update', t('firmware.go'), '#/settings/device')))
  }
  const calm = ['waiting', 'searching', 'setup_running', 'testing', 'device_changed'].includes(c)
  return note(calm ? 'info' : 'warn', h('p', message(s.USB)), !calm && h('div', link('display', t('device.setup'), '#/settings/device')))
}

const serverTile = s => {
  const f = s.Facts, hot = (code, v) => h('span' + (alarmed(s, code) ? '.bad' : ''), v)
  return [panel('server', t('group.server'), pairs([
    [t('cpu'), h('span', value(f.CPU), ', ', hot('cpu_temp', value(f.Temp)))],
    [t('ram'), hot('ram_full', f.RAMTotal ? t('of', { a: bytes(f.RAMUsed), b: bytes(f.RAMTotal) }) : t('na'))],
    [t('power'), f.Shelly ? f.Shelly.OK ? `${num(f.Shelly.W)} W` : t('power.offline') : t('power.cpu', { w: value(f.Power) })],
    [t('uptime'), f.Up ? t('uptime.value', (([, d, hh, m]) => ({ d: +d, h: +hh, m: +m }))(/(\d+)d (\d+)h (\d+)m/.exec(f.Up) ?? [0, 0, 0, 0])) : t('na')],
    [t('address'), f.IP || t('na')]]),
  details(t('more'), pairs([
    [t('cpu.cores'), f.Cores ? t('cpu.count', { c: f.Cores, t: f.Threads }) : t('na')],
    [t('cpu.clock'), f.ClockMax ? `${num(f.Clock)} / ${num(f.ClockMax)} GHz` : t('na')],
    [t('cpu.power'), value(f.Power)],
    [t('ram.arc'), f.ARCSize ? t('arc.value', { a: bytes(f.ARCSize), b: bytes(f.ARCMax) }) : t('na')],
    ...(f.RAMTemp ?? []).map(x => [t('ram.module', { n: x.Name }), hot('ram_hot', `${num(x.C, 0)} °C`)]),
    f.Shelly?.OK && [t('energy'), `${num(f.Shelly.Wh / 1000)} kWh, ${num(f.Shelly.V, 0)} V`]])))]
}
const spoken = ['Backup', 'Verify', 'Sync', 'Alarm'] // Symbole der Kopfzeile, für Vorleseprogramme
const meter = (name, pct, free, bad) => h('div.store', h('div', h('strong', name), h('span' + (bad ? '.bad' : ''), pct == null ? t('missing') : t('used', { p: num(pct) }))),
  pct != null && [(() => { const i = h('i'); i.style.width = Math.min(100, pct) + '%'; return h('div.meter' + (bad ? '.bad' : ''), { 'aria-hidden': 'true' }, i) })(), h('span.small.muted', t('free', { size: free }))])
function storageTile(s) {
  const f = s.Facts
  if (!f.SlowDone) return panel('storage', t('group.storage'), wait())
  return panel('storage', t('group.storage'),
    (f.Stores ?? []).map(x => x.Offline ? h('div.store', h('div', h('strong', x.Name), h('span.muted', t('store.offline')))) : meter(x.Name, x.Missing ? null : x.Pct, bytes(x.Free), x.Missing || alarmed(s, 'store_full', x.Name))),
    !f.Stores?.length && h('p.muted', (s.Notes ?? []).some(n => n.Code == 'stores_unreadable') ? message({ Code: 'stores_unreadable' }) : t('stores.none')),
    f.Root && meter(t('page.speicher/system'), f.Root.Pct, bytes(f.Root.Free), alarmed(s, 'root_full')),
    f.Pools?.length > 0 && h('ul.rows', f.Pools.map(p => {
      const io = f.PoolIO?.[p.Name], bad = p.Health != 'ONLINE' || alarmed(s, 'pool_error', p.Name) || alarmed(s, 'pool_full', p.Name)
      return h('li', h('div', h('strong', t('page.pool', { name: p.Name })), p.Scan && h('p.small', t(p.Scan.Name == 'RESILVER' ? 'pool.resilver' : 'pool.scrub'), p.Scan.Pct >= 0 && ` ${num(p.Scan.Pct)} %`,
        p.Scan.Rest >= 0 && ', ' + t('pool.rest', { h: Math.floor(p.Scan.Rest / 3600), m: Math.floor(p.Scan.Rest / 60) % 60 })),
      h('p.small.muted', p.Errors && (p.Errors.Read + p.Errors.Write + p.Errors.Sum + p.Errors.Data ? t('pool.errors', { r: p.Errors.Read, w: p.Errors.Write, c: p.Errors.Sum, d: p.Errors.Data }) : t('pool.clean')),
        io && ' ' + t('pool.io', { r: num(io[0] / 1e6), w: num(io[1] / 1e6) }))),
      chip(bad ? 'bad' : 'ok', p.Health == 'MISSING' ? t('missing') : p.Health == 'ONLINE' ? t('pool.online', { cap: value(p.Cap) }) : p.Health))
    })))
}
function backupTile(s) {
  const f = s.Facts, x = f.Tasks
  if (!f.SlowDone) return panel('backups', t('group.backups'), wait())
  if (!x) return panel('backups', t('group.backups'), h('p.muted', message({ Code: 'tasks_unreadable' })))
  return panel('backups', t('group.backups'), h('p.lead' + (x.Fail ? '.bad' : ''), x.Fail ? t('backups.failed', { n: x.Fail }) : x.Done ? t('backups.good', { n: x.Done }) : t('backups.none')),
    h('p.muted', t('backups.span', { h: s.TaskHours })), x.Fail > 0 && x.Done > 0 && h('p', t('backups.good', { n: x.Done })), jobs(f).length > 0 && h('p', t('backups.jobs', { n: jobs(f).length })),
    x.Fail > 0 && details(t('backups.list'), h('ul.rows', x.Failed.map(v => h('li', names.task(v))))))
}
function diskTile(s) {
  const f = s.Facts, d = f.Disks ?? []
  if (!f.SlowDone) return panel('disks', t('group.disks'), wait())
  if (!d.length) return panel('disks', t('group.disks'), h('p', t('disks.none')), h('p', h('a', { href: '#/settings/watch' }, t('disks.choose'))))
  const bad = d.filter(x => x.Health == 'FAILED' || x.Health == 'MISSING' || alarmed(s, 'disk_hot', x.ID)), hot = Math.max(...d.map(x => parseInt(x.Temp)).filter(x => x >= 0))
  const health = x => x == 'OK' ? t('disk.ok') : x == 'FAILED' ? t('disk.failed') : x == 'MISSING' ? t('missing') : x == '--' ? t('na') : t('disk.sleep')
  return panel('disks', t('group.disks'), h('p.lead' + (bad.length ? '.bad' : ''), bad.length ? t('disks.bad', { n: bad.length }) : t('disks.good', { n: d.length })),
    hot > -Infinity && h('p.muted', t('disks.hot', { c: hot })),
    details(t('disks.list'), h('ul.rows', d.map(x => h('li', h('span', names.diskName(x.ID)), h('span' + (bad.includes(x) ? '.bad' : '.muted'), health(x.Health), x.Temp != '--' && ', ' + value(x.Temp)))))))
}
function networkTile(s) {
  const f = s.Facts, cards = f.NICs ?? []
  const total = b => b < 0 ? t('na') : bytes(b)
  const rate = v => value(!v || v == '--' ? '' : v.replace(' ', '').replace(/(MB\/s)?$/, 'MB/s'))
  // Die Einheit steht nur beim zweiten Wert, wenn beide da sind
  const short = (v, next) => v != '--' && next != '--' ? num(Number(v)) : rate(v)
  const flow = (ico, label, v) => h('span', { title: label }, icon(ico), h('span.sr', label + ' '), v)
  const bad = x => alarmed(s, 'nic_link', x.Name)
  const role = x => x.Up && x.Bond && h('span.chip' + (x.Bond == 'active' ? '.ok' : ''), t(x.Bond == 'active' ? 'net.active' : 'net.passive'))
  const speed = x => x.Up ? h('span', x.Speed ? value(x.Speed.replace(' ', '')) : t('na'), x.Half && ' ' + t('net.half')) : h('span' + (bad(x) ? '.bad' : '.muted'), t('net.nolink'))
  // Je Karte drei kurze Zeilen: Name und Link, Verkehr mit Status und Temperatur, Menge seit dem Start
  const card = x => h('div.nic', h('p', h('span.who', h('strong', x.Name), x.Master && h('span.muted', `(${x.Master})`)), speed(x)),
    (x.Up || x.Temp != '--') && h('p', x.Up ? h('span.flow', flow('down', t('net.in'), short(x.In, x.Out)), flow('up', t('net.out'), rate(x.Out))) : h('span'), role(x), x.Temp != '--' && h('span' + (alarmed(s, 'nic_hot', x.Name) ? '.bad' : '.muted'), value(x.Temp))),
    h('p.small.muted', h('span', t('net.since')), h('span.flow', flow('down', t('net.in'), total(x.RX)), flow('up', t('net.out'), total(x.TX)))))
  // Karten eines Verbunds teilen sich die Adresse: Sie steht einmal beim Verbund
  const byMaster = {}
  for (const x of cards) (byMaster[x.Master ? `${x.Master} ${x.IPs}` : `/${x.Name}`] ??= []).push(x)
  const groups = Object.values(byMaster)
  return panel('network', t('group.network'), pairs([[t('net.in'), rate(f.In)], [t('net.out'), rate(f.Out)]], '.versions'),
    groups.length > 0 && details(t('more'), h('div.nics', groups.map(g => h('div', g.map(card), h('div.nic', h('p', h('span.muted', t('address')), h('span', g[0].IPs?.join(', ') || t('net.noip')))))))))
}

export default function overview(box, app) {
  const part = cls => h('div' + (cls ? '.' + cls : ''))
  const state = part('live'), dev = part(), work = part('live'), tiles = { server: part('t-server'), storage: part('t-storage'), backups: part('t-backups'), disks: part('t-disks'), network: part('t-network') }
  const oled = canvas(t('display.live')), key = h('button.push', { type: 'button' }, t('display.key')), hint = h('p.muted.small'), light = h('p.small')
  const soundBtn = h('button.btn', { type: 'button', onclick: () => { sound = !sound; soundBtn.lastChild.textContent = sound ? t('sound.off') : t('sound.on'); if (sound) audio ??= new AudioContext(); tone(false) } }, icon('sound'), h('span', t('sound.on')))
  const notes = part(), stamp = h('p.small.muted')
  dev.style.margin = '0 0 1rem'
  box.append(state, dev, work, h('div.tiles.live', tiles.server, tiles.storage, tiles.backups, tiles.disks, tiles.network,
    h('section.wide', h('h2.sr', t('display.live')), h('div.plate', oled, key), h('div.under', hint, light, soundBtn)),
    h('div.wide', notes, h('div.under', stamp, button('refresh', t('recheck'), e => busy(e.currentTarget, null, async () => { await post('recheck'); toast(t('recheck.done')) }))))))

  let sound = false, audio, osc, down = false, closed = false, timer
  function tone(on) {
    if (on && sound && !osc) {
      osc = audio.createOscillator()
      const g = audio.createGain()
      g.gain.value = .05; osc.frequency.value = 2700
      osc.connect(g).connect(audio.destination); osc.start()
    } else if (!(on && sound) && osc) { osc.stop(); osc = null }
  }
  function press(v) {
    if (v == down || key.disabled) return
    down = v
    key.classList.toggle('down', v)
    post('key', { Down: v }).catch(() => {})
  }
  key.addEventListener('pointerdown', e => { if (e.button) return; key.setPointerCapture(e.pointerId); press(true) })
  for (const n of ['pointerup', 'pointercancel', 'lostpointercapture', 'blur']) key.addEventListener(n, () => press(false))
  key.addEventListener('contextmenu', e => e.preventDefault())
  // Leertaste: auf dem Knopf selbst oder wenn nichts anderes den Fokus hat
  const free = () => [document.body, document.querySelector('main'), key].includes(document.activeElement) && !document.querySelector('dialog[open]')
  const keydown = e => { if (e.code == 'Space' && free() || e.code == 'Enter' && document.activeElement == key) { e.preventDefault(); if (!e.repeat) press(true) } }
  const keyup = e => { if (down && (e.code == 'Space' || e.code == 'Enter')) { e.preventDefault(); press(false) } }
  const blur = () => press(false)
  addEventListener('keydown', keydown); addEventListener('keyup', keyup); addEventListener('blur', blur)

  let last, said
  async function display() {
    if (closed) return
    if (!document.hidden) {
      try {
        const d = await get('display', 3000)
        if (closed) return
        const k = JSON.stringify(d.Lines)
        if (k != last) { draw(oled, d.Lines); last = k; oled.setAttribute('aria-label', d.Lines ? `${t('display.live')}: ${d.Lines.map(x => x.replace(/[\x01-\x04]/g, ch => ` ${spoken[ch.charCodeAt(0) - 1]} `).trim()).filter(Boolean).join(', ')}` : t('display.off')) }
        key.classList.toggle('alarm', d.LED); key.classList.toggle('backup', !d.LED && d.Pulse)
        const text = d.LED ? d.Buzzer ? t('light.buzzer') : t('light.alarm') : d.Pulse ? t('light.backup') : d.Lines ? t('light.off') : t('display.sleeps')
        if (light.textContent != text) light.textContent = text
        tone(d.Buzzer)
      } catch (e) {
        if (!e.Code) throw e
        tone(false)
      }
    }
    timer = setTimeout(display, 200)
  }
  display()

  return {
    status(s) {
      refresh(state, [s.Alarms, s.Remote, s.Facts.SlowDone, s.Facts.Starting, blind(s)], () => stateCard(s))
      const now = state.querySelector('h1').textContent
      if (now != said) { if (said) announce(now); said = now }
      refresh(dev, [s.USB, s.Firmware], () => displayNote(s))
      const f = s.Facts
      refresh(work, [f.Active, jobs(f).map(a => runtime(a, s))], () => activityCard(s))
      refresh(tiles.server, [f, s.Alarms], () => serverTile(s))
      refresh(tiles.storage, [f.SlowDone, s.Notes, f.Stores, f.Root, f.Pools, f.PoolIO, s.Alarms], () => storageTile(s))
      refresh(tiles.backups, [f.SlowDone, f.Tasks, jobs(f).length, s.TaskHours], () => backupTile(s))
      refresh(tiles.disks, [f.SlowDone, f.Disks, s.Alarms], () => diskTile(s))
      refresh(tiles.network, [f.In, f.Out, f.NICs, s.Alarms], () => networkTile(s))
      const list = (s.Notes ?? []).filter(n => n.Code != 'checking' && !blind(s).includes(n))
      refresh(notes, list, () => list.length > 0 && details(t('notes', { n: list.length }), h('ul.notes', list.map(n => h('li', message(n))))))
      key.disabled = !s.Remote
      const text = s.Remote ? t('display.help', { s: s.IdleSeconds }) : message({ Code: 'no_remote' })
      if (hint.textContent != text) hint.textContent = text
      stamp.textContent = t('measured', { time: time(s.Updated) }) + ' ' + (s.Average ? t('values.note') + ' ' : '') + t('recheck.text')
    },
    connection(ok) { if (!ok) { draw(oled, ['PBS DISPLAY', t('display.lost'), '', '']); last = null; key.disabled = true; tone(false) } },
    close() {
      closed = true
      clearTimeout(timer)
      press(false); sound = false; tone(false); audio?.close()
      removeEventListener('keydown', keydown); removeEventListener('keyup', keyup); removeEventListener('blur', blur)
    },
  }
}
