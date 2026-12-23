import { t, lang, loadLanguage } from './i18n.js'
import { get, post, onApi } from './api.js'
import { h, icon, group, toast, confirm, note } from './ui.js'
import { gate } from './gate.js'
import overview from './overview.js'
import { pages, arrange } from './pages.js'
import { alarms, limits } from './alarms.js'
import * as settings from './settings.js'
import { device, install as wizard } from './device.js'
import * as webhooks from './webhooks.js'
import update from './update.js'

// Seiten der Oberfläche: Adresse nach # → Aufbau. Ein Aufbau bekommt (Bereich, App, Text nach ?) und darf {status, close} liefern.
const routes = {
  '': [overview, 'home'],
  pages: [pages, 'pages'], 'pages/edit': [arrange, 'pages'],
  alarms: [alarms, 'alarms'], 'alarms/edit': [limits, 'alarms'],
  settings: [settings.menu, 'settings'],
  'settings/display': [settings.display, 'settings'], 'settings/display/edit': [settings.displayEdit, 'settings'],
  'settings/watch': [settings.watch, 'settings'], 'settings/watch/edit': [settings.watchEdit, 'settings'],
  'settings/power': [settings.power, 'settings'], 'settings/power/edit': [settings.powerEdit, 'settings'],
  'settings/device': [device, 'settings'], 'settings/device/edit': [settings.deviceEdit, 'settings'], 'settings/device/install': [wizard, 'settings'],
  'settings/access': [settings.access, 'settings'], 'settings/access/password': [settings.password, 'settings'],
  'settings/server': [settings.server, 'settings'], 'settings/server/edit': [settings.serverEdit, 'settings'],
  'settings/webhooks': [webhooks.list, 'settings'], 'settings/webhooks/view': [webhooks.view, 'settings'], 'settings/webhooks/edit': [webhooks.edit, 'settings'],
  'settings/update': [update, 'settings'],
}

export const app = {
  session: null, status: null, dirty: false, welcome: false, view: null,
  go(to) { location.hash = '#/' + to },
  theme: () => document.documentElement.dataset.theme ?? 'auto',
  setTheme(v) {
    if (v == 'auto') { delete document.documentElement.dataset.theme; localStorage.removeItem('theme') } else { document.documentElement.dataset.theme = v; localStorage.setItem('theme', v) }
    drawPrefs()
  },
  async setLanguage(l) {
    if (l == lang) return
    if (app.dirty && !await leave()) return
    if (app.session.SignedIn) {
      if (app.status?.Alarms.some(a => a.Active) && !await confirm(t('language.title'), t('language.alarm'), t('language.go'))) return
      try { await post('config', { Language: l }) } catch (e) { return toast(t(`msg.${e.Code}`)) }
    }
    await loadLanguage(l)
    if (app.session.SignedIn) { shell(); await poll() } else start()
  },
  poll: () => poll(),
}

export const prefs = () => [
  group(t('theme'), [['light', t('theme.light'), 'sun'], ['dark', t('theme.dark'), 'moon'], ['auto', t('theme.auto'), 'auto']], app.theme(), app.setTheme, '.themes'),
  group(t('language'), [['de', 'DE'], ['en', 'EN']], lang, app.setLanguage, '.lang'),
]
const drawPrefs = () => document.querySelectorAll('.prefs').forEach(p => {
  const at = [...p.querySelectorAll('button')].indexOf(document.activeElement)
  p.replaceChildren(...prefs())
  if (at >= 0) p.querySelectorAll('button')[at].focus()
})

const root = document.getElementById('app')
let nav, main, banner, timer, skip = false, current = ''

function shell() {
  const item = (to, ico, text) => h('a', { href: '#/' + to, 'data-nav': to || 'home' }, icon(ico), h('span', text), h('span.count', { hidden: true }))
  nav = h('nav.nav', { 'aria-label': t('nav') }, item('', 'home', t('nav.home')), item('pages', 'pages', t('nav.pages')), item('alarms', 'bell', t('nav.alarms')), item('settings', 'gear', t('nav.settings')),
    h('a.fresh', { href: '#/settings/update', hidden: true }, icon('info'), h('span', t('badge.update'), h('span.v'))))
  const brand = () => h('a.brand', { href: '#/' }, h('img', { src: 'icon.svg', alt: '' }), h('span', app.session.Host, h('small', app.session.Demo ? t('brand.demo') : t('brand'))))
  banner = h('div', { hidden: true })
  main = h('main', { tabindex: '-1' })
  root.replaceChildren(h('div.shell', h('div.rail', brand(), nav, h('div.prefs', prefs()), h('a.version', { href: '#/settings/update', hidden: true })), h('div', h('div.topbar', brand(), h('div.prefs', prefs())), main)))
  current = null
  show()
}

