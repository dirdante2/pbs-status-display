import { t } from './i18n.js'
import { get, post } from './api.js'
import { h, icon, button, link, head, back, panel, field, number, busy, toast, refresh } from './ui.js'
import * as names from './names.js'

const groups = ['server', 'storage', 'backups', 'disks', 'network', 'display']
const each = (rows, f) => groups.map(g => { const own = rows.filter(r => r.Group == g); return own.length > 0 && f(g, own) })

export async function alarms(box, app) {
  const list = h('div.stack'), top = h('div')
  box.append(head(t('nav.alarms'), t('alarms.text'), link('edit', t('limits.edit'), '#/alarms/edit', '.main')), top, list)
  async function load() {
    const rows = await get('alarms')
    refresh(list, [rows, app.status?.Remote], () => {
      const on = rows.filter(r => r.Active.length)
      return [on.length > 0 && panel('warn', t('alarms.now'), h('ul.rows', on.flatMap(r => r.Active).map(a => h('li', h('strong', names.alarm(a)), !a.Active && h('span.chip.ok', t('alarm.solved')), (a.Pending || app.status?.Remote) && h('span.chip' + (a.Pending ? '.warn' : ''), a.Pending ? t('alarm.pending') : t('alarm.seen')))))),
        each(rows, (g, own) => panel(g, t(`group.${g}`), h('ul.rows', own.map(r => h('li', h('div', h('h3', t(`alarmtype.${r.ID}`)), h('p.muted.small', t(`alarmtype.${r.ID}.when`))),
          r.Field && h('span', t({ h: 'limit.within', s: 'limit.after' }[r.Unit] ?? 'limit.from', { v: `${r.Value} ${r.Unit}` })), h('span.chip.' + (r.Active.length ? 'bad' : 'ok'), r.Active.length ? t('alarm.active') : t('alarm.none')))))))]
    })
  }
  await load()
  return { status: () => load().catch(e => { if (!e.Code) throw e }) }
}

export async function limits(box, app) {
  const rows = (await get('alarms')).filter(r => r.Field), err = h('p.err', { role: 'alert' })
  const save = h('button.btn.main', { type: 'submit' }, icon('check'), t('save'))
  const form = h('form', { oninput: () => { app.dirty = true }, onsubmit: e => {
    e.preventDefault()
    busy(save, err, async () => {
      await post('config', Object.fromEntries(rows.map(r => [r.Field, form.elements[r.Field].valueAsNumber])))
      app.dirty = false
      toast(t('saved'))
      app.go('alarms')
    })
  } }, each(rows, (g, own) => h('section.panel.limits', h('h2', icon(g), t(`group.${g}`)), own.map(r => field(t(`alarmtype.${r.ID}`), number(r.Field, r.Value, r.Min, r.Max, r.Unit), t(`limit.${r.ID}`))))), err,
  h('div.savebar', save, link('', t('cancel'), '#/alarms')))
  box.append(back('#/alarms', t('nav.alarms')), head(t('limits.edit'), t('limits.text')), form)
}
