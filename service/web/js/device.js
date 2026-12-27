// Display-Gerät: Zustand, Einrichtung in Schritten, Firmware aufspielen
import { t, message } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, back, panel, pairs, note, details, refresh, busy, confirm, announce, toast } from './ui.js'
import { device as name } from './names.js'

const good = ['connected', 'virtual', 'checking']

let said
function jobBox(d) {
  const j = d.Job
  if (!j.Action) return null
  const title = j.Action == 'test' ? t('job.test') : t('job.firmware')
  const now = j.Running ? t(`step.${j.Step}`) : j.Error ? '' : j.Action == 'test' ? t('job.test.done') : t('job.firmware.done')
  if (now != said) { if (said != null) announce(now); said = now }
  if (j.Running) return note('info', h('strong', title), h('progress', { max: '100', value: String(j.Percent), 'aria-label': title }), h('p', t(`step.${j.Step}`)), h('p.small', t('job.keep')))
  if (j.Error) return note('bad', h('strong', t('job.failed', { name: title })), h('p', message(j.Error)))
  return note('good', h('p', j.Action == 'test' ? t('job.test.done') : t('job.firmware.done')))
}
function poller(load) {
  let timer, closed = false
  const run = async () => {
    let fast = false
    if (!document.hidden) try { fast = await load() } catch (e) { if (!e.Code) throw e }
    if (!closed) timer = setTimeout(run, fast ? 500 : 2000)
  }
  return { start: run, close() { closed = true; clearTimeout(timer) } }
}
const flash = async (dev, action, keep = false) => { await post('device', { Device: dev, Action: action, Keep: keep }) }

// Firmware-Stand eines angeschlossenen Displays, auch für die Update-Seite
export const firmwareText = (x, bundled) => x.State != 'ready' ? t(`found.${x.State}`) : !x.Version ? t('na') : x.Outdated ? t('firmware.old', { a: x.Version, b: bundled }) : t('firmware.current', { version: x.Version })

function found(d, load) {
  const err = h('p.err', { role: 'alert' })
  const row = x => {
    const blink = button('sun', t('found.blink'), () => busy(blink, err, async () => { await flash(x.Path, 'blink'); toast(t('found.blinks')) }))
    const go = x.Outdated && !x.Active && button('update', t('firmware.go'), async () => { if (await confirm(t('firmware.go'), t('found.ask'), t('firmware.go'))) busy(go, err, async () => { await flash(x.Path, 'firmware', true); await load() }) })
    blink.disabled = !x.Blink || d.Job.Running
    if (go) go.disabled = d.Job.Running
    return h('li', h('div', h('strong', name(x.Path)), h('p.small.muted', t('device.firmware'), ' ', firmwareText(x, d.Firmware.Bundled)), x.State == 'ready' && !x.Blink && h('p.small.muted', t('found.old'))),
      x.Active && h('span.chip.ok', t('found.active')), h('div.btns', blink, go))
  }
  return panel('display', t('found'), h('ul.rows', d.Displays.map(row)), d.Displays.length > 1 && h('p.small.muted', t('found.one')), err)
}

