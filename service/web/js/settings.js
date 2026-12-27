import { t, lang, message, num } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, back, panel, pairs, field, explained, number, choose, busy, toast, group, note } from './ui.js'
import { disk, diskName, device as deviceName } from './names.js'
import { prefs } from './main.js'

const up = () => back('#/settings', t('nav.settings'))
const none = x => x.length ? x : t('none')

export function menu(box) {
  const entry = (to, ico, badge) => h('li', h('a', { href: `#/settings/${to}` }, icon(ico), h('div', h('h2', t(`set.${to}`)), h('p', t(`set.${to}.text`))), badge, icon('right')))
  const dev = h('span.chip.warn', { hidden: true }, t('badge.update')), upd = h('span.chip.warn', { hidden: true }, t('badge.update'))
  box.append(head(t('nav.settings')), h('ul.menu.panel', entry('display', 'sun'), entry('watch', 'eye'),
    h('li', h('a', { href: '#/alarms' }, icon('bell'), h('div', h('h2', t('set.alarms')), h('p', t('set.alarms.text'))), icon('right'))),
    entry('server', 'server'), entry('webhooks', 'link'), entry('power', 'power'), entry('device', 'display', dev), entry('access', 'lock'), entry('update', 'update', upd)))
  return { status(s) { dev.hidden = !s.Firmware.Outdated; upd.hidden = !s.Update && !s.Firmware.Outdated } }
}

// Formular: action bekommt es zum Speichern und kann eine andere Zielseite liefern
export function form(app, action, target, ...kids) {
  const err = h('p.err', { role: 'alert' }), save = h('button.btn.main', { type: 'submit' }, icon('check'), app.welcome ? t('welcome.finish') : t('save'))
  return h('form', { oninput: () => { app.dirty = true }, onsubmit: e => {
    e.preventDefault()
    busy(save, err, async () => {
      const to = await action(e.target) ?? target
      app.dirty = false
      toast(t('saved'))
      app.go(app.welcome ? '' : to)
    })
  } }, kids, err, h('div.savebar', save, link('', app.welcome ? t('welcome.skip') : t('cancel'), app.welcome ? '#/' : '#/' + target)))
}

// Formular, das nur die eigenen Felder der Konfiguration speichert
const editor = (app, target, collect, ...kids) => form(app, async f => { await post('config', await collect(f)) }, target, ...kids)

export async function display(box) {
  const { Config: c } = await get('config')
  box.append(up(), head(t('set.display'), t('set.display.text')), h('div.stack',
    panel('sun', t('look'), h('div.btns.prefs', prefs()), h('p.muted.small', t('look.text'))),
    panel('display', t('times'), pairs([[t('idle'), t('seconds', { n: c.IdleSeconds })], [t('alarmtime'), t('seconds', { n: c.AlarmSeconds })], [t('values'), c.Average ? t('values.average') : t('values.live')]]), h('div.btns', link('edit', t('edit'), '#/settings/display/edit')))))
  box.querySelector('dl').style.marginBottom = '1rem'
}
export async function displayEdit(box, app) {
  const { Config: c } = await get('config')
  box.append(back('#/settings/display', t('set.display')), head(t('times')), editor(app, 'settings/display',
    f => ({ IdleSeconds: f.IdleSeconds.valueAsNumber, AlarmSeconds: f.AlarmSeconds.valueAsNumber, Average: f.Average.value == 'true' }),
    field(t('idle'), number('IdleSeconds', c.IdleSeconds, 1, 3600, t('unit.seconds')), t('idle.help')),
    field(t('alarmtime'), number('AlarmSeconds', c.AlarmSeconds, 1, 600, t('unit.seconds')), t('alarmtime.help')),
    field(t('values'), choose('Average', [['false', t('values.live')], ['true', t('values.average')]], Boolean(c.Average)), t('values.help'))))
}

