<script module lang="ts">
  import MarkdownIt from 'markdown-it'
  const markdown=new MarkdownIt({html:false,linkify:false}).disable('image')
  markdown.validateLink=url=>/^https:\/\//i.test(url)
  markdown.renderer.rules.link_open=(tokens,i,options,_,self)=>{
    tokens[i].attrSet('target','_blank')
    tokens[i].attrSet('rel','noopener noreferrer')
    return self.renderToken(tokens,i,options)
  }
  type Story={headline:string,summary:string,source:string}
  type Brief={story?:Story,at?:string,error?:string,busy?:boolean,title?:string}
  const cache=$state<Record<string,Brief>>({})
</script>
<script lang="ts">
  import {Newspaper,RefreshCw,ArrowUpRight} from '@lucide/svelte'
  import type {Widget} from './model'
  import {part,spacing} from './design'
  import Glyph from './Glyph.svelte'
  import {newsCapacity} from './news'
  import {api} from './api'
  let {widget,widgets,tab,disabled,test,saved}:{widget:Extract<Widget,{kind:'news'|'output'}>,widgets:Widget[],tab:number,disabled:boolean,test:boolean,saved:boolean}=$props()
  const button=$derived(widget.kind==='news'?widget:undefined)
  const compact=$derived(!!button?.output)
  const name=$derived(widget.title||button?.topic||'News')
  const key=$derived(JSON.stringify([tab,button?.output||widget.id,...(button&&!compact?[button.topic,button.model]:[])]))
  const brief=$derived(cache[key])
  const answer=$derived.by(()=>{
    const story=brief?.story
    if(!story||compact)return ''
    if(story.source)return markdown.render(story.summary)
    const result=document.createElement('template')
    result.innerHTML=markdown.render(story.summary)
    result.content.querySelectorAll('a').forEach(a=>a.remove())
    const text=document.createTreeWalker(result.content,NodeFilter.SHOW_TEXT)
    while(text.nextNode())text.currentNode.textContent=text.currentNode.textContent?.replace(/https?:\/\/\S+/gi,'')||''
    return result.innerHTML
  })
  async function search(){
    if(!button||disabled||brief?.busy)return
    const id=key
    if(!saved||test){
      cache[id]={...brief,error:!saved?'Save this prompt first.':'Dry run · No search sent'}
      return
    }
    const title=name
    cache[id]={busy:true,title}
    try{
      const dest=widgets.find(w=>w.id===button.output&&w.kind==='output')
      const words=newsCapacity(dest?.kind==='output'?dest:button,document.querySelector('.board'),!button.hideSources)
      const story=await api<Story>('news/'+tab+'/'+widget.id,'POST',undefined,{'X-News-Words':String(Math.max(1,words.target||words.max))})
      cache[id]={story,title,at:new Date().toLocaleTimeString([],{hour:'2-digit',minute:'2-digit'})}
    }catch(err){
      cache[id]={title,error:err instanceof Error?err.message:'Could not search. Tap to retry.'}
    }
  }
</script>
<section style={spacing(widget)} class={['news','panel',{compact}]} aria-label={button?'News':'News output'} aria-live="polite">
  {#if button}
    <button aria-label={'Search news for '+name} disabled={disabled||brief?.busy} onclick={search}>
      <span class="byline">
        <i style={part(widget,'icon')}><Glyph value={widget.parts?.icon}><Newspaper/></Glyph></i>
        <b style={part(widget,'label')}>{name}</b>
        {#if !compact&&!brief?.story}<span style={part(widget,'time')}>{button.model||'GPT-6 Luna'}</span>{/if}
        <i style={part(widget,'refresh')}><Glyph value={widget.parts?.refresh}><RefreshCw class={brief?.busy?'spin':''}/></Glyph></i>
      </span>
      {#if !compact&&!brief?.story&&!brief?.busy&&!brief?.error}<small style={part(widget,'hint')}>Tap for a briefing</small>{/if}
    </button>
  {:else}
    {#if !widget.parts?.label?.hidden}<div class="byline"><b style={part(widget,'label')}>{brief?.title||widget.title||'News'}</b></div>{/if}
    {#if !brief}<small style={part(widget,'hint')}>Choose a news button to start.</small>{/if}
  {/if}
  {#if !compact}
    {#if brief?.busy}<small>Searching the web…</small>
    {:else if brief?.error}<small class="error">{brief.error}</small>
    {:else if brief?.story}
      <strong style={part(widget,'headline')}>{brief.story.headline}</strong>
      <div class="answer" style={part(widget,'summary')}>{@html answer}</div>
      <footer>
        {#if brief.story.source}<a style={part(widget,'source')} href={brief.story.source} target="_blank" rel="noopener noreferrer">{new URL(brief.story.source).hostname}<ArrowUpRight/></a>{/if}
        <time style={part(widget,'time')}>{brief.at}</time>
      </footer>
    {/if}
  {/if}
</section>
<style>
  .news{container-type:inline-size;padding:.7em;gap:.55em;overflow:auto!important;scrollbar-width:thin;overflow-wrap:anywhere;touch-action:pan-y;font-size:.88em}
  button{display:grid;align-content:center;gap:.5em;flex:0 0 auto;text-align:left;justify-content:stretch;line-height:1.3}
  .compact button,button:only-child{flex:1}
  .compact{padding:.25em}
  .compact .byline{justify-content:center;font-size:clamp(.8em,8cqw,1.3em)}
  .byline,a{display:flex;align-items:center;gap:.55em;font-weight:600;color:var(--secondary)}
  .byline i{display:flex;color:var(--highlight)}
  .news>*{flex-shrink:0}
  footer{display:flex;align-items:end;gap:.6em;margin-top:auto}
  footer:has(>time:only-child[style*="display:none"]){display:none}
  .byline span,time{margin-left:auto;font-size:.8em;font-weight:400}
  a{align-self:flex-start;text-decoration:none}
  a:hover{text-decoration:underline}
  strong{font-size:1.28em;letter-spacing:-.02em;line-height:1.15}
  small{color:var(--secondary)}
  .error{color:var(--warning)}
  .answer{line-height:1.48;user-select:text}
  .answer :global(p){color:inherit;margin:0 0 .6em}
  .answer :global(>:first-child){margin-top:0}
  .answer :global(>:last-child){margin-bottom:0}
  .answer :global(a){color:var(--highlight)}
  .answer :global(:is(h1,h2,h3,h4)){font-size:1.14em;margin:.6em 0 .28em}
  .answer :global(:is(ul,ol)){margin:.4em 0;padding-left:1.4em}
  .answer :global(:is(pre,blockquote)){background:#80808022;margin:.5em 0;padding:.6em;white-space:pre-wrap}
  .answer :global(:is(td,th)){padding:.25em .5em;border:1px solid var(--line)}
  .news :global(.spin){animation:spin 1.4s linear infinite}
  @keyframes spin{to{transform:rotate(360deg)}}
</style>
