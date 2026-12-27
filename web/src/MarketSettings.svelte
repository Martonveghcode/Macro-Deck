<script lang="ts">
  import {Plus,X,ChevronUp,ChevronDown,Search,Check} from '@lucide/svelte'
  import type {StockOptions,Metric} from './model'
  import {names} from './widgets'
  import {api} from './api'
  let {stocks=$bindable()}:{stocks:StockOptions}=$props()
  type Match={symbol:string,name:string,exchange:string,kind:string}
  let typingSymbol=$state(false)
  let query=$state(''),status=$state(''),found=$state<Match[]>([])
  let field:HTMLInputElement
  const exact=$derived(query.trim().toUpperCase())
  const manual=$derived(/^\^?[A-Z0-9][A-Z0-9.&=+\-]{0,30}$/.test(exact)&&!stocks.symbols.includes(exact))
  $effect(()=>{
    const value=query.trim()
    found=[]
    status=''
    if(!value||typingSymbol)return
    status='Searching…'
    const controller=new AbortController()
    const {signal}=controller
    const timer=setTimeout(async()=>{
      try{
        const items=await api<Match[]>('markets/search','POST',{query:value},{},signal)
        if(signal.aborted)return
        found=items
        status=items.length?'':'No results. You can still add an exact Yahoo symbol.'
      }catch{if(!signal.aborted)status='Search unavailable. Try an exact Yahoo symbol.'}
    },300)
    return ()=>{clearTimeout(timer);controller.abort()}
  })
  function useOnly(symbol:string){
    stocks.symbols=[symbol]
    if(stocks.metrics)stocks.metrics=stocks.metrics[symbol]?{[symbol]:stocks.metrics[symbol]}:{}
    if(stocks.labels)stocks.labels={[symbol]:stocks.labels[symbol]||''}
  }
  function switchMode(){
    typingSymbol=!typingSymbol
    query=''
    field.focus()
  }
  function add(symbol:string){
    if(!stocks.symbols.includes(symbol))stocks.symbols.push(symbol)
    query=''
    field.focus()
  }
  function move(i:number,by:number){
    const symbols=stocks.symbols
    const [s]=symbols.splice(i,1)
    symbols.splice(i+by,0,s)
  }
  function remove(i:number){
    const [s]=stocks.symbols.splice(i,1)
    if(stocks.metrics)delete stocks.metrics[s]
    if(stocks.labels)delete stocks.labels[s]
  }
  function rename(s:string,value:string){
    const name=value.trim()
    if(name){stocks.labels??={};stocks.labels[s]=name}
    else if(stocks.labels)delete stocks.labels[s]
  }
</script>

<section class="box">
  <div class="row">
    <h3>Tickers · {stocks.symbols.length}</h3>
    <button class="toggle" onclick={switchMode}>{typingSymbol?'Search Yahoo Finance':'Enter symbol manually'}</button>
  </div>
  <div>
    <div class="search">
      {#if !typingSymbol}<Search/>{/if}
      <input type="search" class={{manual:typingSymbol}} aria-label={typingSymbol?'Exact symbol':'Search Yahoo Finance'}
        placeholder={typingSymbol?'Exact symbol, e.g. BRK-B':'Search Yahoo Finance by company or ticker'}
        maxlength={typingSymbol?32:64} bind:this={field} bind:value={query}
        onkeydown={e=>{
          if(e.key==='Escape')query=''
          if(e.key==='Enter'){
            if(typingSymbol&&manual)add(exact)
            else if(!typingSymbol&&found[0]&&!stocks.symbols.includes(found[0].symbol))add(found[0].symbol)
          }
        }}/>
      {#if typingSymbol}
        <button class="subtle" disabled={!manual} onclick={()=>add(exact)}><Plus/>Add symbol</button>
      {/if}
    </div>
    {#if status}<small role="status">{status}</small>{/if}
    {#if found.length}
      <div class="results" aria-label="Search results">
        {#each found as item (item.symbol)}
          {const added=$derived(stocks.symbols.includes(item.symbol))}
          <button disabled={added} aria-label={'Add '+item.symbol} onclick={()=>add(item.symbol)}>
            <b>{item.symbol}</b><span>{item.name}<small>{[item.exchange,item.kind].filter(Boolean).join(' · ')}</small></span>
            {#if added}<Check/>{:else}<Plus/>{/if}
          </button>
        {/each}
      </div>
    {/if}
  </div>
  <div class="symbols">
    {#each stocks.symbols as symbol,i (symbol)}
      <div>
        <b title={symbol}>{symbol}</b>
        <input aria-label={'Label for '+symbol} placeholder={names[symbol]||symbol} maxlength="24" value={stocks.labels?.[symbol]||''} onchange={e=>rename(symbol,e.currentTarget.value)}/>
        <select aria-label={'Value for '+symbol} value={stocks.metrics?.[symbol]||''} onchange={e=>{
          const value=e.currentTarget.value as Metric
          if(value){stocks.metrics??={};stocks.metrics[symbol]=value}
          else if(stocks.metrics)delete stocks.metrics[symbol]
        }}>
          <option value="">Default</option><option value="price">Price</option><option value="change">Change %</option><option value="both">Price + %</option>
        </select>
        {#if stocks.symbols.length>1}<button class="only" aria-label={'Keep only '+symbol} title="Keep only this ticker in the widget" onclick={()=>useOnly(symbol)}>Only</button>{/if}
        <button class="small" aria-label={'Move '+symbol+' up'} disabled={i===0} onclick={()=>move(i,-1)}><ChevronUp/></button>
        <button class="small" aria-label={'Move '+symbol+' down'} disabled={i===stocks.symbols.length-1} onclick={()=>move(i,1)}><ChevronDown/></button>
        <button class="small" aria-label={'Remove '+symbol} disabled={stocks.symbols.length===1} onclick={()=>remove(i)}><X/></button>
      </div>
    {/each}
  </div>
  <small>Use Only for a single quote, then Fit rows to shrink the widget. Save to load new quotes.</small>
</section>
<style>
  .search{display:flex;align-items:center;gap:8px;position:relative}
  .search > :global(svg){position:absolute;left:11px;width:16px;color:var(--muted)}
  .search input:not(.manual){padding-left:34px}
  .toggle{font-size:13px;color:var(--highlight);padding:0 6px;min-height:28px}
  .search button{flex:none}
  .symbols,.results{display:grid;max-height:264px;overflow:auto;scrollbar-width:thin}
  .results{margin-top:8px;border:1px solid var(--control-line);background:var(--bg);border-radius:8px}
  .results button,.symbols div{display:flex;gap:5px;align-items:center;padding:4px 0}
  .results button{padding:9px 12px;text-align:left;justify-content:start;gap:14px}
  .results span{flex:1;overflow-wrap:anywhere;min-width:0}
  .results :global(svg){margin-left:auto;color:var(--highlight)}
  .symbols div+div,.results button+button{border-top:1px solid var(--line)}
  b{font-size:13px;font-weight:600;flex:0 0 16%;text-overflow:ellipsis;overflow:hidden}
  .symbols input{flex:1}
  .symbols select{font-size:12px;padding:5px;width:103px}
  @media(max-width:680px){.symbols div{flex-wrap:wrap}.symbols input{min-width:80px}}
  .symbols button{width:30px}
  .symbols .only{width:46px;color:var(--muted);font-size:12px}
  @media(max-width:440px){.symbols .only{display:none}}
</style>
