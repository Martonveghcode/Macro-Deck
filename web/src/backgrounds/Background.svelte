<script lang="ts">
  import type {Wallpaper} from './options'
  let {options,preview=false,color,duration=0}:{color?:string,duration?:number,options:Wallpaper,preview?:boolean}=$props()
  const needed=$derived(options.mode!=='solid'||options.snow.enabled||!!color)
</script>

{#if needed}
  {#await import('./Backdrop.svelte') then {default:Backdrop}}
    <Backdrop {options} {preview} {color} {duration}/>
  {:catch}
    {#if preview}<small>Restore the backgrounds folder beside MacroDeck.exe and reload.</small>{/if}
  {/await}
{/if}
