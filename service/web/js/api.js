// Zugriff auf den Dienst. Fehler sind immer {Code, Arg}; 'offline' = keine Verbindung, 'signed_out' = Anmeldung nötig.
export class ApiError extends Error {
  constructor(m) { super(m.Code); this.Code = m.Code; this.Arg = m.Arg }
}
const listeners = { signedOut() {}, connection() {} }
export const onApi = o => Object.assign(listeners, o)

async function call(method, path, body, timeout = 12000) {
  let r
  try {
    r = await fetch('api/' + path, {
      method, signal: AbortSignal.timeout(timeout),
      ...(method == 'POST' && { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body ?? {}) }),
    })
  } catch {
    listeners.connection(false)
    throw new ApiError({ Code: 'offline' })
  }
  listeners.connection(true)
  if (r.ok) {
    if (r.status == 204 || r.status == 202) return null
    try { return await r.json() } catch {
      listeners.connection(false)
      throw new ApiError({ Code: 'offline' })
    }
  }
  const m = await r.json().catch(() => ({ Code: 'internal', Arg: String(r.status) }))
  if (r.status == 401) listeners.signedOut()
  throw new ApiError(m)
}
export const get = (path, timeout) => call('GET', path, null, timeout)
export const post = (path, body) => call('POST', path, body)