export async function device(box) {
  const info = h('div.stack')
  box.append(back('#/settings', t('nav.settings')), head(t('set.device'), t('set.device.text')), info)
  const load = async () => {
    const d = await get('device'), virtual = d.Current == 'virtuell', fw = d.Firmware, usable = d.Devices.includes(d.Current)
    refresh(info, [d.Job, d.USB, d.Current, fw, d.Devices, d.Displays, d.Panel && [d.Panel.Display, d.Panel.Buzzer, d.Panel.Blink]], () => {
      const go = button('update', t('firmware.go'), async () => { if (await confirm(t('firmware.go'), t('firmware.ask'), t('firmware.go'))) busy(go, null, async () => { await flash(d.Current, 'firmware'); await load() }) }, '.main')
      go.disabled = d.Job.Running
      return [jobBox(d),
        fw.Outdated && usable && !d.Job.Running && note('info', h('p', t('firmware.outdated', { version: fw.Bundled })), h('div', go)),
        fw.Outdated && !virtual && !usable && !d.Job.Running && note('info', h('p', t('firmware.manual', { version: fw.Bundled }))),
        !virtual && !good.includes(d.USB.Code) && !d.Job.Running && note('warn', h('p', message(d.USB))),
        panel('display', virtual ? t('device.browser') : name(d.Current), pairs([
          [t('device.state'), message(d.USB)],
          !virtual && [t('device.firmware'), fw.Installed ? fw.Outdated ? t('firmware.old', { a: fw.Installed, b: fw.Bundled }) : t('firmware.current', { version: fw.Installed }) : t('na')],
          d.Panel && [t('device.oled'), d.Panel.Display ? t('on') : t('display.off')], d.Panel && [t('device.led'), d.Panel.Blink ? t('light.blinks') : t('off')], d.Panel && [t('device.buzzer'), d.Panel.Buzzer ? t('on') : t('off')]]),
        !virtual && details(t('technical'), h('p', h('code', d.Current)))),
        d.Displays.length > 0 && found(d, load),
        h('div.btns', link('display', virtual ? t('device.setup') : t('device.again'), '#/settings/device/install'), link('edit', t('device.change'), '#/settings/device/edit'))]
    })
    return d.Job.Running
  }
  const p = poller(load)
  await p.start()
  return p
}

export async function install(box, app) {
  const connect = h('div'), test = h('div'), firm = h('div'), out = h('div'), done = h('div.btns')
  let picked = ''
  const rows = Array.from({ length: 8 }, (_, i) => h('tr', h('td', String(i + 1)), h('td', t(`test.${i + 1}`)), h('td', t(`test.${i + 1}.led`))))
  const start = (action, text, ico) => { const b = button(ico, text, () => busy(b, null, async () => { await flash(picked, action); await load(); out.scrollIntoView({ block: 'center', behavior: 'smooth' }) })); return b }
  const testBtn = start('test', t('job.test'), 'eye'), firmBtn = start('firmware', t('job.firmware'), 'update')
  firmBtn.classList.add('main')
  test.append(h('p', t('wizard.test')), h('div', testBtn), details(t('test.what'), h('table', h('thead', h('tr', h('th', t('test.page')), h('th', t('test.screen')), h('th', t('test.light')))), h('tbody', rows))))
  firm.append(h('p', t('wizard.firmware')), h('div', firmBtn))
  box.append(app.welcome ? '' : back('#/settings/device', t('set.device')), head(app.welcome ? t('welcome.device') : t('device.setup'), app.welcome ? t('welcome.device.text') : t('wizard.text')),
    h('div.stack', out, h('ol.steps.panel', h('li', h('div', h('h2', t('wizard.1')), connect)), h('li', h('div', h('h2', t('wizard.2')), test)), h('li', h('div', h('h2', t('wizard.3')), firm))), done))
  done.append(app.welcome ? link('right', t('welcome.next'), '#/settings/watch/edit', '.main') : link('check', t('done'), '#/settings/device'))
  async function load() {
    const d = await get('device'), run = d.Job.Running
    if (!d.Devices.includes(picked)) picked = d.Devices.includes(d.Current) ? d.Current : d.Devices.length == 1 ? d.Devices[0] : ''
    refresh(connect, [d.Devices, d.Boot, d.Current], () => [
      d.Devices.length ? h('div.checks', { role: 'radiogroup', 'aria-label': t('wizard.1') }, d.Devices.map(v => h('label', h('input', { type: 'radio', name: 'dev', checked: v == picked, onchange: () => { picked = v; load() } }), name(v))))
        : note(d.Boot ? 'info' : 'warn', h('p', d.Boot ? t('wizard.boot') : t('wizard.none'))),
      details(t('wizard.new'), h('ol.notes', h('li', t('wizard.new.1')), h('li', t('wizard.new.2'), ' ', h('a', { href: 'https://micropython.org/download/RPI_PICO/', target: '_blank', rel: 'noopener' }, 'micropython.org')), h('li', t('wizard.new.3'))))])
    testBtn.disabled = firmBtn.disabled = run || !picked
    refresh(out, d.Job, () => jobBox(d))
    return run
  }
  const p = poller(load)
  await p.start()
  return p
}
