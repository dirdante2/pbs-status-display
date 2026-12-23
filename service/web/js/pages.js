import { t } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, note, confirm, busy, toast, back } from './ui.js'
import { canvas, draw, pageLines } from './display.js'
import { sortable } from './sort.js'
import * as names from './names.js'

export async function pages(box) {
  const d = await get('pages')
  const shown = d.Pages.filter(p => !p.Hidden), grids = [], frames = {}
  const shot = (p, pos, more, off, id) => {
    const c = canvas(`${names.page(p.ID)}: ${p.Lines.filter(Boolean).join(', ')}`)
    draw(c, pageLines(p, pos, more))
    return frames[id] = h('li' + (off ? '.off' : ''), c, h('div.cap', h('span', names.page(p.ID)), off && h('span.chip', icon('off'), t('hidden'))))
  }
  d.Pages.forEach(p => {
    const at = shown.indexOf(p), subs = (p.Sub ?? []).filter(s => !p.Hidden && !s.Hidden)
    const main = shot(p, at < 0 ? '' : `${at + 1}/${shown.length}`, subs.length > 0, p.Hidden, `${at}/-1`)
    const under = (p.Sub ?? []).map(s => { const j = subs.indexOf(s); return shot(s, j < 0 ? '' : `${at + 1}>${j + 1}/${subs.length}`, false, j < 0, j < 0 ? s.ID : `${at}/${j}`) })
    grids.push(h('section.panel.menupage', h('ul.main', main), under.length > 0 && h('div.subs', h('h3', t('pages.under'), h('span.small.muted', t('pages.hold'))), h('ul.previews', under))))
  })
  box.append(head(t('nav.pages'), t('pages.text'), link('edit', t('pages.edit'), '#/pages/edit', '.main')), h('div.stack', !d.Ready && note('info', h('p', t('pages.wait'))), grids))
  return {
    status(s) {
      const p = s.Panel, now = p?.Display && p.Page >= 0 ? frames[`${p.Page}/${p.Sub}`] : null
      for (const f of Object.values(frames)) f.classList.toggle('now', f == now)
    },
  }
}

export async function arrange(box, app) {
  const d = await get('pages')
  const say = h('p.sr', { 'aria-live': 'polite' }), err = h('p.err', { role: 'alert' })
  const shots = new Map() // Zeile → Vorschau
  const touch = () => { app.dirty = true; number() }
  const visible = l => l.hasAttribute('data-fixed') || l.querySelector(':scope>.item .switch').getAttribute('aria-checked') == 'true'
  // Vorschau zeichnen, die Seitenzahl folgt der neuen Reihenfolge
  function number() {
    const rows = [...list.children], on = rows.filter(visible)
    for (const li of rows) {
      const at = on.indexOf(li) + 1, subs = [...li.querySelectorAll('ol>li')], shown = at ? subs.filter(visible) : []
      draw(shots.get(li).c, pageLines(shots.get(li).p, at ? `${at}/${on.length}` : '', shown.length > 0))
      for (const s of subs) {
        const j = shown.indexOf(s) + 1
        draw(shots.get(s).c, pageLines(shots.get(s).p, j ? `${at}>${j}/${shown.length}` : '', false))
      }
    }
  }

  function moved(li) {
    touch()
    const all = [...li.parentElement.children]
    say.textContent = t('sort.moved', { name: li.dataset.name, n: all.indexOf(li) + 1, m: all.length })
    ends(li.parentElement)
  }
  function ends(list) {
    const own = [...list.children].filter(e => !e.hasAttribute('data-fixed'))
    own.forEach((li, i) => {
      li.querySelector(':scope>.item .up').disabled = i == 0
      li.querySelector(':scope>.item .down').disabled = i == own.length - 1
    })
  }
  function step(li, by, focus) {
    const to = by < 0 ? li.previousElementSibling : li.nextElementSibling
    if (!to || to.hasAttribute('data-fixed')) return
    to[by < 0 ? 'before' : 'after'](li)
    moved(li)
    ;(focus.disabled ? li.querySelector('.grip') : focus).focus()
    li.scrollIntoView({ block: 'nearest' })
  }
  function item(p) {
    const name = names.page(p.ID), subs = (p.Sub ?? []).filter(s => !s.Fixed)
    const c = canvas(`${name}: ${p.Lines.filter(Boolean).join(', ')}`)
    if (p.Fixed) {
      const li = h('li', { 'data-fixed': '' }, h('div.item', h('span.iconbtn', icon('lock')), c, h('div.name', name, h('p.small.muted', t('pages.first')))))
      shots.set(li, { c, p })
      return li
    }
    const li = h('li', { 'data-id': p.ID, 'data-name': name })
    shots.set(li, { c, p })
    const grip = h('button.iconbtn.grip', { type: 'button', 'aria-label': t('sort.grip', { name }), title: t('sort.title'),
      onkeydown: e => { const by = { ArrowUp: -1, ArrowDown: 1 }[e.key]; if (by) { e.preventDefault(); step(li, by, grip) } } }, icon('grip'))
    const arrow = (cls, by, label) => { const b = h('button.iconbtn.' + cls, { type: 'button', 'aria-label': label, title: label, onclick: () => step(li, by, b) }, icon(cls)); return b }
    const sw = h('button.switch', { type: 'button', role: 'switch', 'aria-checked': String(!p.Hidden), 'aria-label': t('sort.show', { name }), title: t('sort.show', { name }),
      onclick: () => { const on = sw.getAttribute('aria-checked') != 'true'; sw.setAttribute('aria-checked', String(on)); row.classList.toggle('off', !on); touch() } })
    const row = h('div.item' + (p.Hidden ? '.off' : ''), grip, c, h('div.name', name), arrow('up', -1, t('sort.up', { name })), arrow('down', 1, t('sort.down', { name })), sw)
    li.append(row)
    if (subs.length) {
      const list = h('ol.sort', { hidden: true }, subs.map(s => item(s)))
      const open = h('button.back', { type: 'button', 'aria-expanded': 'false', onclick: () => { list.hidden = !list.hidden; open.setAttribute('aria-expanded', String(!list.hidden)); open.firstChild.replaceWith(icon(list.hidden ? 'right' : 'down')) } }, icon('right'), t('pages.subs', { n: subs.length }))
      Object.assign(open.style, { border: 0, background: 'none', padding: '0 .5rem 0 1rem' })
      li.append(open, list)
      sortable(list, moved)
      ends(list)
    }
    return li
  }
  const list = h('ol.sort', d.Pages.map(p => item(p)))
  sortable(list, moved)
  ends(list)
  number()

  const save = button('check', t('save'), () => busy(save, err, async () => {
    const all = [...list.querySelectorAll('li[data-id]')]
    await post('pages', { Order: all.map(l => l.dataset.id), Hidden: all.filter(l => l.querySelector(':scope>.item .switch').getAttribute('aria-checked') != 'true').map(l => l.dataset.id) })
    app.dirty = false
    toast(t('saved'))
    app.go('pages')
  }), '.main')
  box.append(back('#/pages', t('nav.pages')), head(t('pages.edit'), t('sort.text')), h('div.stack', !d.Ready && note('info', h('p', t('pages.wait'))), list,
    h('div', button('refresh', t('pages.reset'), async e => {
      if (await confirm(t('pages.reset'), t('pages.reset.text'), t('pages.reset.go'))) await busy(e.target.closest('button') ?? save, err, async () => { await post('pages', { Reset: true }); app.dirty = false; toast(t('saved')); app.go('pages') })
    }))), say, err, h('div.savebar', save, link('', t('cancel'), '#/pages')))
  return {}
}
