<script lang="ts">
  import {part,spacing} from './design'
  import type {PanelStyle,StockOptions,Frame} from './model'
  import type {Feed} from './quotes.svelte'
  import {names,stockColumns} from './widgets'
  let {options,frame,feed,style:s,transparent=false}:{style?:PanelStyle,options:StockOptions,frame:Frame,feed:Feed,transparent?:boolean}=$props()
  const price=new Intl.NumberFormat('en-US',{maximumFractionDigits:2,minimumFractionDigits:2})
  const small=new Intl.NumberFormat('en-US',{maximumSignificantDigits:5})
  const time=new Intl.DateTimeFormat(undefined,{hour:'2-digit',minute:'2-digit',month:'short',day:'numeric'})
  const grid=$derived(options.view==='grid')
  const columns=$derived(stockColumns(options,frame.width))
  const font=$derived(options.fontSize??(grid?24:17))
  const gap=$derived(options.gap??(grid?9:5))
  const valueGap=$derived(options.valueGap??(grid?3:7))
</script>
<section class={['stocks',{grid,transparent}]} aria-label="Stocks" style={spacing(s)} style:--cols={columns}
  style:--spacing={gap/20+'em'} style:--size={font/20+'em'} style:--value-gap={valueGap/font+'em'}>
  {#each options.symbols as symbol (symbol)}
    {const metric=$derived(options.metrics?.[symbol]||options.metric)}
    {const q=$derived(feed.values.get(symbol))}
    {const stale=$derived(q?.stale||feed.offline)}
    {const label=$derived(options.labels?.[symbol]||names[symbol]||symbol)}
    {const change=$derived(q?.change)}
    <div style={part(s,'quote')} class={['quote',{stale}]} title={symbol+' · Yahoo Finance · '+(stale?'Stale · ':'')+(q?.at?time.format(q.at*1000):q?'Unavailable':'Save to load')}>
      <span style={part(s,'label')} class="label">{label}</span>
      {#if metric!=='change'}
        <strong style={part(s,'price')}>{q?.price?(q.price<1?small:price).format(q.price):q||feed.offline?'—':'…'}</strong>
      {/if}
      {#if metric!=='price'}
        <span style={part(s,'change')} class={['change',{positive:(change??0)>0,negative:(change??0)<0}]}>{change!=null?(change>0?'+':'')+change.toFixed(2)+'%':q||feed.offline?'—':'…'}</span>
      {/if}
    </div>
  {/each}
</section>
<style>
  .stocks{display:grid;width:100%;height:100%;grid-template-columns:repeat(var(--cols),max-content);grid-auto-rows:max-content;place-content:safe center;gap:var(--spacing);overflow:auto;scrollbar-width:thin;touch-action:pan-x pan-y;overscroll-behavior:contain;font-variant-numeric:tabular-nums;border-radius:var(--widget-radius,.6em);background:var(--widget-bg,var(--panel));padding:.18em}
  .transparent{padding:0;border-radius:0;background:none}
  .quote{display:flex;align-items:center;gap:var(--value-gap);font-size:var(--size);letter-spacing:-.02em;white-space:nowrap;line-height:1.12}
  .label{font-weight:550}
  .change,strong{font-weight:620;font-size:.95em}
  .positive{color:#70edb0}
  .negative{color:#ff948b}
  .stale .label:before{content:'• ';color:var(--warning)}
  .grid{background:none;padding:0}
  .grid .quote{flex-direction:column;justify-content:center;text-align:center;padding:min(.34em,var(--spacing)) min(.48em,var(--spacing))}
  .grid:not(.transparent) .quote{background:var(--widget-bg,var(--panel));border-radius:var(--widget-radius,.6em)}
  .grid .label{font-size:.79em;color:var(--secondary)}
  .grid strong,.grid .label+.change{font-size:1.18em;letter-spacing:-.03em}
  .grid strong+.change{font-size:.78em}
</style>
