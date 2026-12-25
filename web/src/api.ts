export type Button = { id: string, label: string, icon: string, color: string }
export type Media = { available: boolean, title: string, artist: string, playback: string }
export type Result = { id: string, run: number, status: string, message?: string }
export type Snapshot = { profile: string, live: boolean, slots: (Button | null)[], media: Media, results: Record<string, Result> }
type Update = { seq: number } & (
  { kind: 'snapshot', data: Snapshot } |
  { kind: 'media', data: Media } |
  { kind: 'result', data: Result }
)

// A fragment stays out of HTTP requests. Store only for this tab, clear the URL.
const fragment = location.hash.slice(1)
if (fragment) {
  history.replaceState(null, '', location.pathname)
  sessionStorage.setItem('deck.key', fragment)
}
const key = sessionStorage.getItem('deck.key')
const headers = { Authorization: 'Bearer ' + key }

export async function execute(id: string, cancelRun?: number) {
  const path = '/api/run/' + id + (cancelRun ? '/' + cancelRun : '')
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 5000)
  try {
    const response = await fetch(path, { headers, method: cancelRun ? 'DELETE' : 'POST', signal: controller.signal })
    if (!response.ok) throw new Error(response.status === 429 ? 'Busy' : 'Request failed')
  } finally { clearTimeout(timer) }
}

// Fetch exposes the SSE stream while supporting the Authorization header.
// The server emits one JSON data line per event with LF framing.
export function connect(receive: (event: Update) => void, offline: (locked: boolean) => void) {
  const controller = new AbortController()
  let retry: ReturnType<typeof setTimeout>
  let delay = 500
  async function listen() {
    if (!key) return offline(true)
    try {
      const res = await fetch('/api/events', { headers, signal: controller.signal })
      if (res.status === 401) return offline(true)
      if (!res.ok || !res.body) throw new Error('Stream unavailable')
      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buffer = ''
      let seq = -1
      try {
        while (true) {
          const { value, done } = await reader.read()
          if (done) break
          buffer += decoder.decode(value, { stream: true })
          let end: number
          while ((end = buffer.indexOf('\n\n')) >= 0) {
            const frame = buffer.slice(0, end)
            buffer = buffer.slice(end + 2)
            if (!frame.startsWith('data: ')) continue
            const event: Update = JSON.parse(frame.slice(6))
            if (event.kind !== 'snapshot' && event.seq !== seq + 1) throw new Error('Stream gap')
            seq = event.seq
            delay = 500
            receive(event)
          }
        }
      } finally { await reader.cancel() }
    } catch { /* resynchronize from a snapshot */ }
    if (!controller.signal.aborted) {
      offline(false)
      retry = setTimeout(listen, delay)
      delay = Math.min(delay * 2, 8000)
    }
  }
  void listen()
  return () => { clearTimeout(retry); controller.abort() }
}
