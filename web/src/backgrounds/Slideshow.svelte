<script lang="ts">
  import {fade} from 'svelte/transition'
  import {backgroundImage} from '../api'
  import type {Wallpaper} from './options'
  let {options,preview=false}:{options:Wallpaper,preview?:boolean}=$props()
  const folder=$derived(options.mode==='folder')
  const id=$derived((folder?options.folder:options.image)?.id)
  const duration=$derived(folder?options.interval*1000:0)
  const shuffle=$derived(folder&&options.shuffle)
  let current=$state(''),message=$state('')
  let host:HTMLDivElement

  $effect(()=>{
    const source=id
    const interval=duration
    const random=shuffle
    let request:AbortController|undefined
    let visible=false, due=0, failures=0, url='', index=0
    let timer:ReturnType<typeof setTimeout>
    current=''
    message=source?'Loading…':folder?'Choose a folder to start the slideshow.':'Choose an image to preview it.'
    if(!source)return

    function schedule(){
      clearTimeout(timer)
      if(!visible||document.hidden){
        request?.abort()
        request=undefined
      }else if(!request&&(!url||interval)){
        timer=setTimeout(next,Math.max(0,due-Date.now()))
      }
    }
    async function next(){
      if(document.hidden||!visible)return
      const {signal}=request=new AbortController()
      // Cap bursts when a whole folder is unreadable. Keep the last good
      // picture while paused, and resume at most one slide on return.
      let count=1
      for(let attempt=0;attempt<Math.min(3,count)&&!signal.aborted;attempt++){
        let candidate=''
        try{
          const picture=await backgroundImage(source!,index,signal)
          if(signal.aborted)return
          count=picture.count
          if(!picture.blob||!count)throw new Error()
          candidate=URL.createObjectURL(picture.blob)
          const img=new Image()
          img.src=candidate
          await img.decode()
          if(signal.aborted){URL.revokeObjectURL(candidate);return}
          if(url)URL.revokeObjectURL(url)
          current=url=candidate
          message=''
          const step=random&&count>1?1+Math.floor(Math.random()*(count-1)):1
          index=(index+step)%count
          due=Date.now()+(count===1?Math.max(30000,interval):interval)
          failures=0
          request=undefined
          schedule()
          return
        }catch{
          if(candidate)URL.revokeObjectURL(candidate)
          if(signal.aborted)return
          index++
        }
      }
      if(signal.aborted)return
      message='No readable pictures found. Check the selection.'
      due=Date.now()+Math.max(interval,Math.min(60000,5000*2**failures++))
      request=undefined
      schedule()
    }
    const observer=new IntersectionObserver(entries=>{
      visible=entries[entries.length-1].isIntersecting
      schedule()
    })
    observer.observe(host)
    document.addEventListener('visibilitychange',schedule)
    return ()=>{
      document.removeEventListener('visibilitychange',schedule)
      observer.disconnect()
      clearTimeout(timer)
      request?.abort()
      if(url)URL.revokeObjectURL(url)
    }
  })
</script>

<div bind:this={host}>
{#if current}
  {#key current}
    <img transition:fade={{duration:Math.min(options.fade??0,options.interval)*1000}} src={current} alt="" style:object-fit={options.fit}
      class={{zoom:!!options.zoom}} style:--zoom={1+(options.zoom||0)/100} style:animation-duration={(options.zoomSeconds||60)+'s'}/>
  {/key}
{/if}
{#if preview&&message}<span>{message}</span>{/if}

</div>
<style>
  @media(prefers-reduced-motion:no-preference){.zoom{animation:drift linear both}}
  @keyframes drift{from{transform:scale(1)}to{transform:scale(var(--zoom))}}
  div,img,span{position:absolute;inset:0;width:100%;height:100%}
  span{display:grid;place-items:center;background:var(--inset);padding:16px;font-size:13px;color:var(--secondary)}
</style>
