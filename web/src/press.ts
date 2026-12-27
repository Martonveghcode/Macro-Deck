export const effects=['press','pop','bounce','tilt','none']
const motions:Record<string,string[]>={
  press:['scale(1)','scale(.90)','scale(1)'],
  pop:['scale(1)','scale(.93)','scale(1.09)','scale(1)'],
  bounce:['translateY(0)','translateY(3%)','translateY(-8%)','translateY(1%)','translateY(0)'],
  tilt:['rotate(0)','rotate(-7deg)','rotate(5deg)','rotate(0)']
}
const active=new WeakMap<HTMLElement,Animation>()
export function animatePress(node:HTMLElement,effect='press'){
  active.get(node)?.cancel()
  if(!motions[effect]||!node.animate||matchMedia('(prefers-reduced-motion: reduce)').matches)return
  const motion=node.animate({transform:motions[effect]},{duration:effect==='press'?160:320,easing:'ease-out'})
  active.set(node,motion)
}
