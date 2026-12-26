<script lang="ts">
  import {onMount} from 'svelte'
  import type {Wallpaper} from './options'
  import {scene,sceneWidth} from './render'
  import {paintTracks} from './tracks'
  let {mode,options}:{mode:'rain'|'rings'|'embers'|'stars',options:Wallpaper}=$props()
  let surface:HTMLDivElement,stage:HTMLDivElement
  let canvas=$state<HTMLCanvasElement>()
  const settings=$derived(options[mode])
  const rings=$derived(options.rings)
  let renderer:ReturnType<typeof paintTracks>|undefined
  let motion:Animation|undefined
  let active=$state(false)

  onMount(()=>{
    const resize=()=>{
      const view=scene(surface)
      stage.style.width=sceneWidth+'px'
      stage.style.height=Math.ceil(surface.clientHeight*view.scale+1)+'px'
      stage.style.transform='scale('+1/view.scale+')'
    }
    const observer=new ResizeObserver(resize)
    observer.observe(surface)
    resize()
    if(mode!=='rings'&&canvas)renderer=paintTracks(surface,canvas,mode,options[mode])
    const reduce=matchMedia('(prefers-reduced-motion: reduce)').matches
    let visible=false
    const update=()=>{active=visible&&!document.hidden&&!reduce}
    const intersection=new IntersectionObserver(entries=>{
      visible=entries[entries.length-1].isIntersecting
      update()
    })
    intersection.observe(surface)
    document.addEventListener('visibilitychange',update)
    motion=surface.getAnimations({subtree:true})[0]
    return ()=>{
      document.removeEventListener('visibilitychange',update)
      intersection.disconnect()
      observer.disconnect()
      renderer?.destroy()
    }
  })
  $effect(()=>{
    const rate=settings.speed
    const playing=active&&rate>0
    if(!motion)return
    if(playing){motion.updatePlaybackRate(rate);motion.play()}
    else motion.pause()
  })
  $effect(()=>{
    if(mode!=='rings'){
      const next=$state.snapshot(options[mode])
      renderer?.update(next)
    }
  })
</script>
<div class={['pattern',mode]} bind:this={surface}>
  {#if mode!=='rings'}<canvas class="tracks" bind:this={canvas}></canvas>{/if}
  <div class="stage" bind:this={stage}>
    {#if mode==='rings'}
      <div class="discs" style:--w={rings.size+'px'} style:--base={rings.colors[0]}
        style:--first={rings.colors[1]} style:--second={rings.colors[2]}></div>
    {:else if mode!=='stars'}
      <div class="screen"></div>
    {/if}
  </div>
</div>
<style>
  .pattern,.pattern div,.tracks{position:absolute;inset:0}
  .pattern{overflow:hidden;background:black;contain:strict}
  .stage{transform-origin:top left}
  .tracks{display:block;width:100%;height:100%}
  .screen{
    background-image:radial-gradient(circle at center,transparent 2px,hsl(0 0% 4%) 2px);
    background-size:8px 8px;
  }
  .embers .tracks{animation:flicker 5s ease-in-out infinite paused}
  @keyframes flicker{
    0%,28%,39%,41%,44%,64%,100%{filter:hue-rotate(0deg)}
    25%,42%,80%{filter:hue-rotate(-25deg)}
    32%,40%,58%{filter:hue-rotate(-20deg)}
  }
  .pattern .discs{
    left:calc(-1 * var(--w));
    background:radial-gradient(circle at right,var(--first) 10% 35%,var(--second) 30% 36%,transparent 30%),
      radial-gradient(circle at left,var(--first) 15% 35%,var(--second) 3% 45%,transparent 30%) var(--base);
    background-size:var(--w) var(--w);
    animation:slide 6s linear infinite paused;
  }
  @keyframes slide{to{transform:translateX(var(--w))}}
</style>
