<script lang="ts">
  import type {Widget} from './model'
  import {afterVisible,widgetRead} from './widgetPoll'
  import {part,spacing} from './design'
  let {w}:{w:Extract<Widget,{kind:'system'}>}=$props()
  type Sample=Record<string,number>
  const m=$derived(w.monitor)
  const names:Record<string,string>={cpu:'CPU',memory:'RAM',gpu:'GPU',vram:'VRAM',down:'Download',up:'Upload'}
  const colors:Record<string,string>={cpu:'#80bfff',memory:'#c6a5ff',gpu:'#63e1ae',vram:'#ffba7b',down:'#67d9f6',up:'#ff91aa'}
  let samples=$state.raw<Sample[]>([]),failed=$state(false)
  const last=$derived(samples.at(-1))
  const seconds=$derived(m.seconds)
  $effect(()=>{
    const interval=seconds
    const controller=new AbortController()
    let timer:ReturnType<typeof setTimeout>
    async function read(){
      if(controller.signal.aborted)return
      try{
        if(!document.hidden){
          const sample=await widgetRead<Sample>('device/system',controller.signal)
          if(controller.signal.aborted)return
          samples=[...samples.slice(-299),sample]
          failed=false
        }
      }catch{if(!controller.signal.aborted)failed=true}
      if(!controller.signal.aborted)timer=setTimeout(read,interval*1000)
    }
    const cancel=afterVisible(()=>void read())
    return ()=>{cancel();controller.abort();clearTimeout(timer)}
  })
  function format(k:string,v?:Sample){
    if(v?.[k]==null)return '—'
    if(k==='down'||k==='up')return v[k]>=1048576?(v[k]/1048576).toFixed(1)+' MB/s':Math.round(v[k]/1024)+' KB/s'
    if(m.absolute&&v[k+'Bytes']!=null)return (v[k+'Bytes']/1073741824).toFixed(1)+' GB'
    return Math.round(v[k])+'%'
  }
  function chart(key:string){
    const points=samples.slice(-m.history).map(s=>s[key]??0)
    const max=key==='up'||key==='down'?Math.max(1024,...points):100
    if(points.length===1)return '99,'+(30-28*Math.min(points[0]/max,1))+' 100,'+(30-28*Math.min(points[0]/max,1))
    return points.map((n,i)=>[i*100/(points.length-1),30-28*Math.min(n/max,1)].join(',')).join(' ')
  }
</script>
<section class="panel metrics" style={spacing(w)} style:--columns={m.columns} aria-label="System monitor">
  {#each m.metrics as k (k)}
    <div style={part(w,k)} style:--line-color={w.parts?.[k]?.color||colors[k]}>
      <div class="cell" style={part(w,'cell')}>
        <div class="line"><span style={part(w,'label')}>{names[k]}</span>
          {#if m.mode!=='chart'}<b style={part(w,'value')}>{format(k,last)}</b>{/if}
        </div>
        {#if m.mode!=='numbers'}
          <svg style={part(w,'chart')} viewBox="0 0 100 32" preserveAspectRatio="none" aria-label={names[k]+' history'}>
            <polyline points={chart(k)} stroke="currentColor" fill="none" stroke-width="2" vector-effect="non-scaling-stroke" />
          </svg>
        {/if}
      </div>
    </div>
  {/each}
  {#if failed}<small>Stats unavailable</small>{/if}
</section>
<style>
  .metrics{display:grid!important;grid-template-columns:repeat(var(--columns),minmax(0,1fr));gap:.64em;padding:.8em;overflow:auto!important;scrollbar-width:thin;align-content:safe center;align-content:var(--align,safe center)}
  .line{display:flex;flex-wrap:wrap;justify-content:space-between;align-items:baseline;gap:.12em .5em;font-size:.9em;font-variant-numeric:tabular-nums}
  span{font-size:.82em;opacity:.85}
  .cell{display:grid;gap:.22em}
  svg{color:var(--line-color);height:2.1em;width:100%;background:linear-gradient(transparent 96%,#ffffff26 96%)}
</style>
