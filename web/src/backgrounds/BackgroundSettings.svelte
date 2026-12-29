<script lang="ts">
  import {Image,FolderOpen,RefreshCcw,Snowflake,Check,Layers} from '@lucide/svelte'
  import {clone} from '../model'
  import Backdrop from './Background.svelte'
  import Slider from './Slider.svelte'
  import {wallpaperDefaults,type Wallpaper,type Mode} from './options'

  let {w=$bindable(),base=$bindable(),picking,pickPhoto}:{
    w:Wallpaper,base:string,picking:boolean,pickPhoto:(kind:'image'|'folder')=>void
  }=$props()
  const names:Record<Mode,string>={
    solid:'Solid colour',image:'Image',folder:'Slideshow',rings:'Circles',rain:'Digital rain',
    embers:'Embers',stars:'Shooting stars',ascii:'ASCII gradient',heat:'Heatwave',liquid:'Liquid Ether'
  }
  const modes=Object.keys(names) as Mode[]
  const mode=$derived(w.mode)
  const pattern=$derived(mode==='rain'||mode==='embers'||mode==='stars'?w[mode]:undefined)
  const effect=$derived(mode!=='solid'&&mode!=='image'&&mode!=='folder'?w[mode]:undefined)
  const snow=$derived(w.snow)
  const animated=$derived(mode==='heat'||mode==='liquid'||mode==='ascii')
  function capture(){
    const {scenes,rotation,every,fade,zoom,zoomSeconds,...options}=w
    return {options:clone(options),color:base}
  }
  function add(){
    w.scenes??=[]
    const hour=Array.from({length:24},(_,i)=>String((i+7)%24).padStart(2,'0')+':00').find(at=>!w.scenes?.some(s=>s.at===at))!
    w.scenes.push({...capture(),at:hour,name:'Background '+(w.scenes.length+1)})
  }
  function load(i:number){
    const scene=w.scenes![i]
    delete w.image;delete w.folder
    Object.assign(w,clone(scene.options))
    base=scene.color
  }
  function reset(){
    const defaults=wallpaperDefaults()
    if(mode==='heat')delete w.heat.echoSpeed
    if(effect&&mode!=='solid')Object.assign(effect,defaults[mode])
  }
  function separateSpeed(separate:boolean){
    if(separate)w.heat.echoSpeed=w.heat.speed
    else delete w.heat.echoSpeed
  }
  function clearPhoto(){
    if(mode==='image'||mode==='folder')delete w[mode]
    w.mode='solid'
  }
</script>

