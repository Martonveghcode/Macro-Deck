<script lang="ts">
  import {Play,Square,Pause,Trash2} from '@lucide/svelte'
  import {onDestroy} from 'svelte'
  import {api} from './api'
  import {part,spacing} from './design'
  import Glyph from './Glyph.svelte'
  import {timerActions} from './widgets'
  import type {Widget,Frame} from './model'

  let {w,frame,tab,disabled,test}:{w:Extract<Widget,{kind:'clockr'}>,frame:Frame,tab:number,disabled:boolean,test:boolean}=$props()
  const icons={start:Play,stop:Square,pause:Pause,delete:Trash2}
  const colors={start:'#75e4b7',stop:'#ff8888',pause:'#ffd17a',delete:'#ff8399'}
  const Icon=$derived(icons[w.timerAction])
  const label=$derived(w.title?.trim()||timerActions[w.timerAction])
  let busy=$state(false),feedback=$state(''),failed=$state(false),confirm=$state('0')
  let timer:ReturnType<typeof setTimeout>
  onDestroy(()=>clearTimeout(timer))
  async function press(){
    if(disabled||busy)return
    clearTimeout(timer)
    busy=true
    failed=false
    const token=confirm
    confirm='0'
    feedback='…'
    try{
      if(test)feedback='Dry run'
      else{
        const result=await api<{message:string,confirm?:string}>(['clockr',tab,w.id,w.timerAction,token].join('/'),'POST')
        feedback=result.message
        confirm=result.confirm||'0'
      }
    }catch(error){
      failed=true
      feedback=error instanceof Error?error.message:'ClockR offline'
    }finally{
      busy=false
      timer=setTimeout(()=>{feedback='';confirm='0'},failed||confirm!=='0'?4000:1100)
    }
  }
</script>

<button class={['panel clockr',{compact:w.transparent||frame.height<70,responding:!!feedback}]} style={spacing(w)} style:--tone={colors[w.timerAction]}
  aria-label={'ClockR '+timerActions[w.timerAction]} title={feedback||label} disabled={disabled||busy} onclick={press}>
  {#if feedback}
    <strong aria-live="polite" class={{warn:failed||confirm!=='0'}}>{feedback}</strong>
  {/if}
  <i style={part(w,'icon')}><Glyph value={w.parts?.icon}><Icon fill={w.timerAction==='delete'?'none':'currentColor'}/></Glyph></i>
  <span style={part(w,'label')}>{label}</span>
</button>

<style>
  .clockr{position:relative;align-items:center;justify-content:center;gap:.32em;padding:.2em;color:var(--text);cursor:pointer}
  .compact{flex-direction:row}
  i{display:flex;color:var(--tone)}
  i :global(svg){width:1.26em;height:1.26em}
  span{font-size:.84em;font-weight:600;max-width:100%;overflow:hidden;white-space:nowrap;text-overflow:ellipsis}
  .responding :is(i,span){visibility:hidden}
  strong{position:absolute;inset:0;display:grid;place-items:center;font-size:.72em;line-height:1.1;color:#75e4b7;overflow-wrap:anywhere;white-space:normal}
  :global(.bare) .clockr.responding{overflow:visible}
  :global(.bare) .clockr strong{inset:auto;width:max-content;max-width:10em;background:var(--inset);padding:.12em .3em;border-radius:.25em;pointer-events:none}
  .warn{color:var(--danger)}
  .clockr:active{filter:brightness(1.3)}
</style>
