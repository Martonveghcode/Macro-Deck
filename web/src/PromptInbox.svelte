<script lang="ts">
  import {AudioLines, Check, Copy, History} from '@lucide/svelte'
  import {feed,connection,statuses,time} from './prompts'
  const latest=$derived($feed.history[0])
  let error=$state(''),copied=$state('')
  let timer:ReturnType<typeof setTimeout>
  async function copy(value:string){
    try{
      await navigator.clipboard.writeText(value)
      copied=value
      clearTimeout(timer)
      timer=setTimeout(()=>copied='',1500)
    }catch{error='Select the text to copy it manually.'}
  }
</script>

<svelte:head><title>Prompt inbox · Macro Deck</title></svelte:head>
{#snippet copyButton(value:string,label:string)}
  {#if window.isSecureContext}
    <button aria-label={label} title={copied===value?'Copied':label} onclick={()=>copy(value)}>
      {#if copied===value}<Check/>{:else}<Copy/>{/if}
    </button>
  {/if}
{/snippet}
<div class="inbox">
  <div class="wrap">
    <header>
      <span class="identity"><AudioLines/>Macro Deck</span>
      <span class={['state',{live:!$feed.disconnected&&$feed.alexa==='ready',down:$feed.disconnected||$feed.alexa==='offline'}]}>
        {$feed.disconnected?'Reconnecting':connection[$feed.alexa]}
      </span>
    </header>
    <h1>Prompt inbox</h1>
    <section aria-label="Latest prompt" aria-live="polite">
      {#if latest}
        <div class="meta"><b class={{down:latest.status==='failed'}}>{statuses[latest.status]}</b> · {latest.source==='alexa'?'Alexa':'Local'} · {time(latest)}
          {@render copyButton(latest.text,'Copy latest prompt')}
        </div>
        <p dir="auto">{latest.text}</p>
      {:else}
        <div class="meta">Waiting for the first prompt</div>
        {#if $feed.alexa!=='disabled'}
        <p>“Alexa, ask macro inbox to send hello from the kitchen.”</p>
        <small>Or say “Alexa, open macro inbox” and wait for the question.</small>
        {:else}<p>Prompts sent from local apps will appear here.</p>{/if}
      {/if}
    </section>
    <div class="history"><History/>Recent prompts <span>{$feed.history.length} / 10</span></div>
    <ol>
      {#each $feed.history.slice(1) as item (item.id)}
        <li>
          <div class="meta">{time(item)} · {item.source==='alexa'?'Alexa':'Local'} · {statuses[item.status]}
            {@render copyButton(item.text,'Copy prompt')}
          </div>
          <p dir="auto">{item.text}</p>
        </li>
      {:else}
        <li class="empty">Earlier prompts will appear here.</li>
      {/each}
    </ol>
    <footer>
      {#if error}<div role="alert">{error}</div>{/if}
      <small>Text only · No actions run · History clears when Macro Deck exits</small>
    </footer>
  </div>
</div>

<style>
  .inbox{position:absolute;inset:0;overflow:auto;background:var(--bg);font:15px/1.45 'Segoe UI',sans-serif;scrollbar-width:thin}
  .wrap{min-height:100%;margin:auto;max-width:640px;padding:24px clamp(16px,5vw,36px) 0;display:flex;flex-direction:column}
  header,.identity,.state,.meta,.history{display:flex;align-items:center;gap:8px}
  header{justify-content:space-between;font-size:13px;font-weight:600}
  .identity :global(svg){color:#72e6c6;width:22px;height:22px}
  .state{color:var(--muted);gap:6px}
  .state:before{content:'';width:7px;height:7px;background:currentColor;border-radius:50%}
  .live,.meta b{color:#72e6c6}
  .down,.meta b.down,[role=alert]{color:#ff998b}
  h1{font-size:29px;letter-spacing:-.8px;margin:22px 0 0}
  button{height:30px;width:30px;flex-shrink:0;border-radius:7px;color:var(--muted);font-size:14px}
  button:hover{background:#ffffff10;color:var(--text)}
  section{margin:18px 0 24px;border:1px solid #264948;background:linear-gradient(115deg,#11272a,#141f29);padding:14px 19px 21px;border-radius:15px}
  .meta{font-size:13px;color:#a6bbc4;min-height:30px;gap:5px}
  .meta button,.history span{margin-left:auto}
  section p{font-size:clamp(20px,4.4vw,25px);line-height:1.35;font-weight:500;letter-spacing:-.3px;margin:5px 0;max-height:37vh;overflow:auto}
  p{white-space:pre-wrap;overflow-wrap:anywhere;color:var(--text);margin:2px 0}
  small,.empty{color:var(--muted);font-size:13px}
  section small{display:block;margin-top:12px}
  .history{font-weight:600;padding-bottom:12px;border-bottom:1px solid var(--line)}
  .history span{font-size:13px;font-weight:400;color:var(--muted)}
  ol{list-style:none;padding:0;margin:0 0 auto}
  li{padding:10px 0 15px;border-bottom:1px solid var(--line)}
  li.empty{padding:24px 0;border:none;text-align:center}
  footer{position:sticky;bottom:0;background:var(--bg);padding:15px 0 20px}
  footer small{display:block;font-size:12px;text-align:center}
</style>
