<script lang="ts">
  import type {Picture} from './api'
  let {picture,full=false,style}:{style?:string,picture:Picture,full?:boolean}=$props()
</script>
<div {style} class={['photo',{full}]} style:--factor={picture.size/100}>
  <img alt="" draggable="false" src={picture.data} style:transform={'translate('+picture.x+'%,'+picture.y+'%) scale('+picture.zoom/100+')'}/>
</div>
<style>
  .photo{display:block;width:var(--photo-size,1.3em);aspect-ratio:1;overflow:hidden;flex:none;pointer-events:none}
  .photo.full{width:calc(var(--button-icon) * var(--factor));max-width:90%;max-height:76%;min-height:0;flex-shrink:1;container-type:size}
  img{display:block;width:100%;height:100%;object-fit:contain;user-select:none}
</style>
