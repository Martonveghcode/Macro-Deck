<script lang="ts">
  import {onMount} from 'svelte'
  type Renderer={update:(settings:object)=>void,destroy:()=>void}
  type Module={mount:(host:HTMLElement,canvas:HTMLCanvasElement,settings:object,onError:()=>void)=>Renderer|undefined}
  const effects=import.meta.glob<Module>('./*.js')
  let {kind,options,preview=false}:{kind:'ascii'|'heat'|'liquid'|'snow',options:object,preview?:boolean}=$props()
  let container:HTMLDivElement,canvas:HTMLCanvasElement
  let renderer:Renderer|undefined
  let failed=$state(false)

  onMount(()=>{
    let closed=false
    const fail=()=>{failed=true}
    async function start(){
      try{
        const mod=await effects['./'+kind+'.js']()
        if(closed)return
        failed=false
        renderer=mod.mount(container,canvas,options,fail)
        if(!renderer)fail()
      }catch{fail()}
    }
    function lost(event:Event){
      event.preventDefault()
      renderer?.destroy()
      renderer=undefined
    }
    // Avoid loading and compiling a shader for a preview below the fold.
    const observer=new IntersectionObserver(entries=>{
      if(entries.some(entry=>entry.isIntersecting)){
        observer.disconnect()
        void start()
      }
    })
    canvas.addEventListener('webglcontextlost',lost)
    canvas.addEventListener('webglcontextrestored',start)
    observer.observe(container)
    return ()=>{
      closed=true
      observer.disconnect()
      canvas.removeEventListener('webglcontextlost',lost)
      canvas.removeEventListener('webglcontextrestored',start)
      if(renderer){
        renderer.destroy()
        canvas.getContext('webgl2')?.getExtension('WEBGL_lose_context')?.loseContext()
      }
    }
  })
  $effect(()=>{
    const next=$state.snapshot(options)
    renderer?.update(next)
  })
</script>
<div bind:this={container} data-effect={kind}>
  <canvas bind:this={canvas}></canvas>
  {#if preview&&failed}<span>This effect needs WebGL 2 and hardware acceleration.</span>{/if}
</div>
<style>
  div,canvas{position:absolute;inset:0;display:block;width:100%;height:100%}
  span{position:absolute;inset:0;display:grid;place-items:center;padding:1em;font-size:13px;background:var(--inset)}
</style>
