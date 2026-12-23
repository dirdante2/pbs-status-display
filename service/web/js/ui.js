import { t, message } from './i18n.js'

// h('p.muted', {id: 'x', onclick: f}, 'Text', knoten …)
export function h(spec, props, ...kids) {
  const [tag, ...cls] = spec.split('.')
  const e = document.createElement(tag || 'div')
  if (cls.length) e.className = cls.join(' ')
  if (props && (typeof props != 'object' || props instanceof Node || Array.isArray(props))) { kids.unshift(props); props = null }
  for (const [k, v] of Object.entries(props ?? {})) {
    if (v == null || v === false && !k.startsWith('aria-')) continue
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v)
    else if (k in e && !k.startsWith('aria-') && typeof v != 'string') e[k] = v
    else e.setAttribute(k, v)
  }
  e.append(...kids.flat(9).filter(x => x != null && x !== false && x !== ''))
  return e
}

const paths = {
  home: 'M4 11l8-7 8 7v9H4zM10 20v-6h4v6', pages: 'M3 6h18v12H3zM7 10h6M7 14h9', bell: 'M6 16V11a6 6 0 0112 0v5l2 2H4zM10 21h4',
  gear: 'M4 7h9M17 7h3M4 17h3M11 17h9M15 4.5v5M9 14.5v5', check: 'M5 12.5l4.5 4.5L19 7.5', warn: 'M12 4l9 16H3zM12 10v4M12 17v.1', x: 'M6 6l12 12M18 6L6 18',
  sun: 'M12 8a4 4 0 100 8 4 4 0 000-8M12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M5 19l1.4-1.4M17.6 6.4L19 5', moon: 'M20 14A8 8 0 1110 4a6.5 6.5 0 0010 10z',
  auto: 'M12 3a9 9 0 100 18 9 9 0 000-18M12 3v18M12 8h5M12 12h8.8M12 16h6', info: 'M12 3a9 9 0 100 18 9 9 0 000-18M12 11v5M12 7.6v.1', edit: 'M4 20l1-4L16 5l3 3L8 19zM14 7l3 3',
  server: 'M4 4h16v7H4zM4 13h16v7H4zM8 7.5h.1M8 16.5h.1', storage: 'M4 6c0-3 16-3 16 0v12c0 3-16 3-16 0zM4 6c0 3 16 3 16 0M4 12c0 3 16 3 16 0', backups: 'M4 12a8 8 0 108-8 8.5 8.5 0 00-6 2.7L4 8M4 4v4h4M12 8v4l3 2',
  disks: 'M4 5h16v14H4zM12 8a4 4 0 100 8 4 4 0 000-8M12 12h.1', network: 'M9 3h6v5H9zM3 16h6v5H3zM15 16h6v5h-6zM12 8v4M6 16v-4h12v4', display: 'M2 7h20v10H2zM5 10h8v4H5zM18 12h.1',
  power: 'M9 3v5M15 3v5M6 8h12v4a6 6 0 01-12 0zM12 18v3', lock: 'M5 11h14v9H5zM8 11V8a4 4 0 018 0v3', update: 'M12 4v11M7 10.5l5 5 5-5M4 20h16', eye: 'M2 12c5-8 15-8 20 0-5 8-15 8-20 0zM12 9.5a2.5 2.5 0 100 5 2.5 2.5 0 000-5',
  left: 'M15 5l-7 7 7 7', right: 'M9 5l7 7-7 7', up: 'M6 14l6-6 6 6', down: 'M6 10l6 6 6-6', grip: 'M9 6h.1M15 6h.1M9 12h.1M15 12h.1M9 18h.1M15 18h.1', refresh: 'M20 12a8 8 0 11-2.5-5.8M20 3v5h-5',
  copy: 'M9 9h11v11H9zM5 15H4V4h11v1',
  off: 'M3 3l18 18M10.6 5.2C15.500 4.500 19.500 7.500 22 12c-.7 1.200-1.500 2.300-2.500 3.200M6 7.500C4.400 8.600 3 10.200 2 12c3 5.400 8.500 7.300 13.300 5.600', out: 'M10 4H4v16h6M14 8l4 4-4 4M8 12h10', copy: 'M8 8h12v12H8zM4 16V4h12', sound: 'M4 9h4l5-4v14l-5-4H4zM16.500 9a4 4 0 010 6', link: 'M14 4h6v6M20 4l-9 9M18 14v6H4V6h6',
}
export function icon(name) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg'), p = document.createElementNS(s.namespaceURI, 'path')
  s.setAttribute('viewBox', '0 0 24 24'); s.setAttribute('class', 'i'); s.setAttribute('aria-hidden', 'true')
  if (name == 'grip') s.style.strokeWidth = 3
  p.setAttribute('d', paths[name]); s.append(p)
  return s
}
export const button = (ico, text, onclick, cls = '') => h('button.btn' + cls, { type: 'button', onclick }, ico && icon(ico), h('span', text))
export const link = (ico, text, href, cls = '') => h('a.btn' + cls, { href }, ico && icon(ico), h('span', text))
export const back = (href, text) => h('a.back', { href }, icon('left'), text)
export const head = (title, sub, ...actions) => h('div.head', h('div', h('h1', title), sub && h('p.muted', sub)), actions.length > 0 && h('div.btns', actions))
export const note = (kind, ...kids) => h('div.note.' + kind, { role: kind == 'bad' ? 'alert' : null }, icon(kind == 'good' ? 'check' : kind == 'info' ? 'info' : 'warn'), h('div', kids))
export const panel = (ico, title, ...kids) => h('section.panel', title && h('h2', ico && icon(ico), title), kids)
export const pairs = (list, cls = '') => h('dl.pairs' + cls, list.filter(Boolean).map(([k, v]) => [h('dt', k), h('dd', v)]))
export const details = (label, ...kids) => h('details.more', h('summary', icon('right'), label), kids)

