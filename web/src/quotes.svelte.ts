import {api} from './api'

export type Quote={symbol:string,price:number,change?:number,at:number,stale?:boolean}
type Snapshot={quotes:Quote[],next:number}

// One timer for the visible board, including when several widgets share symbols.
// The server accepts only saved tickers. A new symbol gets a placeholder until save.
export function watchQuotes(signature:()=>string){
  let values=$state.raw<Map<string,Quote>>(new Map())
  let offline=$state(false)
  $effect(()=>{
    const key=signature()
    if(!key)return
    const symbols=key.split(',').slice(1)
    if(!symbols.length)return
    const controller=new AbortController()
    const {signal}=controller
    let running=false,due=0
    let timer:ReturnType<typeof setTimeout>
    const update=async()=>{
      clearTimeout(timer)
      if(document.hidden||signal.aborted||running)return
      if(Date.now()>=due){
        running=true
        due=Infinity
        try{
          const refreshed=new Map<string,Quote>()
          for(let i=0;i<symbols.length&&!document.hidden;i+=8){
            const data=await api<Snapshot>('markets','POST',{symbols:symbols.slice(i,i+8)},{},signal)
            if(signal.aborted)return
            for(const q of data.quotes)refreshed.set(q.symbol,q)
            due=Math.min(due,data.next)
            if(i+8<symbols.length)values=new Map([...values,...refreshed])
          }
          if(document.hidden){due=0;return}
          values=refreshed
          offline=false
          due=Math.max(Date.now()+30000,due)
        }catch{
          if(signal.aborted)return
          offline=true
          due=Date.now()+60000
        }finally{running=false}
      }
      if(!signal.aborted&&!document.hidden)timer=setTimeout(update,Math.max(1000,due-Date.now()))
    }
    void update()
    document.addEventListener('visibilitychange',update)
    return ()=>{controller.abort();clearTimeout(timer);document.removeEventListener('visibilitychange',update)}
  })
  return {get values(){return values},get offline(){return offline}}
}
export type Feed=ReturnType<typeof watchQuotes>
