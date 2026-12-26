<script lang="ts">
  import { LayoutGrid } from '@lucide/svelte'
  import { api } from './api'
  let code=$state(''), error=$state(''), busy=$state(false)
  async function submit(event:SubmitEvent){
    event.preventDefault()
    if(busy || code.length!==8)return
    busy=true
    error=''
    try {
      await api('login','POST',{code})
      location.reload()
    } catch(e) {
      error=e instanceof TypeError?'Check the connection to your PC.':(e as Error).message
      code=''
      busy=false
    }
  }
</script>
<div class="screen">
  <form class="pair" onsubmit={submit}>
    <div class="identity"><LayoutGrid/>Macro Deck</div>
    <h1>Connect this display</h1>
    <p>On your PC, open <strong>Settings → General</strong> and get a code under <strong>Echo Show</strong>.</p>
    <div class="entry">
      <input aria-label="Pairing code" placeholder="8-digit code" inputmode="numeric" autocomplete="one-time-code"
        maxlength="8" value={code} oninput={e=>code=e.currentTarget.value=e.currentTarget.value.replace(/[^0-9]/g,'')} />
      <button disabled={busy||code.length!==8}>{busy?'Connecting…':'Connect'}</button>
    </div>
    {#if error}<p role="alert">{error}</p>{:else}<small>Stay signed in for 90 days on this browser.</small>{/if}
  </form>
</div>
<style>
  .screen{position:fixed;inset:0;display:grid;overflow:auto;place-items:center;background:var(--bg)}
  .pair{margin:12px;padding:clamp(16px,5vh,32px);max-width:460px;text-align:left;border-radius:16px}
  .identity,.entry{display:flex;align-items:center;gap:12px}
  .identity{color:var(--highlight);font-weight:600;margin-bottom:16px}
  .identity :global(svg){margin:0;width:24px;height:24px}
  h1{font-size:clamp(22px,5vw,29px);letter-spacing:-.03em}
  strong{color:var(--secondary);font-weight:500}
  .entry{margin:20px 0 12px}
  input,button{height:56px;border-radius:9px}
  input{min-width:0;background:var(--inset);color:var(--text);border:1px solid var(--control-line);text-align:center;font:600 23px monospace;letter-spacing:.1em}
  input::placeholder{letter-spacing:normal;font:400 18px "Segoe UI",sans-serif}
  input:focus{outline:2px solid var(--highlight)}
  button{padding:0 20px;font-weight:600;background:var(--highlight);color:var(--inset)}
  button:disabled{opacity:.55}
  small{color:var(--muted)}
  [role=alert]{color:#ff9995}
  @media(max-height:320px){.identity,h1,small{display:none}.entry{margin:8px 0}.pair p{margin:0}}
</style>