async function leave() {
  if (!app.dirty) return true
  const ok = await confirm(t('unsaved.title'), t('unsaved.text'), t('unsaved.go'), true)
  if (ok) app.dirty = false
  return ok
}

async function show() {
  const path = location.hash.replace(/^#\/?/, '')
  if (skip) { skip = false; return }
  if (app.dirty && path != current) {
    skip = true
    history.replaceState(null, '', '#/' + current)
    skip = false
    if (!await leave()) return
    history.pushState(null, '', '#/' + path)
  }
  if (path != 'settings/device/install' && path != 'settings/watch/edit') app.welcome = false
  const [name, id] = path.split('?'), [build, area] = routes[name] ?? routes['']
  current = path
  app.view?.close?.()
  app.view = null
  main.className = area == 'settings' && !['settings/webhooks/edit', 'settings/webhooks/view'].includes(name) || path == 'alarms/edit' || path == 'pages/edit' ? 'narrow' : ''
  const box = h('div')
  main.replaceChildren(banner, box)
  nav.querySelectorAll('a').forEach(a => a.dataset.nav == area ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'))
  scrollTo(0, 0)
  try {
    const view = await build(box, app, id)
    if (current != path || !box.isConnected) { view?.close?.(); return }
    app.view = view ?? null
    if (app.status) app.view?.status?.(app.status)
  } catch (e) {
    if (!e.Code) throw e
    box.append(note('bad', h('p', t(`msg.${e.Code}`)), h('div.btns', h('button.btn', { onclick: () => show() }, icon('refresh'), t('retry')))))
  }
  document.title = `${main.querySelector('h1')?.textContent ?? ''} – ${app.session.Host}`
  main.focus({ preventScroll: true })
}

function badge(name, n, info) {
  const b = nav.querySelector(`[data-nav=${name}] .count`)
  b.hidden = !n
  b.textContent = n
  b.classList.toggle('calm', !!info)
}

async function poll() {
  clearTimeout(timer)
  if (!app.session?.SignedIn) return
  if (!document.hidden) {
    try {
      const s = app.status = await get('status', 6000)
      if (s.Language != lang && !app.dirty) { await loadLanguage(s.Language); shell() }
      badge('alarms', s.Alarms.length)
      badge('settings', Number(s.Firmware.Outdated), true)
      const own = root.querySelector('.version')
      own.hidden = !s.Version
      own.textContent = t('version.n', { version: s.Version })
      const fresh = nav.querySelector('.fresh')
      fresh.hidden = !s.Update
      fresh.title = s.Update ? t('update.new', { version: s.Update }) : ''
      fresh.querySelector('.v').textContent = s.Update ? ' ' + s.Update : ''
      app.view?.status?.(s)
    } catch (e) { if (!e.Code) throw e }
  }
  timer = setTimeout(poll, current == '' ? 3000 : 5000)
}
document.addEventListener('visibilitychange', () => { if (!document.hidden) poll() })
addEventListener('hashchange', () => { if (app.session?.SignedIn) show() })
addEventListener('beforeunload', e => { if (app.dirty) e.preventDefault() })

let online = true
onApi({
  connection(ok) {
    if (ok == online || !banner) { online = ok; return }
    online = ok
    document.body.classList.toggle('offline', !ok)
    banner.hidden = ok
    if (!ok) {
      const at = app.status?.Updated
      banner.replaceChildren(note('bad', h('p', at ? t('offline.since', { time: new Date(at).toLocaleTimeString(lang) }) : t('msg.offline'))))
      banner.style.marginBottom = '1rem'
    }
    app.view?.connection?.(ok)
  },
  signedOut() {
    if (!app.session?.SignedIn) return
    app.session.SignedIn = false
    app.dirty = false
    app.expired = true
    start()
  },
})

export async function start() {
  clearTimeout(timer)
  app.view?.close?.()
  app.view = null
  let s
  try { s = await get('session') } catch {
    await loadLanguage(navigator.language?.startsWith('de') ? 'de' : 'en').catch(() => {})
    root.replaceChildren(h('div.gate', note('bad', h('p', t('msg.offline')))))
    setTimeout(start, 3000)
    return
  }
  const first = !app.session
  app.session = s
  if (first) await loadLanguage(s.Setup ? (navigator.language?.startsWith('de') ? 'de' : 'en') : s.Language)
  if (!s.SignedIn) { banner = null; gate(root, app, start); return }
  app.expired = false
  if (s.Language != lang) await loadLanguage(s.Language)
  shell()
  poll()
}
start()
