// Liste per Ziehen sortieren (Maus, Stift, Finger). Gezogen wird am Griff (.grip); das Element wandert erst beim
// Loslassen im Dokument, vorher verschieben sich alle nur optisch. Escape oder ein Abbruch stellt alles zurück.
const EDGE = 70, SPEED = 14

export function sortable(list, moved) {
  list.addEventListener('pointerdown', ev => {
    const grip = ev.target.closest('.grip')
    const item = grip?.closest('li')
    if (!item || item.parentElement != list || ev.button) return
    ev.preventDefault()
    grip.focus({ preventScroll: true })
    const items = [...list.children].filter(e => !e.hasAttribute('data-fixed'))
    const from = items.indexOf(item)
    const boxes = items.map(e => { const r = e.getBoundingClientRect(); return { top: r.top + scrollY, height: r.height } })
    const gap = boxes.length > 1 ? boxes[1].top - boxes[0].top - boxes[0].height : 0
    const start = ev.pageY, me = boxes[from]
    let to = from, y = ev.clientY, frame
    const root = document.documentElement
    root.classList.add('dragging'); item.classList.add('lift')

    const place = () => {
      const low = boxes[0].top - me.top, high = boxes.at(-1).top + boxes.at(-1).height - me.top - me.height
      const d = Math.max(low, Math.min(high, y + scrollY - start))
      item.style.transform = `translateY(${d}px)`
      to = from
      boxes.forEach((b, i) => {
        const mid = b.top + b.height / 2
        if (i > from && me.top + me.height + d > mid) to = Math.max(to, i)
        if (i < from && me.top + d < mid) to = Math.min(to, i)
      })
      items.forEach((e, i) => {
        if (i != from) e.style.transform = i > from && i <= to ? `translateY(${-me.height - gap}px)` : i < from && i >= to ? `translateY(${me.height + gap}px)` : ''
      })
    }
    const nav = parseFloat(getComputedStyle(document.querySelector('.savebar') ?? root).height) || 0
    const loop = () => {
      const bottom = innerHeight - Math.min(nav, 140)
      const by = y < EDGE ? -SPEED * (1 - y / EDGE) : y > bottom - EDGE ? SPEED * Math.min(1, 1 - (bottom - y) / EDGE) : 0
      if (by) { scrollBy(0, by); place() }
      frame = requestAnimationFrame(loop)
    }
    const end = keep => {
      cancelAnimationFrame(frame)
      for (const [n, f] of Object.entries(on)) removeEventListener(n, f, true)
      root.classList.remove('dragging'); item.classList.remove('lift')
      items.forEach(e => { e.style.transform = '' })
      if (keep && to != from) {
        items[to][to > from ? 'after' : 'before'](item)
        grip.focus({ preventScroll: true })
        moved(item)
      }
    }
    const on = {
      pointermove: e => { if (e.pointerId == ev.pointerId) { y = e.clientY; place() } },
      pointerup: e => { if (e.pointerId == ev.pointerId) end(true) },
      pointercancel: e => { if (e.pointerId == ev.pointerId) end(false) },
      keydown: e => { if (e.key == 'Escape') { e.preventDefault(); e.stopPropagation(); end(false) } },
      blur: e => { if (e.target == window) end(false) },
    }
    for (const [n, f] of Object.entries(on)) addEventListener(n, f, true)
    frame = requestAnimationFrame(loop)
  })
}
