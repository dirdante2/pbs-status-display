// Ersteinrichtung und Anmeldung
import { t, lang, message } from './i18n.js'
import { post } from './api.js'
import { h, icon, button, field, busy, note } from './ui.js'
import { canvas, draw } from './display.js'
import { prefs } from './main.js'

export function gate(root, app, done) {
  const s = app.session, setup = s.Setup
  const oled = canvas(s.Host)
  draw(oled, setup ? ['PBS DISPLAY', t('gate.oled')] : ['PBS DISPLAY', s.Host.slice(0, 32), '', t('gate.oled.login')])
  const err = h('p.err', { role: 'alert' })
  const input = (name, auto) => h('input', { type: 'password', name, autocomplete: auto, required: true, minlength: setup ? '8' : null, maxlength: '200' })
  const a = input('password', setup ? 'new-password' : 'current-password'), b = setup && input('repeat', 'new-password')
  const go = h('button.btn.main', { type: 'submit' }, icon(setup ? 'check' : 'lock'), setup ? t('setup.go') : t('login.go'))
  const form = h('form', {
    onsubmit: ev => {
      ev.preventDefault()
      if (setup && a.value != b.value) { err.replaceChildren(t('password.differ')); b.focus(); return }
      busy(go, err, async () => {
        try { await post(setup ? 'setup' : 'login', setup ? { Password: a.value, Language: lang } : { Password: a.value }) } catch (e) {
          if (e.Code == 'setup_done' || e.Code == 'setup_first') { await done(); return }
          a.select()
          throw e
        }
        app.welcome = setup
        if (setup) location.hash = '#/settings/device/install'
        await done()
      })
    },
  }, h('input', { type: 'text', name: 'username', autocomplete: 'username', value: 'pbs-display', hidden: true, readOnly: true }),
  field(setup ? t('password.new') : t('password'), a, setup && t('password.help')), b && field(t('password.repeat'), b), err, h('div.btns', go))

  root.replaceChildren(h('main.gate', h('div',
    h('div.plate', oled),
    h('div', h('h1', setup ? t('setup.title') : t('login.title')), h('p.muted', setup ? t('setup.text') : s.Host)),
    app.expired && note('info', h('p', t('login.expired'))),
    s.Locked ? note('bad', h('p', message({ Code: 'auth_unreadable' }))) : form,
    !setup && h('details.more', { open: s.Locked }, h('summary', icon('right'), t('login.forgot')), h('div.stack', h('p', t('login.reset')), h('code', s.Reset),
      navigator.clipboard && h('div', button('copy', t('copy'), e => navigator.clipboard.writeText(s.Reset).then(() => { e.target.closest('button').lastChild.textContent = t('copied') }))))),
    h('div.prefs', prefs()))))
  if (!s.Locked) a.focus()
}
