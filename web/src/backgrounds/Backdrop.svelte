<script lang="ts">
  import {fade} from 'svelte/transition'
  import Effect from './Effect.svelte'
  import Pattern from './Pattern.svelte'
  import Slideshow from './Slideshow.svelte'
  import type {Wallpaper} from './options'
  let {options,preview=false,color,duration=0}:{color?:string,duration?:number,options:Wallpaper,preview?:boolean}=$props()
  const mode=$derived(options.mode)
  const snow=$derived(options.snow)
  const share=$derived(snow.foreground/100)
</script>
<div transition:fade|global={{duration}} style:background={color} class="backdrop" aria-hidden="true">
  {#key mode}
    {#if options.dim===100}
      <!-- Fully covered by the shade. Keep the snow layers independent. -->
    {:else if mode==='image'||mode==='folder'}
      <Slideshow {options} {preview}/>
    {:else if mode==='heat'}
      <Effect kind="heat" options={{...options.heat,echoPreview:preview}} {preview}/>
    {:else if mode==='ascii'||mode==='liquid'}
      <Effect kind={mode} options={options[mode]} {preview}/>
    {:else if mode!=='solid'}
      <Pattern {mode} {options}/>
    {/if}
  {/key}
  {#if mode!=='solid'&&options.dim}<div class="shade" style:opacity={options.dim/100}></div>{/if}
  {#if snow.enabled&&share<1}
    <Effect kind="snow" options={{...snow,share,front:false}} {preview}/>
  {/if}
</div>
{#if snow.enabled&&share>0}
  <div transition:fade|global={{duration}} class="snow-front" aria-hidden="true">
    <Effect kind="snow" options={{...snow,share,front:true}} {preview}/>
  </div>
{/if}
<style>
  .backdrop,.snow-front,.shade{position:absolute;inset:0;pointer-events:none;overflow:hidden}
  .backdrop{z-index:-1}
  .shade{background:black}
  .snow-front{z-index:10}
</style>
