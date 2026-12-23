// Zeichnet eine Displayseite wie firmware/main.py: Kopf 8x8 gedimmt, Linie, darunter drei Zeilen 8x16 oder ein großes Wort.
const S = 4 // Zeichenfläche viermal so fein wie das OLED (256x64)

export function canvas(label) {
  const c = document.createElement('canvas')
  c.className = 'oled'; c.width = 256 * S; c.height = 64 * S
  c.setAttribute('role', 'img'); c.setAttribute('aria-label', label)
  return c
}
function glyphs(x, text, left, top, w, h, color) {
  x.font = `bold ${h * S}px "DejaVu Sans Mono","Cascadia Mono",Consolas,Menlo,monospace`
  x.textBaseline = 'middle'
  x.fillStyle = color
  const sx = w * S / x.measureText('M').width;
  [...text].forEach((ch, i) => {
    x.setTransform(sx, 0, 0, 1, (left + i * w) * S, (top + h / 2) * S)
    x.fillText(ch, 0, 0)
  })
  x.setTransform(1, 0, 0, 1, 0, 0)
}
export function draw(c, lines) {
  const x = c.getContext('2d')
  x.fillStyle = '#000'; x.fillRect(0, 0, c.width, c.height)
  if (!lines) return
  glyphs(x, lines[0].slice(0, 32), 0, 0, 8, 9, 'rgb(255 200 97/.68)')
  x.fillStyle = 'rgb(255 200 97/.25)'; x.fillRect(0, 10 * S, c.width, S)
  if (lines.length == 2) {
    const w = lines[1].slice(0, 8)
    glyphs(x, w, (256 - 32 * w.length) / 2, 18, 32, 40, '#ffc861')
  } else lines.slice(1, 4).forEach((l, i) => glyphs(x, l.slice(0, 32), 0, 13 + i * 17, 8, 16, '#ffc861'))
}
// Vorschau einer Seite {Title, Lines}: Kopfzeile und große Schrift wie in ui.go
export function pageLines(p, pos, more) {
  const title = (p.Title + (more ? ' >' : '')).slice(0, 31 - pos.length), l = p.Lines
  const top = title.padEnd(32 - pos.length) + pos
  return l[0] && l[0].length <= 8 && !l[1] && !l[2] ? [top, l[0]] : [top, ...l]
}