<div class="choices" role="group" aria-label="Background style">
  {#each modes as id}
    <button aria-pressed={mode===id} onclick={()=>w.mode=id}>
      <span class={['swatch',id]} style:--solid={base} aria-hidden="true">
        {#if id==='image'}<Image/>{:else if id==='folder'}<FolderOpen/>{/if}
        {#if mode===id}<i><Check/></i>{/if}
      </span>
      {names[id]}
    </button>
  {/each}
</div>

<div class="sample" style:background={base} aria-label="Background preview" role="img">
  <Backdrop options={w} preview/>
  {#if snow.enabled}
    <span class="sample-tile" style:--opacity={w.tileOpacity+'%'}><Layers/></span>
  {/if}
</div>
{#if mode==='heat'}
  <section class="box heat-controls">
    <label class="switcher">Ripple on press<input type="checkbox" checked={w.heat.clickWave!==false} onchange={e=>w.heat.clickWave=e.currentTarget.checked}/></label>
    <Slider label={w.heat.echoSpeed==null?'Animation speed':'PC speed'} bind:value={w.heat.speed} min={-5} max={5} step={0.05} unit="×"/>
    {#if w.heat.echoSpeed!=null}
      <Slider label="Echo speed" bind:value={w.heat.echoSpeed} min={-5} max={5} step={0.05} unit="×"/>
    {/if}
    <small>1× is normal. Set 0× to pause or use a negative speed to reverse the waves.</small>
    <label class="switcher">Separate Echo speed<input type="checkbox" checked={w.heat.echoSpeed!=null} onchange={e=>separateSpeed(e.currentTarget.checked)}/></label>
    <Slider label="Echo noise" bind:value={w.heat.echoNoise} unit="%"/>
    <Slider label="PC noise" bind:value={w.heat.noise} unit="%"/>
    <small>The preview uses Echo settings. Set noise to 0% for smooth waves.</small>
  </section>
{/if}
{#if animated}
  <small class="tip">Deck actions are simulated while this tab is open.</small>
{/if}

<section class="box snow">
  <label class="switcher"><span><Snowflake/>Pixel Snow</span>
    <input type="checkbox" bind:checked={snow.enabled}/>
  </label>
  {#if snow.enabled}
    <div class="row">
      <div class="mode-group">
        <button aria-pressed={snow.foreground===0} onclick={()=>snow.foreground=0}>Behind</button>
        <button aria-pressed={snow.foreground>0&&snow.foreground<100} onclick={()=>snow.foreground=50}>Both</button>
        <button aria-pressed={snow.foreground===100} onclick={()=>snow.foreground=100}>In front</button>
      </div>
      <small>{snow.foreground}% in front · {100-snow.foreground}% behind</small>
    </div>
    <Slider label="In front" bind:value={snow.foreground} unit="%"/>
    <div class="field-row">
      <label>Snow colour<input type="color" bind:value={snow.color}/></label>
      <label>Shape<select bind:value={snow.variant}>
        <option value="snowflake">Snowflakes</option><option value="round">Round</option><option value="square">Square</option>
      </select></label>
    </div>
    <Slider label="Snow density" bind:value={snow.density} max={1} step={0.01}/>
    <Slider label="Fall speed" bind:value={snow.speed} min={-5} max={5} step={0.05} unit="×"/>
    <Slider label="Wind" bind:value={snow.wind} min={-2} max={2} step={0.05}/>
    <Slider label="Flake size" bind:value={snow.flakeSize} max={2} step={0.05}/>
    <Slider label="Pixel size" bind:value={snow.pixelSize} min={1} max={12} unit=" px"/>
    <Slider label="Glow" bind:value={snow.glow} max={3} step={0.05}/>
    <label class="switcher">Brush snow aside with the pointer<input type="checkbox" bind:checked={snow.mouseInteraction}/></label>
    <label class="switcher">Let snow pile up<input type="checkbox" bind:checked={snow.accumulate}/></label>
  {/if}
</section>

<section class="box controls">
  <div class="row">
    <h3>{names[mode]}</h3>
    {#if effect}<button class="plain" onclick={reset}><RefreshCcw/>Reset effect</button>{/if}
  </div>
  {#if mode==='solid'}
    <label>Background colour<input type="color" bind:value={base}/></label>
  {:else if mode==='image'||mode==='folder'}
    <div class="field-row">
      <button class="subtle" disabled={picking} onclick={()=>pickPhoto(mode==='folder'?'folder':'image')}>
        {#if mode==='folder'}<FolderOpen/>Choose folder{:else}<Image/>Choose image{/if}
      </button>
      <label>Image fit<select bind:value={w.fit}>
        <option value="cover">Fill and crop</option><option value="contain">Fit whole image</option><option value="fill">Stretch</option>
      </select></label>
      {#if w[mode]}<button class="plain" disabled={picking} onclick={clearPhoto}>Clear selection</button>{/if}
    </div>
    <small class="path">{picking?'Choose in Windows…':w[mode]?.path||'JPG, PNG, GIF, WebP, BMP or AVIF'}</small>
    {#if mode==='folder'}
      <label>Change every (seconds)
        <input type="number" min="1" max="86400" value={w.interval}
          onchange={e=>{w.interval=Math.max(1,Math.min(86400,Math.round(e.currentTarget.valueAsNumber)||60))}}/>
      </label>
      <label class="switcher">Shuffle pictures<input type="checkbox" bind:checked={w.shuffle}/></label>
    {/if}
  {:else if effect}
    <div class="field-row colours">
      {#each effect.colors as _,i}
        <label>{mode==='rings'?['Base','Fill','Rim'][i]:mode==='stars'?['Left trail','Right trail','Stars'][i]:mode==='embers'?['Trail','Spark'][i]:effect.colors.length===1?'Colour':'Colour '+(i+1)}
          <input type="color" value={effect.colors[i]} oninput={e=>{
            effect!.colors[i]=e.currentTarget.value
            if(mode==='stars')w.stars.original=false
          }}/>
        </label>
      {/each}
    </div>
    {#if mode==='stars'}
      <label class="switcher">Original multicolour trails<input type="checkbox" bind:checked={w.stars.original}/></label>
    {/if}
    {#if mode!=='heat'&&'speed' in effect}
      <Slider label="Speed" bind:value={effect.speed} max={5} step={0.05} unit="×"/>
    {/if}
    {#if pattern}
      <Slider label={mode==='stars'?'Star density':'Density'} bind:value={pattern.count} min={1} max={12}/>
      <Slider label="Angle" bind:value={pattern.angle} min={-180} max={180} unit="°"/>
    {:else if mode==='rings'}
      <Slider label="Circle size" bind:value={w.rings.size} min={16} max={240} unit=" px"/>
    {:else if mode==='ascii'}
      <div class="field-row">
        <label>Shape<select bind:value={w.ascii.shape}>
          <option value="horizon">Horizon</option><option value="pinch">Pinch</option>
          <option value="rise">Rise</option><option value="eclipse">Eclipse</option>
        </select></label>
        <label>On press<select bind:value={w.ascii.clickEffect}>
          <option value="wave">Wave</option><option value="burst">Burst</option><option value="none">None</option>
        </select></label>
        <label>Characters<input maxlength="64" bind:value={w.ascii.characters}/></label>
      </div>
      <Slider label="Cell size" bind:value={w.ascii.cellSize} min={6} max={64} unit=" px"/>
      <Slider label="Density" bind:value={w.ascii.density} max={1} step={0.01}/>
      <label class="switcher">Scramble on pointer movement<input type="checkbox" bind:checked={w.ascii.mouseInteraction}/></label>
    {:else if mode==='heat'}
      {#if w.heat.clickWave!==false}<label class="switcher">Animate only on press<input type="checkbox" bind:checked={w.heat.pressOnly}/></label>{/if}
      <label>Wave origin<select bind:value={w.heat.source}>
        {#each ['Bottom','Top','Left','Right','Center'] as source}<option value={source.toLowerCase()}>{source}</option>{/each}
      </select></label>
      <Slider label="Spacing" bind:value={w.heat.spacing} min={0.2} max={4} step={0.05}/>
      <Slider label="Spread" bind:value={w.heat.spread} min={0.1} max={6} step={0.05}/>
      <Slider label="Heat" bind:value={w.heat.heat} max={4} step={0.05}/>
    {:else if mode==='liquid'}
      <label class="switcher">Splash on press<input type="checkbox" checked={w.liquid.clickBurst!==false} onchange={e=>w.liquid.clickBurst=e.currentTarget.checked}/></label>
      {#if w.liquid.clickBurst!==false}<label class="switcher">Animate only on press<input type="checkbox" bind:checked={w.liquid.pressOnly}/></label>{/if}
      {#if !w.liquid.pressOnly||w.liquid.clickBurst===false}
        <Slider label="Auto speed" bind:value={w.liquid.autoSpeed} max={5} step={0.05} unit="×"/>
      {/if}
      <Slider label="Force" bind:value={w.liquid.mouseForce}/>
      <Slider label="Brush size" bind:value={w.liquid.cursorSize} min={4} max={600} unit=" px"/>
      <Slider label="Persistence" bind:value={w.liquid.persistence} max={1} step={0.01}/>
    {/if}
  {/if}
</section>
{#if mode!=='solid'||snow.enabled}
  <section class="box">
    {#if mode!=='solid'}<Slider label="Dim background" bind:value={w.dim} unit="%"/>{/if}
    <Slider label="Tile opacity" bind:value={w.tileOpacity} unit="%"/>
  </section>
{/if}

<section class="box">
  <h3>Transitions &amp; schedule</h3>
  <div class="field-row">
    <label>Background changes<select value={w.rotation||'manual'} onchange={e=>{w.rotation=e.currentTarget.value as Wallpaper['rotation'];w.every||=60;w.fade??=1}}>
      <option value="manual">Manual</option><option value="interval">Interval</option><option value="daily">Time of day</option>
    </select></label>
    {#if w.rotation==='interval'}<label>Every (s)<input type="number" min="1" max="86400" bind:value={w.every}/></label>{/if}
    <label>Fade (s)<input type="number" min="0" max="30" step="0.1" value={w.fade??0} onchange={e=>w.fade=+e.currentTarget.value}/></label>
    <label>Photo zoom (%)<input type="number" min="0" max="100" value={w.zoom??0} onchange={e=>w.zoom=+e.currentTarget.value}/></label>
    {#if w.zoom}<label>Zoom time (s)<input type="number" min="1" max="86400" value={w.zoomSeconds||60} onchange={e=>w.zoomSeconds=+e.currentTarget.value}/></label>{/if}
  </div>
  <small>Save a copy of the current background, then design the next one. Use Load to edit a copy and Update to replace it. Rotation plays outside this editor. Fade and zoom also apply to slideshows.</small>
  {#each w.scenes||[] as scene,i}
    <div class="field-row">
      <label>Name<input maxlength="24" bind:value={scene.name}/></label>
      {#if w.rotation==='daily'}<label>Start time<input type="time" bind:value={scene.at}/></label>{/if}
      <button class="plain" onclick={()=>load(i)}>Load</button>
      <button class="plain" onclick={()=>Object.assign(scene,capture())}>Update</button>
      <button class="plain danger" onclick={()=>w.scenes!.splice(i,1)}>Remove</button>
    </div>
  {/each}
  <button class="subtle" disabled={(w.scenes?.length||0)>=24} onclick={add}>Add current background</button>
</section>
<style>
  .choices{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:10px 8px}
  .choices button{flex-direction:column;gap:5px;border-radius:6px;min-width:0;font-size:12px;color:var(--secondary);padding:3px 3px 6px}
  .choices button[aria-pressed=true]{color:var(--highlight);background:var(--selection)}
  .swatch{display:grid;place-items:center;position:relative;width:100%;height:44px;background:var(--panel);border:1px solid var(--control-line);border-radius:5px;overflow:hidden}
  .swatch :global(svg){width:20px;height:20px}
  .choices button[aria-pressed=true] .swatch{outline:2px solid var(--highlight);outline-offset:-2px}
  i{position:absolute;right:4px;top:4px;background:var(--highlight);color:var(--inset);padding:2px;border-radius:50%;display:grid}
  i :global(svg){width:12px!important;height:12px!important;stroke-width:3}
  .solid{background:var(--solid)}
  .rings{background:radial-gradient(circle at center,#25272d 8px,#43454c 8px 11px,#06090d 11px) center/26px 26px}
  .rain,.embers{background:radial-gradient(circle,#0000 1.3px,#080b11 1.7px) 0 0/5px 5px,linear-gradient(115deg,#001328,#36aeff 36%,#052258 52%,#0099ff 75%,#001328)}
  .embers{background:radial-gradient(circle,#0000 1.3px,#0b0b0b 1.7px) 0 0/5px 5px,linear-gradient(140deg,#fea000,#881505 36%,#ffb900 55%,#7d2100 70%,#ef7600)}
  .stars{background:repeating-linear-gradient(135deg,#050402 0 8px,#ef8211 10px,#060605 12px 21px)}
  .ascii{background:radial-gradient(ellipse at 42% 140%,#02060f 44%,#b4e5ff 54%,#174bce 66%,#020921 85%)}
  .ascii:before{content:'× + x 0 # @';font:600 10px monospace;color:#f5fcff}
  .heat{background:repeating-radial-gradient(ellipse at 50% 140%,#483c99,#79a8dd 4px,#bfd785 7px,#ffe5a0 10px,#262448 15px)}
  .liquid{background:radial-gradient(ellipse at 80% 130%,#060115 30%,#7943ff 48%,#ff9ffc 55%,#4823b8 65%,#0a052a 85%)}
  .sample{isolation:isolate;position:relative;height:clamp(128px,21vh,210px);border:1px solid var(--control-line);border-radius:7px;overflow:hidden;display:grid;place-items:center;touch-action:manipulation}
  .sample-tile{background:color-mix(in srgb,var(--panel) var(--opacity),transparent);border:1px solid var(--line);border-radius:6px;padding:22px 30px;font-size:23px}
  .sample-tile :global(svg){display:block;color:var(--highlight)}
  .tip{margin-top:-6px}
  .snow,.heat-controls{padding-block:11px;gap:10px}
  .snow .switcher span{display:inline-flex;align-items:center;gap:9px;font-weight:600}
  .snow .switcher :global(svg){color:var(--highlight)}
  .controls{gap:12px}
  .controls .row button{min-height:26px;font-size:13px;padding:0 6px}
  @media(max-width:540px){
    .choices{grid-template-columns:repeat(3,minmax(0,1fr));gap:4px}
    .swatch{height:30px}
  }
</style>
