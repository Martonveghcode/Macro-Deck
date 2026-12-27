<script module lang="ts">
  type Story={headline:string,summary:string,source:string}
  type Brief={story?:Story,at?:string,error?:string,busy?:boolean}
  const cache=$state<Record<string,Brief>>({})
</script>
<script lang="ts">
  import {Newspaper,RefreshCw,ArrowUpRight} from '@lucide/svelte'
  import type {Widget} from './model'
  import {part,spacing} from './design'
  import Glyph from './Glyph.svelte'
  import {api} from './api'
  let {widget,tab,disabled,test,saved}:{widget:Extract<Widget,{kind:'news'}>,tab:number,disabled:boolean,test:boolean,saved:boolean}=$props()
  const key=$derived(JSON.stringify([tab,widget.id,widget.topic]))
  const brief=$derived(cache[key])
  async function search(){
    if(disabled||brief?.busy)return
    const id=key
    if(!saved||test){
      cache[id]={...brief,error:!saved?'Save this topic first.':'Dry run · No search sent'}
      return
    }
    cache[id]={...brief,busy:true,error:''}
    try{
      const story=await api<Story>('news/'+tab+'/'+widget.id,'POST')
      cache[id]={story,at:new Date().toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})}
    }catch(err){
      cache[id]={...cache[id],busy:false,error:err instanceof Error?err.message:'Could not search. Tap to retry.'}
    }
  }
</script>
<section style={spacing(widget)} class={["news","panel",{idle:!brief?.story}]} aria-label="News" aria-live="polite">
  <button style={spacing({...widget,padding:undefined})} aria-label={'Search news for '+widget.topic} disabled={disabled||brief?.busy} onclick={search}>
    <span class="byline"><i style={part(widget,'icon')}><Glyph value={widget.parts?.icon}><Newspaper/></Glyph></i>
      <b style={part(widget,'label')}>News</b>
      <span style={part(widget,'time')}>{brief?.at||'GPT-6 Luna'}</span>
      <i style={part(widget,'refresh')}><Glyph value={widget.parts?.refresh}><RefreshCw class={brief?.busy?'spin':''}/></Glyph></i></span>
    <strong style={part(widget,'headline')}>{brief?.story?.headline||widget.topic||'Choose a topic'}</strong>
    {#if brief?.story}<span style={part(widget,'summary')}>{brief.story.summary}</span>{/if}
    {#if brief?.busy}<small>Searching the web…</small>
    {:else if brief?.error}<small class="error">{brief.error}</small>
    {:else if !brief?.story}<small style={part(widget,'hint')}>Tap for a quick briefing</small>{/if}
  </button>
  {#if brief?.story}
    <a style={part(widget,'source')} href={brief.story.source} target="_blank" rel="noopener noreferrer">{new URL(brief.story.source).hostname}<ArrowUpRight/></a>
  {/if}
</section>
<style>
  .news{container-type:inline-size;padding:.8em;gap:.45em;overflow:auto!important;scrollbar-width:thin;overflow-wrap:anywhere;touch-action:pan-y}
  button{display:flex;flex:1 0 auto;align-items:stretch;flex-direction:column;justify-content:center;text-align:left;gap:.58em;font-size:clamp(.7em,6.1cqw,1.14em);line-height:1.35}
  .idle button{font-size:clamp(.76em,7cqw,1.22em)}
  .idle strong{font-size:1.52em;letter-spacing:-.03em}
  .byline,a{display:flex;align-items:center;gap:.55em;font-weight:600;color:var(--secondary);font-size:.84em}
  .byline i{display:flex}
  .byline i:first-child{color:var(--highlight)}
  .byline i:first-child :global(svg){width:1.45em;height:1.45em}
  .byline span{margin-left:auto;font-weight:400}
  a{align-self:flex-start;text-decoration:none}
  a:hover{text-decoration:underline}
  strong{font-size:1.28em;letter-spacing:-.02em;line-height:1.15}
  small{color:var(--secondary)}
  .error{color:var(--warning)}
  .news :global(.spin){animation:spin 1.4s linear infinite}
  @keyframes spin{to{transform:rotate(360deg)}}
</style>
