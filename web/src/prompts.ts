import {readable} from 'svelte/store'

export const promptBase=location.hostname==='127.0.0.1'||location.pathname==='/prompt/inbox'?'/prompt':'/api/prompt'

type Prompt={
  id:string
  text:string
  source:'alexa'|'local'
  receivedAt:string
  status:'received'|'working'|'finished'|'failed'
}
type Feed={history:Prompt[],alexa:'disabled'|'connecting'|'ready'|'offline',disconnected?:boolean}
export const statuses={received:'Received',working:'Working',finished:'Finished',failed:'Failed'}
export const connection={disabled:'Local only',connecting:'Connecting',ready:'Alexa ready',offline:'Alexa offline'}
export const time=(p:Prompt)=>new Date(p.receivedAt).toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})
export const feed=readable<Feed>({history:[],alexa:'connecting'},(set,update)=>{
  let stream:EventSource|undefined
  let timer:ReturnType<typeof setTimeout>
  function visibility(){
    clearTimeout(timer)
    stream?.close()
    stream=undefined
    if(document.hidden)return
    timer=setTimeout(()=>{
      if(document.hidden)return
      stream=new EventSource(promptBase+'/events')
      stream.onmessage=event=>set(JSON.parse(event.data))
      stream.onerror=()=>update(prev=>({...prev,disconnected:true}))
    },300)
  }
  document.addEventListener('visibilitychange',visibility)
  visibility()
  return ()=>{
    clearTimeout(timer)
    stream?.close()
    document.removeEventListener('visibilitychange',visibility)
  }
})
