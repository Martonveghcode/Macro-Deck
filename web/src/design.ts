import type {Item,PanelStyle} from './model'

// A single list drives the part picker, regardless of the owning surface.
export const parts={
  button:{icon:'Icon',label:'Button label',feedback:'Feedback'},
  dashboard:{tabs:'Tab buttons',home:'Home button',settings:'Settings button',empty:'Empty slots'},
  house:{heading:'Headings',device:'Device cards',icon:'Icons',name:'Device names',detail:'Status text',controls:'Controls'},
  output:{label:'Title',time:'Time',headline:'Headline',summary:'Answer',source:'Source link',hint:'Empty message'},
  news:{icon:'News icon',label:'News label',time:'Model / time',refresh:'Refresh icon',headline:'Headline',summary:'Summary',source:'Source link',hint:'Tap hint'},
  stocks:{label:'Symbol',price:'Price',change:'Percentage',quote:'Quote box'},
  clock:{dial:'Analog face',time:'Digital time',date:'Date',minutes:'Minute digits'},
  spotify:{cover:'Album art',title:'Track title',artist:'Artist',previous:'Previous',play:'Play and pause',pause:'Pause override',next:'Next'},
  tasks:{title:'List title',task:'Task row',name:'Task title',date:'Due date'},
  clockr:{icon:'Action icon',label:'Button label'},
  prompt:{icon:'Voice icon',status:'Delivery status',text:'Latest prompt',time:'Time received'},
  calendar:{icon:'Calendar icon',title:'Period label',day:'Day heading',time:'Event time',name:'Event title',location:'Location',event:'Event box'},
  system:{label:'Metric labels',value:'Numbers',chart:'Charts',cell:'Metric boxes',cpu:'CPU',memory:'Memory',gpu:'GPU',vram:'VRAM',down:'Download',up:'Upload'},
  mic:{icon:'Microphone icon',label:'Mute status'},
  volume:{icon:'Speaker icon',value:'Volume number',slider:'Slider',down:'Decrease',up:'Increase'},
  battery:{icon:'Battery icon',name:'Device names',value:'Percentage',bar:'Charge bar',status:'Connection status'},
  usage:{icon:'Codex icon',title:'Title',tokens:'Thread tokens',label:'Limit names',value:'Percentage',bar:'Usage bars',reset:'Reset times',primary:'Short window',secondary:'Weekly window'}
} satisfies Record<Item['kind']|'button'|'dashboard'|'house',Record<string,string>>
export type DesignKind=keyof typeof parts
export function part(s:PanelStyle|undefined,key:string){
  const p=s?.parts?.[key]
  if(!p)return ''
  if(p.hidden)return 'display:none!important'
  return [p.offsetX||p.offsetY?'translate:'+(p.offsetX||0)/20+'em '+(p.offsetY||0)/20+'em':'',p.scale&&'zoom:'+p.scale/100,p.color&&'color:'+p.color+'!important',p.weight&&'font-weight:'+p.weight,
    p.background&&'background-color:'+p.background+'!important',p.radius!=null&&'border-radius:'+p.radius/20+'em',
    p.opacity!=null&&'opacity:'+p.opacity/100,p.padding!=null&&'padding:'+p.padding/20+'em'].filter(Boolean).join(';')
}
export function spacing(s?:PanelStyle){
  return [s?.gap!=null&&'gap:'+s.gap/20+'em',s?.padding!=null&&'padding:'+s.padding/20+'em',s?.align&&'justify-content:safe '+s.align+';--align:safe '+s.align].filter(Boolean).join(';')
}
export function dayChoice<T>(rows:T[],time:(t:T)=>string,now:Date){
  const local=String(now.getHours()).padStart(2,'0')+':'+String(now.getMinutes()).padStart(2,'0')
  const ordered=[...rows].sort((a,b)=>time(a).localeCompare(time(b)))
  return ordered.filter(r=>time(r)<=local).at(-1)??ordered.at(-1)
}
