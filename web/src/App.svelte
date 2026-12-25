<script lang="ts">
  import { onMount } from 'svelte'
  import { LayoutGrid, Maximize, Minimize, Ruler, X, Plus, Check, CircleAlert, FlaskConical,
    Mail, FileText, Sheet, Presentation, GraduationCap, Brain, CodeXml, Orbit, SquarePlay,
    ChessKnight, Keyboard, ChartNoAxesCombined, Folder, Globe, AppWindow, Type, AudioLines,
    Pause, Play, SkipBack, SkipForward, LockKeyhole, Layers } from '@lucide/svelte'
  import Clock from './Clock.svelte'
  import { connect, execute, type Snapshot, type Result } from './api'

  const icons: Record<string, typeof Mail> = { mail: Mail, 'file-text': FileText, sheet: Sheet,
    presentation: Presentation, 'graduation-cap': GraduationCap, brain: Brain, 'code-xml': CodeXml,
    orbit: Orbit, play: SquarePlay, 'chess-knight': ChessKnight, keyboard: Keyboard,
    chart: ChartNoAxesCombined, folder: Folder, globe: Globe, app: AppWindow, text: Type }
  let deck = $state<Snapshot>()
  let online = $state(false)
  let locked = $state(false)
  let full = $state(false)
  let ruler = $state(false)
  let preview = $state(false)
  let pixels = $state(Number(localStorage.getItem('deck.ruler')) || 200)
  let width = $state(window.innerWidth)
  let height = $state(window.innerHeight)
  const ratio = 67 / 40
  const screenMM = 8.7 * 25.4 * 67 / Math.hypot(67, 40)
  const target = $derived(pixels * screenMM / 50)
  const fit = $derived(Math.min(width, height * ratio))
  const size = $derived(preview ? Math.min(fit, target) : fit)
  const player = $derived(deck?.media)
  const playing = $derived(player?.playback === 'playing')
  let feedback = $state<Record<string, Result>>({})
  const timers = new Map<string, ReturnType<typeof setTimeout>>()
  const message: Record<string,string> = { simulated: 'Dry run ✓', success: 'Done', failed: 'Failed',
    timeout: 'Timed out', cancelled: 'Cancelled', running: 'Cancel' }
  const mediaResult = $derived(Object.values(feedback).find(f => f.id.startsWith('media:')))
  const failed = (f: Result) => f.status === 'timeout' || f.status === 'failed'
  function show(f: Result) {
    clearTimeout(timers.get(f.id))
    feedback[f.id] = f
    if (f.status !== 'running') timers.set(f.id, setTimeout(() => { delete feedback[f.id] }, 1500))
  }
  async function run(id: string) {
    if (!online) return
    const f = feedback[id]
    try { await execute(id, f?.status === 'running' ? f.run : undefined) }
    catch (e) { show({id, run: 0, status: 'failed', message: e instanceof Error ? e.message : 'Failed'}) }
  }
  async function fullscreen() {
    try { if (document.fullscreenElement) await document.exitFullscreen()
      else await document.documentElement.requestFullscreen() }
    catch { /* fullscreen can be restricted by a kiosk */ }
  }
  onMount(() => {
    const resize = () => {
      width = window.visualViewport?.width ?? window.innerWidth
      height = window.visualViewport?.height ?? window.innerHeight
      full = !!document.fullscreenElement
    }
    resize()
    window.addEventListener('resize',resize)
    window.visualViewport?.addEventListener('resize',resize)
    document.addEventListener('fullscreenchange',resize)
    const close = connect(event => {
      if (event.kind === 'snapshot') {
        deck = event.data
        online = true
        feedback = {}
        for (const f of Object.values(deck.results)) if (f.status === 'running') show(f)
      } else if (event.kind === 'media' && deck) deck.media = event.data
      else if (event.kind === 'result') show(event.data)
    }, auth => { online = false; locked = auth })
    return () => {
      close()
      timers.forEach(t => clearTimeout(t))
      window.removeEventListener('resize',resize)
      window.visualViewport?.removeEventListener('resize',resize)
      document.removeEventListener('fullscreenchange',resize)
    }
  })
</script>

