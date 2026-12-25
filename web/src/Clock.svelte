<script lang="ts">
  import { onMount } from 'svelte'
  const date = new Intl.DateTimeFormat('en-GB', { weekday: 'long', month: 'long', day: 'numeric' })
  let {twelve=false,hideDial=false}=$props()
  const time = $derived(new Intl.DateTimeFormat(twelve?'en-US':'en-GB', { hour: '2-digit', minute: '2-digit', hour12:twelve }))
  let now = $state(new Date())
  onMount(() => {
    let timer: ReturnType<typeof setTimeout>
    const update = () => {
      clearTimeout(timer)
      now = new Date()
      timer = setTimeout(update, 60000 - Date.now() % 60000 + 4)
    }
    update()
    document.addEventListener('visibilitychange', update)
    return () => { clearTimeout(timer); document.removeEventListener('visibilitychange', update) }
  })
</script>

<section class="clock panel" aria-label="Local time">
  {#if !hideDial}<svg class="dial" viewBox="0 0 200 200" aria-hidden="true">
    {#each Array(60) as _, i}
      <line transform={'rotate(' + i * 6 + ' 100 100)'} x1="100" y1="6" x2="100"
        y2={i%5 ? 10 : 17} stroke={i%5 ? '#59636e' : '#d1d7e0'}
        stroke-width={i%5 ? 1.65 : 3.4} stroke-linecap="round" />
    {/each}
    <line transform={'rotate(' + (now.getHours()*30+now.getMinutes()/2) + ' 100 100)'}
      x1="100" y1="100" x2="100" y2="49" stroke="var(--text)" stroke-width="8" stroke-linecap="round"/>
    <line transform={'rotate(' + now.getMinutes()*6 + ' 100 100)'} x1="100" y1="111"
      x2="100" y2="29" stroke="var(--highlight)" stroke-width="5.5" stroke-linecap="round"/>
    <circle cx="100" cy="100" r="7" fill="var(--highlight)"/>
    <circle cx="100" cy="100" r="2.7" fill="var(--panel)"/>
  </svg>{/if}
  <time style:font-size={twelve?'2.85em':undefined}>{time.format(now)}</time>
  <div>{date.format(now)}</div>
</section>