export function group(label, options, current, pick, cls = '') {
  const g = h('div.group' + cls, { role: 'group', 'aria-label': label })
  for (const [value, text, ico] of options)
    g.append(h('button', { type: 'button', title: text, 'aria-pressed': String(value == current), onclick: () => pick(value) }, ico && icon(ico), h('span', text)))
  return g
}

let toastTimer
export function toast(text) {
  const box = document.getElementById('toast')
  box.replaceChildren(h('div', text))
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => box.replaceChildren(), 4000)
}

// Rückfrage; liefert true bei Bestätigung
export function confirm(title, text, yes, danger) {
  return new Promise(done => {
    const d = h('dialog', { 'aria-labelledby': 'ask' }, h('h2', { id: 'ask' }, title), [text].flat().map(x => h('p', x)),
      h('div.btns', button('', t('cancel'), () => d.close()), button('', yes, () => d.close('yes'), danger ? '.alert' : '.main')))
    d.addEventListener('close', () => { d.remove(); done(d.returnValue == 'yes') })
    document.body.append(d)
    d.showModal()
  })
}

// Knopf sperren, solange die Aktion läuft; Fehler erscheinen als Text in out (oder kurz eingeblendet)
export async function busy(btn, out, action) {
  btn.disabled = true
  out?.replaceChildren()
  try { return await action() } catch (e) {
    if (!e.Code) throw e
    if (out) out.replaceChildren(message(e)); else toast(message(e))
  } finally { btn.disabled = false }
}

let helpId = 0
// Feld mit Beschriftung und Erklärung hinter dem Info-Knopf
export function field(label, input, help, extra) {
  const id = `f${++helpId}`
  const target = input.matches('input,select,textarea') ? input : input.querySelector('input,select')
  target.id = id
  const text = help && h('p.help', { id: id + 'h', hidden: true }, help)
  const info = help && h('button.why', { type: 'button', 'aria-expanded': 'false', 'aria-controls': id + 'h', 'aria-label': t('explain', { name: label }), title: t('explain', { name: label }),
    onclick: () => { text.hidden = !text.hidden; info.setAttribute('aria-expanded', String(!text.hidden)) } }, icon('info'))
  if (help) target.setAttribute('aria-describedby', id + 'h')
  return h('div.field', h('div.label', h('label', { for: id }, label), info), input, text, extra)
}
// Gleiche Erklärung für eine Gruppe ohne einzelnes Feld
export function explained(title, help) {
  const text = h('p.help', { hidden: true }, help)
  const info = h('button.why', { type: 'button', 'aria-expanded': 'false', 'aria-label': t('explain', { name: title }), title: t('explain', { name: title }),
    onclick: () => { text.hidden = !text.hidden; info.setAttribute('aria-expanded', String(!text.hidden)) } }, icon('info'))
  return [h('h2', title, info), text]
}
export const number = (name, value, min, max, unit) => h('div.unit', h('input', { type: 'number', name, value: String(value), min: String(min), max: String(max), required: true, inputmode: 'numeric' }), h('span.muted', unit))
export function choose(name, options, current) {
  const s = h('select', { name }, options.map(([v, text]) => h('option', { value: String(v) }, text)))
  s.value = String(current)
  return s
}
// Text für Vorleseprogramme ansagen
export function announce(text) { document.getElementById('say').textContent = text }
// Inhalt nur austauschen, wenn er sich geändert hat: Fokus und aufgeklappte Bereiche bleiben erhalten
export function refresh(box, key, build) {
  const k = JSON.stringify(key)
  if (box.dataset.key == k) return
  const open = [...box.querySelectorAll('details')].map(d => d.open)
  const spots = () => [...box.querySelectorAll('summary,button,a,input')], at = spots().indexOf(document.activeElement)
  box.dataset.key = k
  box.replaceChildren(...[build()].flat(9).filter(Boolean))
  box.querySelectorAll('details').forEach((d, i) => { if (open[i]) d.open = true })
  if (at >= 0) spots()[at]?.focus({ preventScroll: true })
}
