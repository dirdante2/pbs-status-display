// Texte: /i18n/<sprache>.json, Platzhalter {name}. Fehlt ein Schlüssel, steht er sichtbar auf der Seite.
let dict = {}
export let lang = 'de'

export async function loadLanguage(l) {
  const r = await fetch(`i18n/${l}.json`)
  dict = await r.json()
  lang = l
  document.documentElement.lang = l
}
export const has = key => key in dict
export function t(key, vars = {}) {
  return (dict[key] ?? key).replace(/\{([a-z]+)\}/g, (m, k) => vars[k] ?? m)
}
// Meldung {Code, Arg} vom Dienst
export const message = m => has(`msg.${m.Code}`) ? t(`msg.${m.Code}`, { arg: m.Arg ?? '' }) : t('msg.internal', { arg: `${m.Code} ${m.Arg ?? ''}`.trim() })

export const num = (v, digits = 1) => v.toLocaleString(lang, { maximumFractionDigits: digits })
export function bytes(b) {
  if (!(b > 0)) return t('na')
  for (const [n, u, d] of [[2 ** 40, 'TiB', 2], [2 ** 30, 'GiB', 1]]) if (b >= n) return `${num(b / n, d)} ${u}`
  return `${num(b / 2 ** 20, 0)} MiB`
}
// Der Dienst meldet Messwerte kurz, z. B. "41C", "9%", "3.2W"; "--" oder leer = nicht verfügbar
export function value(s) {
  const m = /^(-?[\d.]+)\s*(C|%|W|[MG]b(?:it)?\/s)?$/.exec(s ?? '')
  if (!m) return !s || s == '--' ? t('na') : s
  return `${num(Number(m[1]))}${m[2] ? ' ' + (m[2] == 'C' ? '°C' : m[2].replace('b/s', 'bit/s')) : ''}`
}
export const time = d => new Date(d).toLocaleTimeString(lang, { hour: '2-digit', minute: '2-digit', second: '2-digit' })
// Reines Datum (YYYY-MM-DD) gilt als UTC, sonst wäre es westlich davon der Vortag
export const day = d => new Date(d).toLocaleDateString(lang, { dateStyle: 'medium', timeZone: d.length == 10 ? 'UTC' : undefined })
export const date = d => new Date(d).toLocaleString(lang, { dateStyle: 'medium', timeStyle: 'short' })
