<script lang="ts">
  import { onMount } from 'svelte'
  import {part,spacing} from './design'
  import type {PanelStyle,ClockOptions} from './model'
  const date = new Intl.DateTimeFormat('en-GB', { weekday: 'long', month: 'long', day: 'numeric' })
  let {options,style:s}:{options:ClockOptions,style:PanelStyle}=$props()
  let now = $state(new Date())
  const face=$derived(options.clockStyle||'classic')
  const hours=$derived(options.twelveHour?(now.getHours()%12||12):now.getHours())
  const digits=(n:number)=>String(n).padStart(2,'0')
  const period=$derived(options.twelveHour?(now.getHours()>=12?'PM':'AM'):'')
  const label=$derived(digits(hours)+':'+digits(now.getMinutes())+(period?' '+period:''))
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

<section class={['clock','panel',face]} aria-label="Local time" style={spacing(s)}
  style:color={options.clockColor||undefined} style:--hand={options.clockAccent||'var(--highlight)'}>
  {#if !options.hideDial}<svg style={part(s,'dial')} class="dial"  viewBox="4 4 192 192" aria-hidden="true">
    {#each Array(face==='minimal'?12:60) as _, n}
      {const i=$derived(face==='minimal'?n*5:n)}
      <line transform={'rotate(' + i * 6 + ' 100 100)'} x1="100" y1="6" x2="100"
        y2={i%5 ? 10 : 17} stroke="currentColor" opacity={i%5 ? .44 : .95}
        stroke-width={i%5 ? 1.65 : 3.4} stroke-linecap="round" />
    {/each}
    <line transform={'rotate(' + (now.getHours()*30+now.getMinutes()/2) + ' 100 100)'}
      x1="100" y1="100" x2="100" y2="49" stroke="currentColor" stroke-width="8" stroke-linecap="round"/>
    <line transform={'rotate(' + now.getMinutes()*6 + ' 100 100)'} x1="100" y1="111"
      x2="100" y2="29" stroke="var(--hand)" stroke-width="5.5" stroke-linecap="round"/>
    <circle cx="100" cy="100" r="7" fill="var(--hand)"/>
    <circle cx="100" cy="100" r="2.7" fill="var(--panel)"/>
  </svg>{/if}
  {#if !options.hideTime}<time style={part(s,'time')} aria-label={label} datetime={digits(now.getHours())+':'+digits(now.getMinutes())}>
    <span>{digits(hours)}</span>{#if face!=='stacked'&&!s.parts?.minutes?.hidden}<span class="colon">:</span>{/if}<span style={part(s,'minutes')} class="minutes">{digits(now.getMinutes())}</span>
    {#if period}<small>{period}</small>{/if}
  </time>{/if}
  {#if !options.hideDate}<div style={part(s,'date')} class="date">{date.format(now)}</div>{/if}
</section>

<style>
  .clock{align-items:center;justify-content:center;gap:.38em}
  .dial{width:9.9em;height:9.9em;max-width:100%;min-height:0}
  time{display:flex;align-items:baseline;line-height:1.04;font-size:3.75em;font-weight:600;letter-spacing:-.05em;font-variant-numeric:tabular-nums}
  .date{font-size:.94em;line-height:1.2;opacity:.82;white-space:nowrap;letter-spacing:-.01em}
  small{font-size:.31em;letter-spacing:.02em;margin-left:.35em}
  .minimal time{font-weight:300;letter-spacing:-.03em}
  .minimal .date{font-size:.82em;letter-spacing:.04em}
  .duotone time,.stacked time{font-weight:750}
  .duotone .minutes,.stacked .minutes{color:var(--hand)}
  .duotone .colon{font-weight:300;opacity:.7}
  .stacked time{position:relative;flex-direction:column;align-items:center;line-height:.91}
  .stacked small{position:absolute;left:100%;top:.18em;font-size:.23em}
</style>
