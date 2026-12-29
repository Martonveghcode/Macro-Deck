import {api} from './api'

// The dashboard unmounts inactive widgets. Give a quick tab switch time
// to cancel the initial read, including refresh messages during that time.
export function afterVisible(start: () => void | (() => void)) {
  let stop: void | (() => void)
  const timer = setTimeout(() => {
    if (!document.hidden) stop = start()
  }, 300)
  return () => {
    clearTimeout(timer)
    stop?.()
  }
}

export function widgetPoll(channel: BroadcastChannel, read: () => Promise<void>, interval: number) {
  let timer: ReturnType<typeof setInterval> | undefined
  const refresh = () => {
    if (!document.hidden) void read()
  }
  const cancel = afterVisible(() => {
    channel.onmessage = refresh
    timer = setInterval(refresh, interval)
    refresh()
  })
  return () => {
    cancel()
    clearInterval(timer)
    channel.onmessage = null
    channel.close()
  }
}

// A screen can contain several meters for one device, or two calendars
// looking at the same week. Cancel the fetch only when its last reader leaves.
type Pending={controller:AbortController, result:Promise<unknown>, readers:number}
const pending=new Map<string,Pending>()
export async function widgetRead<T>(path:string,signal:AbortSignal):Promise<T>{
  if(signal.aborted)throw new DOMException('Aborted','AbortError')
  let entry=pending.get(path)
  if(!entry){
    const controller=new AbortController()
    const result=api<unknown>(path,'GET',undefined,{},controller.signal)
    entry={controller,result,readers:0}
    pending.set(path,entry)
    const remove=()=>{if(pending.get(path)===entry)pending.delete(path)}
    result.then(remove,remove)
  }
  const shared=entry
  shared.readers++
  const cancel=()=>{
    if(--shared.readers===0){
      if(pending.get(path)===shared)pending.delete(path)
      shared.controller.abort()
    }
  }
  signal.addEventListener('abort',cancel,{once:true})
  try{return await shared.result as T}
  finally{
    signal.removeEventListener('abort',cancel)
    if(!signal.aborted)shared.readers--
  }
}
