export type Picture = {data:string,zoom:number,x:number,y:number,size:number}
export type Button = { glyph?:string,pressEffect?:string,id: string, label: string, icon: string, color: string, picture?:Picture }
export type Media = { open?:boolean, artwork?:string, available: boolean, title: string, artist: string, playback: string }
export type Result = { id: string, run: number, status: string, message?: string }
import type { Markets, Display, HomeOptions, Connection } from './model'
export type Snapshot = { pressEffect?:string,tabs?:{profile:string,slots:(Button|null)[],display:Display}[],markets?:Markets,profile: string, live: boolean, slots: (Button | null)[], media: Media, results: Record<string, Result>, display:Display, home:HomeOptions, connection:Connection, revision:number }
type Update = { seq: number } & (
  { kind: 'snapshot', data: Snapshot } |
  { kind: 'media', data: Media } |
  { kind: 'home', data: Connection } |
  { kind: 'result', data: Result }
)

// A fragment stays out of HTTP requests. Store only for this tab, clear the URL.
export const remote = location.hostname !== '127.0.0.1'
const fragment = remote ? '' : location.hash.slice(1)
if (fragment) {
  history.replaceState(null, '', location.pathname)
  sessionStorage.setItem('deck.key', fragment)
}
const key = remote ? null : sessionStorage.getItem('deck.key')
const headers:Record<string,string> = key ? { Authorization: 'Bearer ' + key } : {}

export async function backgroundImage(id:string,index:number,signal:AbortSignal){
  const res=await fetch('/api/background/'+encodeURIComponent(id)+'/'+index,{headers,signal})
  const count=Number(res.headers.get('X-Image-Count'))||0
  return {count,blob:res.ok?await res.blob():null}
}

export function openEditor() {
  return window.open('/settings#'+key, 'macrodeck-settings', 'popup=yes,width=870,height=850,resizable=yes,scrollbars=yes')
}
export async function api<T=void>(path:string,method='GET',body?:unknown,extra:Record<string,string>={},signal?:AbortSignal):Promise<T>{
  const res=await fetch('/api/'+path,{method,signal,headers:{...headers,'Content-Type':'application/json',...extra},body:body===undefined?undefined:JSON.stringify(body)})
  if(!res.ok)throw new Error((await res.text()).trim() || 'Request failed')
  return res.status===204?undefined as T:await res.json()
}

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
export function connect(receive: (event: Update) => void, offline: (locked: boolean) => void, path='events') {
  const controller = new AbortController()
  let retry: ReturnType<typeof setTimeout>
  let delay = 500
  let dashboardVersion = ''
  function resume() {
    if(document.hidden)return
    document.removeEventListener('visibilitychange',resume)
    void listen()
  }
  async function listen() {
    if(controller.signal.aborted)return
    if(document.hidden){
      document.addEventListener('visibilitychange',resume)
      return
    }
    if (!remote && !key) return offline(true)
    try {
      const res = await fetch('/api/'+path, { headers, signal: controller.signal })
      if (res.status === 401) return offline(true)
      if (!res.ok || !res.body) throw new Error('Stream unavailable')
      // Silk can keep an old renderer open across PC app upgrades.
      if (remote && path === 'events') {
        const version = res.headers.get('X-Deck-UI')
        if (version && dashboardVersion && version !== dashboardVersion) {
          controller.abort()
          location.reload()
          return
        }
        if (version) dashboardVersion = version
      }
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
            if (path==='events' && event.kind !== 'snapshot' && event.seq !== seq + 1) throw new Error('Stream gap')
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
  return () => { document.removeEventListener('visibilitychange',resume); clearTimeout(retry); controller.abort() }
}
