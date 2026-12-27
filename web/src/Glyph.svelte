<script lang="ts">
  import type {Snippet} from 'svelte'
  import type {Part} from './model'
  let {value,children}:{value?:Part,children:Snippet}=$props()
</script>
{#if value?.glyph}
  <svg aria-hidden="true" viewBox="0 0 24 24" fill="currentColor" stroke="none"><path d={value.glyph}/></svg>
{:else}
  {@render children()}
{/if}
