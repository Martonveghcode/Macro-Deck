<script lang="ts">
  let {label,value=$bindable(),min=0,max=100,step=1,unit=''}:{
    label:string,value:number,min?:number,max?:number,step?:number,unit?:string
  }=$props()
</script>
<label class="slider">
  <span>{label}</span>
  <input type="range" aria-label={label} {min} {max} {step} bind:value/>
  <output>{value}{unit}</output>
</label>
<style>
  :global(.studio) .slider{grid-template-columns:110px 1fr 54px;gap:12px}
  @media(max-width:440px){
    :global(.studio) .slider{grid-template-columns:90px 1fr 46px;gap:7px}
  }
</style>
