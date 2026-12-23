import { t, lang, date, message } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, back, panel, pairs, details, field, explained, choose, busy, toast, confirm, refresh, note } from './ui.js'
import { form, webUrl } from './settings.js'

// Vorlagen zum Einsetzen; Zeilen und Felder ohne Wert entfallen beim Senden
const pretty = o => JSON.stringify(o, null, 2)
const templates = () => ({
  short: '{{server_name}}\n{{message}}',
  full: t('hook.tpl.full.body'),
  json: pretty(Object.fromEntries(['title', 'message', 'urgency', 'type', 'time', 'alarm', 'target'].map(k => [k, `{{${k}}}`]))),
  chat: pretty({ text: '{{server_name}}\n{{message}}' })
})
const state = w => !w.On ? h('span.chip', t('hook.off')) : w.Error ? h('span.chip.bad', t('hook.failing')) : h('span.chip.ok', t('hook.on'))
const host = url => { try { return new URL(url).host } catch { return url } }
const names = (all, chosen, kind) => { const l = all.filter(x => (chosen ?? []).includes(x)); return l.length ? h('ul', l.map(x => h('li', t(`hook.${kind}.${x}`)))) : h('p.muted', t('none')) }
// Fertige Nachrichten zum Stand w, je gewähltem Ereignis eine; JSON lesbar eingerückt
async function samples(w) {
  const list = await post('webhooks/preview', w)
  const nice = b => { try { return JSON.stringify(JSON.parse(b), null, 2) } catch { return b } }
  return list.length ? list.map(x => [h('h3', t(`hook.event.${x.Event}`)), h('pre', nice(x.Body))]).flat() : [h('p.muted', t('hook.preview.none'))]
}
// 1 = Montag; der 1.1.2024 war einer
const weekday = (n, style = 'long') => new Date(2024, 0, n).toLocaleDateString(lang, { weekday: style })
const planText = p => t(p.Kind == 'week' ? 'hook.plan.week.at' : 'hook.plan.month.at', { days: p.Days.map(d => p.Kind == 'week' ? weekday(d) : lang == 'de' ? `${d}.` : String(d)).join(', '), time: p.Time })
const gone = box => box.append(back('#/settings/webhooks', t('set.webhooks')), note('warn', h('p', t('msg.webhook_gone'))))

export async function list(box) {
  const { Webhooks: all, Max: max } = await get('webhooks')
  box.append(back('#/settings', t('nav.settings')), head(t('set.webhooks'), t('set.webhooks.text'), all.length < max && link('edit', t('hook.add'), '#/settings/webhooks/edit', '.main')),
    all.length ? h('ul.menu.panel', all.map(w => h('li', h('a', { href: `#/settings/webhooks/view?${w.ID}` }, icon('link'), h('div', h('h2', w.Name), h('p', host(w.URL))), state(w), icon('right'))))) : panel('link', '', h('p', t('hook.none'))),
    all.length >= max ? h('p.muted.small', t('hook.full', { max })) : '')
}

export async function view(box, app, id) {
  const load = async () => { const r = await get('webhooks'); return { all: r, w: r.Webhooks.find(x => x.ID == id) } }
  const { all, w } = await load()
  if (!w) return gone(box)
  const now = h('div'), err = h('p.err', { role: 'alert' })
  const test = button('out', t('hook.send'), () => busy(test, err, async () => {
    try { await post('webhooks/test', { ID: id }); toast(t('hook.sent')) } finally { const r = await load(); if (r.w) draw(r.w) }
  }))
  // Die Kopie ist ausgeschaltet und öffnet sich gleich zum Bearbeiten
  const copy = all.Webhooks.length < all.Max && button('copy', t('hook.copy'), () => busy(copy, err, async () => { const r = await post('webhooks/copy', { ID: id }); toast(t('hook.copied')); app.go(`settings/webhooks/edit?${r.ID}`) }))
  const draw = x => refresh(now, [x.On, x.LastOK, x.Error, x.Waiting, x.Dropped], () => [h('p', state(x)), pairs([
    [t('hook.last'), x.LastOK ? date(x.LastOK * 1000) : t('hook.never')],
    x.Error && [t('hook.error'), `${message(x.Error)} ${x.LastTry ? date(x.LastTry * 1000) : ''}`],
    x.Waiting > 0 && [t('hook.waiting'), String(x.Waiting)], x.Dropped > 0 && [t('hook.dropped'), String(x.Dropped)]])])
  draw(w)
  const example = h('div.stack')
  const { ID, Name, On, URL, Events, Data, Text, Schedule } = w
  samples({ ID, Name, On, URL, Events, Data, Text, Schedule }).then(x => example.replaceChildren(...x), e => { if (!e.Code) throw e; example.replaceChildren(message(e)) })
  box.append(back('#/settings/webhooks', t('set.webhooks')), head(w.Name, '', copy, link('edit', t('edit'), `#/settings/webhooks/edit?${id}`, '.main')), h('div.compose.hook', h('div.stack.pick',
      panel('update', t('hook.state'), now, h('div.btns', test), err),
      panel('link', t('hook.target'), pairs([[t('hook.url'), w.URL], [t('hook.token'), w.HasToken ? t('hook.token.set') : t('hook.token.unset')], [t('hook.secret'), w.HasSecret ? t('hook.token.set') : t('hook.token.unset')]])),
      panel('bell', t('hook.events'), names(all.Events, w.Events, 'event'), w.Schedule && pairs([[t('hook.plan'), planText(w.Schedule)], w.Next > 0 && [t('hook.plan.next'), date(w.Next * 1000)]])),
      panel('server', t('hook.data'), names(all.Data, w.Data, 'data'))),
    h('div.stack.write', panel('pages', t('hook.message'), h('pre', w.Text)),
      h('section.panel.example', h('h2', icon('eye'), t('hook.preview')), h('p.muted.small', t('hook.preview.text')), example))))
  return { status: () => load().then(r => r.w && draw(r.w)).catch(e => { if (!e.Code) throw e }) }
}

