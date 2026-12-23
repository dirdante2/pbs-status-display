// Läuft vor dem ersten Zeichnen, sonst blitzt nachts die helle Seite auf.
(() => {
  let v = null
  try { v = localStorage.getItem('theme') } catch {}
  if (v == 'light' || v == 'dark') document.documentElement.dataset.theme = v
})()