export async function watch(box) {
  const { Config: c, Choices: x } = await get('config')
  const list = (all, sel, name) => h('ul.rows', none((sel ?? []).map(v => h('li', h('span', name(v)), !all.includes(v) && h('span.chip.bad', t('notfound'))))))
  box.append(up(), head(t('set.watch'), t('set.watch.text'), link('edit', t('edit'), '#/settings/watch/edit', '.main')), h('div.stack',
    panel('disks', t('group.disks'), list(x.Disks, c.Disks, diskName)),
    panel('storage', t('pools'), list(x.Pools, c.Pools, v => v), x.Pools.some(p => !(c.Pools ?? []).includes(p)) && h('p.muted.small', t('pools.unwatched', { list: x.Pools.filter(p => !(c.Pools ?? []).includes(p)).join(', ') }))),
    panel('network', t('cards'), list(x.NICs, c.NICs, v => v), pairs([[t('iface'), c.Interface || t('automatic')]]))))
}
export async function watchEdit(box, app) {
  const { Config: c, Choices: x } = await get('config')
  const lists = {}
  const checks = (key, title, help, name, preselect) => {
    const all = x[key] ?? [], sel = c[key] ?? [], shown = [...new Set([...all, ...sel])]
    lists[key] = shown
    const pre = preselect && app.welcome
    return h('section.panel', { role: 'group', 'aria-label': title }, explained(title, help), h('div.checks', shown.length ? shown.map(v => h('label', h('input', { type: 'checkbox', name: key, value: v, checked: sel.includes(v) || pre }), h('span', name(v)), !all.includes(v) && h('span.chip.bad', t('notfound')))) : h('p.muted', t('nothing'))))
  }
  const picked = (f, key) => ({ Shown: lists[key], Selected: [...f.querySelectorAll(`input[name=${key}]:checked`)].map(i => i.value) })
  const ifs = [...new Set([...(x.Interfaces ?? []), ...(c.Interface ? [c.Interface] : [])])]
  box.append(back(app.welcome ? '#/settings/device/install' : '#/settings/watch', app.welcome ? t('set.device') : t('set.watch')), head(app.welcome ? t('welcome.watch') : t('watch.edit'), t('watch.edit.text')), editor(app, 'settings/watch',
    f => ({ Disks: picked(f, 'Disks'), Pools: picked(f, 'Pools'), NICs: picked(f, 'NICs'), Interface: f.Interface.value }),
    checks('Disks', t('group.disks'), t('disks.help'), v => { const d = disk(v); return [h('span', d.model), d.serial && h('span.muted.small', ` ${d.serial}`), d.usb && h('span.chip', 'USB')] }),
    checks('Pools', t('pools'), t('pools.help'), v => v, true),
    checks('NICs', t('cards'), t('cards.help'), v => v),
    h('section.panel', field(t('iface'), choose('Interface', [['', t('automatic')], ...ifs.map(v => [v, v])], c.Interface), t('iface.help')))))
}