export async function edit(box, app, id) {
  const [all, places] = await Promise.all([get('webhooks'), get('webhooks/fields')])
  const old = all.Webhooks.find(x => x.ID == id)
  if (id && !old) return gone(box)
  const w = old ?? { ID: '', Name: '', On: true, URL: '', Events: ['alarm', 'resolved'], Data: ['server_name', 'server_address', 'display_url'], Text: templates().json }
  const input = (name, value, more) => h('input', { type: 'text', name, value, autocomplete: 'off', spellcheck: false, ...more })
  const checks = (kind, key, options) => h('section.panel', { role: 'group', 'aria-label': t(kind == 'event' ? 'hook.events' : 'hook.data') }, explained(t(kind == 'event' ? 'hook.events' : 'hook.data'), t(kind == 'event' ? 'hook.events.help' : 'hook.data.help')),
    h('div.checks', options.map(v => h('label', h('input', { type: 'checkbox', name: key, value: v, checked: (w[key] ?? []).includes(v) }), h('span', t(`hook.${kind}.${v}`))))))
  const text = h('textarea', { name: 'Text', rows: '9', spellcheck: false, maxlength: '10000' })
  text.value = w.Text
  const tpl = templates()
  const template = kind => h('li', h('button.btn', { type: 'button', name: 'tpl', value: kind, onclick: async () => {
    const own = text.value.trim() && !Object.values(tpl).includes(text.value.trim())
    if (own && !await confirm(t('hook.tpl.title'), t('hook.tpl.text'), t('hook.tpl.ok'))) return
    text.value = tpl[kind]
    text.dispatchEvent(new Event('input', { bubbles: true }))
  } }, t(`hook.tpl.${kind}`)))
  const picks = h('ul.tpls', Object.keys(tpl).map(template))
  const hidden = (name, set) => h('input', { type: 'password', name, autocomplete: 'new-password', placeholder: set ? t('hook.token.keep') : '' })
  const token = hidden('Token', old?.HasToken), secret = hidden('Secret', old?.HasSecret)
  const drop = (name, text) => h('div.checks', h('label', h('input', { type: 'checkbox', name }), h('span', text)))
  const p = w.Schedule ?? { Kind: 'week', Days: [1], Time: '09:00' }
  const days = (kind, n, label) => h('div.days.' + kind, { role: 'group', 'aria-label': t(`hook.plan.${kind}`) }, Array.from({ length: n }, (_, i) => h('label', h('input', { type: 'checkbox', name: kind, value: String(i + 1), checked: p.Kind == kind && p.Days.includes(i + 1) }), h('span', label(i + 1)))))
  const rhythm = choose('Kind', [['week', t('hook.plan.week')], ['month', t('hook.plan.month')]], p.Kind)
  const week = days('week', 7, d => weekday(d, 'short')), month = days('month', 31, String)
  const plan = h('section.panel.fields', h('h2', t('hook.plan')), field(t('hook.plan.rhythm'), rhythm), week, month, h('p.muted.small', t('hook.plan.short')),
    field(t('hook.plan.time'), h('input', { type: 'time', name: 'Time', value: p.Time }), t('hook.plan.time.help')))
  const out = h('div.stack')

  const insert = key => {
    text.setRangeText(`{{${key}}}`, text.selectionStart, text.selectionEnd, 'end')
    text.focus()
    text.dispatchEvent(new Event('input', { bubbles: true }))
  }
  const groups = [...new Set(places.map(p => p.Group))]
  const place = p => h('li', h('button.place', { type: 'button', onclick: () => insert(p.Key) }, h('code', `{{${p.Key}}}`)), h('span.small', p.Label), h('span.small.muted', p.Value == null ? t('na') : `${p.Value} ${p.Unit ?? ''}`))
  const picker = h('section.panel', h('h2', t('hook.places')), h('p.muted.small', t('hook.places.text')), groups.map(g => details(t(`hook.data.${g}`),
    h('ul.places', places.filter(p => p.Group == g).map(place), g == 'message' && place({ Key: 'details', Label: t('hook.data.details'), Value: '' })))))

  const planned = () => f.querySelector('input[name=Events][value=schedule]').checked
  const collect = f => {
    const picked = key => [...f.querySelectorAll(`input[name=${key}]:checked`)].map(i => i.value)
    return { ID: w.ID, Name: f.elements.Name.value.trim(), On: f.elements.On.checked, URL: webUrl(f.elements.URL.value), Token: token.value, DropToken: Boolean(f.elements.DropToken?.checked), Secret: secret.value, DropSecret: Boolean(f.elements.DropSecret?.checked),
      Events: picked('Events'), Data: picked('Data'), Text: text.value.trim(),
      Schedule: planned() ? { Kind: rhythm.value, Days: picked(rhythm.value).map(Number), Time: f.elements.Time.value } : null }
  }
  let timer, run = 0
  const preview = async () => {
    const me = ++run
    let s
    try { s = await samples(collect(f)) } catch (e) { if (!e.Code) throw e; s = [h('p.err', message(e))] }
    if (me == run) out.replaceChildren(...s)
  }
  const show = () => {
    for (const b of picks.querySelectorAll('button')) b.setAttribute('aria-pressed', String(tpl[b.value] == text.value.trim()))
    plan.hidden = !planned(); week.hidden = rhythm.value != 'week'; month.hidden = week.nextElementSibling.nextElementSibling.hidden = rhythm.value != 'month'
  }
  const remove = old && button('x', t('hook.delete'), async () => {
    if (!await confirm(t('hook.delete.title'), t('hook.delete.text', { name: old.Name }), t('hook.delete'), true)) return
    busy(remove, null, async () => { await post('webhooks/delete', { ID: id }); app.dirty = false; toast(t('hook.deleted')); app.go('settings/webhooks') })
  })
  const f = form(app, async f => `settings/webhooks/view?${(await post('webhooks', collect(f))).ID}`, id ? `settings/webhooks/view?${id}` : 'settings/webhooks',
    h('div.compose', h('div.stack.pick', h('section.panel.fields', field(t('hook.name'), input('Name', w.Name, { required: true, maxlength: '60' })), h('div.checks', h('label', h('input', { type: 'checkbox', name: 'On', checked: w.On }), h('span', t('hook.on')))),
      field(t('hook.url'), input('URL', w.URL, { required: true, inputmode: 'url', autocapitalize: 'off', placeholder: 'https://example.org/webhook' }), t('hook.url.help')),
      field(t('hook.token'), token, t('hook.token.help')), old?.HasToken && drop('DropToken', t('hook.token.drop')),
      field(t('hook.secret'), secret, t('hook.secret.help')), old?.HasSecret && drop('DropSecret', t('hook.secret.drop'))),
      h('section.panel', h('h2', t('hook.tpl')), picks), picker, checks('event', 'Events', all.Events), plan, checks('data', 'Data', all.Data)),
    h('div.stack.write', h('section.panel.fields', field(t('hook.message'), text, t('hook.message.help'))),
      h('section.panel.example', h('h2', t('hook.preview')), h('p.muted.small', t('hook.preview.text')), out))))
  if (remove) f.querySelector('.savebar').before(h('div.btns', remove))
  f.addEventListener('input', () => { show(); clearTimeout(timer); timer = setTimeout(preview, 400) })
  show()
  box.append(back(id ? `#/settings/webhooks/view?${id}` : '#/settings/webhooks', id ? old.Name : t('set.webhooks')), head(t(id ? 'hook.edit' : 'hook.add')), f)
  preview()
  return { close: () => clearTimeout(timer) }
}
