// Verständliche Namen aus sprachneutralen Kennungen
import { t, has } from './i18n.js'

// /dev/disk/by-id/ata-WDC_WD80_SERIAL → {model: "WDC WD80", serial: "SERIAL"}
export function disk(path) {
  const id = path.replace(/^\/dev\/(disk\/by-id\/)?/, ''), s = id.replace(/^(ata|nvme|scsi|usb)-/, '')
  const cut = s.lastIndexOf('_')
  return { usb: id.startsWith('usb-'), model: (cut > 0 ? s.slice(0, cut) : s).replaceAll('_', ' '), serial: cut > 0 ? s.slice(cut + 1) : '' }
}
export const diskName = path => { const d = disk(path); return d.serial ? `${d.model} (${d.serial})` : d.model }

export function page(id) {
  if (has(`page.${id}`)) return t(`page.${id}`)
  const cut = id.indexOf('/'), main = id.slice(0, cut), rest = id.slice(cut + 1)
  if (main == 'speicher') {
    const [kind, ...name] = rest.split(':')
    return t(`page.${kind}`, { name: name.join(':') })
  }
  if (main == 'datentraeger') return diskName(rest)
  if (main == 'backups' && rest.startsWith('job/')) return t('page.job', { name: rest.slice(4) })
  if (main == 'backups') return t('page.task', { name: rest })
  if (main == 'netz') return t('page.card', { name: rest })
  return id
}
// Backup- und Prüffehler: "vm/101 14.12 00:37:36"
export function alarm(a) {
  const arg = a.Arg ?? ''
  if (a.Code.startsWith('disk_') || a.Code == 'smart') return t(`alarm.${a.Code}`, { name: diskName(arg) })
  if (a.Code == 'pool_state') { const i = arg.lastIndexOf(' '); return t('alarm.pool_state', { name: arg.slice(0, i), state: arg.slice(i + 1) }) }
  const task = /^(.*) (\d\d)\.(\d\d) (\d\d:\d\d):\d\d$/.exec(arg)
  if (task) return t(`alarm.${a.Code}`, { name: task[1], when: t('taskdate', { day: task[2], month: task[3], time: task[4] }) })
  return t(`alarm.${a.Code}`, { name: arg, when: '' })
}
export const task = s => alarm({ Code: s.startsWith('Verify ') ? 'verify' : 'backup', Arg: s.replace(/^\w+ /, '') })
export const device = path => path == 'virtuell' ? t('device.browser') : path.replace(/^\/dev\/(serial\/by-id\/usb-)?/, '').replace(/-if\d+$/, '').replaceAll('_', ' ')