export const webUrl = v => { v = v.trim(); return v && !/^[a-z]+:\/\//i.test(v) ? 'http://' + v : v }
export async function server(box) {
  const { Config: c } = await get('config')
  box.append(up(), head(t('set.server'), t('set.server.text'), link('edit', t('edit'), '#/settings/server/edit', '.main')),
    panel('server', '', pairs([['server.name', c.ServerName], ['server.address', c.ServerAddress], ['server.display', c.DisplayURL]].map(([k, v]) => [t(k), v || h('span.muted', t('server.empty'))])), h('p.muted.small', t('server.note'))))
}
export async function serverEdit(box, app) {
  const { Config: c } = await get('config')
  const input = (name, more) => h('input', { type: 'text', name, value: c[name] ?? '', autocomplete: 'off', autocapitalize: 'off', spellcheck: false, ...more })
  box.append(back('#/settings/server', t('set.server')), head(t('set.server'), t('server.note')), editor(app, 'settings/server',
    f => ({ ServerName: f.elements.ServerName.value.trim(), ServerAddress: f.elements.ServerAddress.value.trim(), DisplayURL: webUrl(f.elements.DisplayURL.value) }),
    field(t('server.name'), input('ServerName', { maxlength: '100' }), t('server.name.help')),
    field(t('server.address'), input('ServerAddress', { maxlength: '253', placeholder: 'pbs.example.org' }), t('server.address.help')),
    field(t('server.display'), input('DisplayURL', { inputmode: 'url', placeholder: 'https://display.example.org' }), t('server.display.help'))))
}

const shellyUrl = v => { v = v.trim().replace(/\/+$/, ''); return v && !/^https?:\/\//i.test(v) ? 'http://' + v : v }
export async function power(box, app) {
  const { Config: c } = await get('config')
  const now = h('dd', t('checking'))
  box.append(up(), head(t('set.power'), t('set.power.text'), link('edit', c.Shelly ? t('edit') : t('power.add'), '#/settings/power/edit', '.main')),
    c.Shelly ? panel('power', t('plug'), h('dl.pairs', h('dt', t('plug.address')), h('dd', c.Shelly.replace(/^https?:\/\//, '')), h('dt', t('plug.channel')), h('dd', String(c.ShellyChannel)), h('dt', t('plug.now')), now)) : panel('power', '', h('p', t('power.none'))))
  return { status(s) { const p = s.Facts.Shelly; now.textContent = p?.OK ? `${num(p.W)} W` : p ? t('power.offline') : t('checking') } }
}
export async function powerEdit(box, app) {
  const { Config: c } = await get('config')
  const address = h('input', { type: 'text', name: 'Shelly', value: c.Shelly.replace(/^http:\/\//, ''), placeholder: '192.0.2.20', autocomplete: 'off', autocapitalize: 'off', spellcheck: false })
  const channel = h('select', { name: 'ShellyChannel' }), hint = h('p.small.muted', { role: 'status' })
  let last, run = 0, timer
  const only = (n, text, bad) => { channel.replaceChildren(h('option', { value: String(n) }, t('plug.nr', { n }))); hint.textContent = text; hint.classList.toggle('bad', !!bad) }
  async function look() {
    const u = shellyUrl(address.value), keep = Number(channel.value || c.ShellyChannel), me = ++run
    if (u == last) return
    last = u
    channel.disabled = !u
    if (!u) return only(keep, t('plug.first'))
    only(keep, t('plug.reading'))
    let list
    try { list = await get('shelly?url=' + encodeURIComponent(u)) } catch (e) { if (me == run) { only(keep, message(e), true); last = null } return }
    if (me != run) return
    const has = list.some(x => x.ID == keep), gone = !has && u == c.Shelly
    channel.replaceChildren(...list.map(x => h('option', { value: String(x.ID) }, `${x.ID}: ${x.Name || t('plug.unnamed')}, ${x.On ? x.W == null ? t('plug.on') : num(x.W) + ' W' : t('plug.off')}`)), ...gone ? [h('option', { value: String(keep) }, `${t('plug.nr', { n: keep })} (${t('notfound')})`)] : [])
    channel.value = String(has || gone ? keep : list[0].ID)
    hint.classList.toggle('bad', gone)
    hint.textContent = gone ? t('plug.gone') : t('plug.found', { n: list.length })
  }
  address.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(look, 700) })
  address.addEventListener('change', () => { clearTimeout(timer); look() })
  box.append(back('#/settings/power', t('set.power')), head(t('plug'), t('plug.text')), editor(app, 'settings/power',
    f => ({ Shelly: shellyUrl(address.value), ShellyChannel: Number(channel.value || 0) }),
    field(t('plug.address'), address, t('plug.address.help')), field(t('plug.channel'), channel, t('plug.channel.help'), hint)))
  look()
}

export async function deviceEdit(box, app) {
  const { Config: c, Choices: x } = await get('config')
  const known = ['virtuell', ...x.Serial], other = !known.includes(c.Device)
  const manual = h('input', { type: 'text', name: 'path', value: other ? c.Device : '', placeholder: '/dev/ttyACM0', autocomplete: 'off', autocapitalize: 'off', spellcheck: false, 'aria-label': t('device.path') })
  const radio = (v, title, text) => h('label', h('input', { type: 'radio', name: 'Device', value: v, checked: v == (other ? '' : c.Device) }), h('span', title, text && h('span.small.muted', h('br'), text)))
  manual.addEventListener('focus', () => { box.querySelector('input[name=Device][value=""]').checked = true })
  box.append(back('#/settings/device', t('set.device')), head(t('device.change'), t('device.change.text')), editor(app, 'settings/device',
    f => ({ Device: f.querySelector('input[name=Device]:checked').value || manual.value.trim() }),
    h('section.panel', h('div.checks', { role: 'radiogroup', 'aria-label': t('device.change') }, radio('virtuell', t('device.browser'), t('device.browser.text')), x.Serial.map(v => radio(v, deviceName(v), t('device.usb'))), radio('', t('device.other'), t('device.other.text'))), manual)))
}

export async function access(box, app) {
  const { Config: c } = await get('config')
  const err = h('p.err', { role: 'alert' }), local = /^(127\.|localhost|\[::1\])/.test(c.Listen)
  const out = button('out', t('logout'), () => busy(out, err, async () => { await post('logout'); location.hash = '#/'; location.reload() }))
  if (app.session.Demo) out.disabled = document.cookie === undefined
  box.append(up(), head(t('set.access'), t('set.access.text')), h('div.stack',
    panel('lock', t('password'), h('p', t('access.password')), h('div.btns', link('edit', t('password.change'), '#/settings/access/password'), out), err),
    panel('network', t('access.where'), h('p', local ? t('access.local') : t('access.lan')), h('details.more', h('summary', icon('right'), t('access.change')), h('p', t('access.how'), ' ', h('code', `"Listen": "${c.Listen}"`)))),
    panel('info', t('login.forgot'), h('p', t('login.reset')), h('p', h('code', app.session.Reset)))))
  for (const p of box.querySelectorAll('.panel .btns')) p.style.marginTop = '1rem'
}
export function password(box, app) {
  const err = h('p.err', { role: 'alert' }), save = h('button.btn.main', { type: 'submit' }, icon('check'), t('password.change'))
  const input = (name, auto) => h('input', { type: 'password', name, autocomplete: auto, required: true, maxlength: '200' })
  const [old, a, b] = [input('old', 'current-password'), input('new', 'new-password'), input('repeat', 'new-password')]
  box.append(back('#/settings/access', t('set.access')), head(t('password.change'), t('password.change.text')), h('form', { onsubmit: e => {
    e.preventDefault()
    if (a.value != b.value) { err.replaceChildren(t('password.differ')); b.focus(); return }
    busy(save, err, async () => { await post('password', { Old: old.value, New: a.value }); toast(t('password.changed')); app.go('settings/access') })
  } }, h('input', { type: 'text', name: 'username', autocomplete: 'username', value: 'pbs-display', hidden: true, readOnly: true }),
  field(t('password.old'), old), field(t('password.new'), a, t('password.help')), field(t('password.repeat'), b), err, h('div.savebar', save, link('', t('cancel'), '#/settings/access'))))
}
