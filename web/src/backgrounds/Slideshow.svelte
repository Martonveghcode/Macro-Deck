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

  $effect(()=>{
    const source=id
    const interval=duration
    const random=shuffle
    const controller=new AbortController()
    const {signal}=controller
    let timer:ReturnType<typeof setTimeout>,url='',index=0
    current=''
    message=source?'Loading…':folder?'Choose a folder to start the slideshow.':'Choose an image to preview it.'
    if(!source)return
    async function next(){
      let count=1
      for(let attempt=0;attempt<count&&!signal.aborted;attempt++){
        let candidate=''
        try{
          const picture=await backgroundImage(source!,index,signal)
          count=picture.count
          if(!picture.blob)throw new Error()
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
          if(interval)timer=setTimeout(next,interval)
          return
        }catch{
          if(candidate)URL.revokeObjectURL(candidate)
          index++
        }
      }
      if(signal.aborted)return
      message='No readable pictures found. Check the selection.'
      timer=setTimeout(next,Math.max(5000,interval))
    }
    void next()
    return ()=>{
      clearTimeout(timer)
      controller.abort()
      if(url)URL.revokeObjectURL(url)
    }
  })
</script>

{#if current}
  {#key current}
    <img transition:fade={{duration:Math.min(options.fade??0,options.interval)*1000}} src={current} alt="" style:object-fit={options.fit}
      class={{zoom:!!options.zoom}} style:--zoom={1+(options.zoom||0)/100} style:animation-duration={(options.zoomSeconds||60)+'s'}/>
  {/key}
{/if}
{#if preview&&message}<span>{message}</span>{/if}

<style>
  @media(prefers-reduced-motion:no-preference){.zoom{animation:drift linear both}}
  @keyframes drift{from{transform:scale(1)}to{transform:scale(var(--zoom))}}
  img,span{position:absolute;inset:0;width:100%;height:100%}
  span{display:grid;place-items:center;background:var(--inset);padding:16px;font-size:13px;color:var(--secondary)}
</style>