<svelte:window onkeydown={e => { if(e.key==='Escape') ruler=false }}/>
{#if locked || !deck}
  <section class="pair">
    {#if locked}<LockKeyhole/>{:else}<LayoutGrid/>{/if}
    <h1>Macro Deck</h1>
    <p>{locked ? 'Open the private link from the Macro Deck console on this PC.' : 'Connecting to the local deck…'}</p>
  </section>
{:else}
  <main class={{preview}} style:width={size+'px'} style:height={size/ratio+'px'} style:font-size={size/67+'px'}>
    <header>
      <LayoutGrid class="brand"/><h1>Macro Deck</h1>
      <span class="profile"><Layers/>{deck.profile}</span>
      <div class="tools">
        <span class={['connection',{offline: !online}]}>{online ? 'Connected' : 'Reconnecting'}</span>
        {#if !deck.live}<span class="mode"><FlaskConical/>Dry run</span>{/if}
        <button title="Calibrate display" aria-label="Calibrate display" aria-pressed={preview} onclick={() => ruler=!ruler}><Ruler/></button>
        {#if document.fullscreenEnabled}
          <button title="Toggle fullscreen" aria-label="Toggle fullscreen" onclick={fullscreen}>{#if full}<Minimize/>{:else}<Maximize/>{/if}</button>
        {/if}
      </div>
    </header>
    <div class="board">
      <section class="grid" aria-label="Macro slots">
        {#each deck.slots as button}
          {#if button}
            {const Icon = $derived(icons[button.icon] || AppWindow)}
            {const f = $derived(feedback[button.id])}
            <button class={['pad',{bad: f && failed(f), feedback: !!f}]} style:--accent={button.color}
              data-id={button.id} disabled={!online} onclick={() => run(button.id)} aria-label={button.label}>
              {#if f && failed(f)}<CircleAlert/>
              {:else if f && f.status !== 'running'}<Check/>
              {:else if f}<X/>
              {:else}<Icon/>{/if}
              <span aria-live="polite">{f ? f.message || message[f.status] : button.label}</span>
            </button>
          {:else}
            <div class="empty" aria-hidden="true"><Plus/></div>
          {/if}
        {/each}
      </section>
      <aside>
        <Clock/>
        <section class="media panel" aria-label="Spotify">
          <div class="source"><AudioLines/>Spotify</div>
          <div class="song" aria-live="polite">
            <strong>{mediaResult ? mediaResult.message || message[mediaResult.status] : player?.available ? player.title || 'No track playing' : 'No active session'}</strong>
            <span>{player?.available ? player.artist || player.playback : 'Open Spotify on this PC'}</span>
          </div>
          <div class="transport">
            <button disabled={!online||!player?.available} aria-label="Previous track" onclick={()=>run('media:previous')}><SkipBack/></button>
            <button class="primary" disabled={!online||!player?.available} aria-label={playing ? 'Pause' : 'Play'} onclick={()=>run('media:toggle')}>{#if playing}<Pause/>{:else}<Play/>{/if}</button>
            <button disabled={!online||!player?.available} aria-label="Next track" onclick={()=>run('media:next')}><SkipForward/></button>
          </div>
        </section>
      </aside>
    </div>
  </main>
  {#if preview && target>fit}<div class="warning">Scaled to fit · enlarge the window for physical size</div>{/if}
  {#if ruler}
    <div class="shade">
      <div class="settings" role="dialog" aria-modal="true" aria-label="Display preview">
        <button class="close" aria-label="Close preview settings" onclick={()=>ruler=false}><X/></button>
        <h2>8.7″ display preview</h2>
        <p>Use a ruler to match the line to 50 mm. Recalibrate after changing monitor or zoom.</p>
        <div class="measure" style:width={pixels+'px'}>50 mm</div>
        <input aria-label="Ruler width" type="range" min="90" max="550" step="0.5" bind:value={pixels}/>
        <p>{Math.round(target)} × {Math.round(target/ratio)} CSS pixels {target>fit ? ' · Too large for this window' : ''}</p>
        <div class="choices">
          <button onclick={()=>{preview=false;ruler=false}}>Fit window</button>
          <button onclick={()=>{localStorage.setItem('deck.ruler',String(pixels));preview=true;ruler=false}}>Apply preview</button>
        </div>
      </div>
    </div>
  {/if}
{/if}
