<script lang="ts">
  import {api} from './api'
  import type {Markets} from './model'
  type Quote={symbol:string,price:number,change?:number,at:number,stale?:boolean}
  type Snapshot={quotes:Quote[],next:number}
  let {settings,revision}:{settings?:Markets,revision:number}=$props()
  let root:HTMLElement
  let data=$state<Snapshot>()
  let error=$state(false)
  const names:Record<string,string>={'^GSPC':'S&P 500','^DJI':'Dow Jones','^IXIC':'Nasdaq Composite','BTC-USD':'Bitcoin'}
  const price=new Intl.NumberFormat('en-US',{maximumFractionDigits:2,minimumFractionDigits:2})
  const time=new Intl.DateTimeFormat(undefined,{hour:'2-digit',minute:'2-digit',month:'short',day:'numeric'})
  const signature=$derived(JSON.stringify(settings))
  $effect(()=>{
    const key=signature
    if(!key||!root||!revision)return
    let visible=false,closed=false,running=false,due=0
    let timer:ReturnType<typeof setTimeout>
    const update=async()=>{
      clearTimeout(timer)
      if(!visible||document.hidden||running||closed)return
      if(Date.now()>=due){
        running=true
        try{
          const next=await api<Snapshot>('markets')
          if(closed)return
          data=next
          error=false
          due=Math.max(Date.now()+30000,next.next)
        }catch{
          if(closed)return
          error=true
          due=Date.now()+60000
        }finally{running=false}
      }
      if(visible&&!document.hidden)timer=setTimeout(update,Math.max(1000,due-Date.now()))
    }
    const observer=new IntersectionObserver(([entry])=>{visible=entry.isIntersecting;void update()})
    observer.observe(root)
    document.addEventListener('visibilitychange',update)
    return ()=>{closed=true;clearTimeout(timer);observer.disconnect();document.removeEventListener('visibilitychange',update)}
  })
</script>
<section class="panel stocks" aria-label="Stocks" bind:this={root}>
  <div class="watch">
    <div class="heading">Markets <small>{error?'Offline':'Yahoo Finance · Delayed'}</small></div>
    <div class="list">
      {#each settings?.symbols||[] as symbol}
        {const q=$derived(data?.quotes.find(item=>item.symbol===symbol))}
        <div class="quote" title={q?.at?time.format(q.at*1000):symbol}>
          <div class="label">{names[symbol]||symbol}<small>{q?.at?(q.stale?'Stale · ':'')+time.format(q.at*1000):symbol}</small></div>
          <strong>{q?.price?price.format(q.price):error?'Offline':q?'Unavailable':data?'Save to load':'…'}</strong>
          <span class={{positive:(q?.change??0)>0,negative:(q?.change??0)<0}}>{q?.change!=null?(q.change>0?'+':'')+q.change.toFixed(2)+'%':'—'}</span>
        </div>
      {/each}
    </div>
  </div>
</section>
<style>
  .stocks{container-type:size;font-variant-numeric:tabular-nums}
  .watch{height:100%;display:flex;flex-direction:column;justify-content:center;gap:.45em;padding:.95em 1.24em;font-size:min(3.8cqw,5.1cqh)}
  .heading,.quote{display:flex;align-items:center;justify-content:space-between;font-weight:600;gap:.65em}
  .heading{padding-bottom:.55em}
  small{display:block;color:#a6b0bd;font-size:.57em;font-weight:400;line-height:1.55}
  .list{min-height:0;overflow:auto;scrollbar-width:thin}
  .quote{padding:.86em 0;border-top:1px solid #ffffff20;font-size:.86em}
  .label{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;margin-right:auto}
  strong{font-weight:550}
  .quote span{min-width:5.6em;font-size:.8em;border-radius:.42em;padding:.4em;text-align:center}
  .positive{color:#7aebbb;background:#0d583d88}
  .negative{color:#ff9e99;background:#812c3980}
  @container (max-width:430px){
    .watch{font-size:clamp(10px,4.7cqw,16px);padding:.5em .7em;gap:0}
    .heading small,.label small{display:none}
    .quote{padding:.53em 0;gap:.3em}
    .quote span{min-width:4.7em}
  }
</style>
