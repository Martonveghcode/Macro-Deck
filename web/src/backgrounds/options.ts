export type Mode='solid'|'image'|'folder'|'rain'|'rings'|'embers'|'stars'|'ascii'|'heat'|'liquid'
export type PhotoSource={id:string,path?:string}
export type Pattern={colors:string[],speed:number,count:number,angle:number,original?:boolean}
export const heatNoiseDefaults={noise:25,echoNoise:8}
export type Scene={name:string,at:string,color:string,options:Wallpaper}
export type Wallpaper={
  scenes?:Scene[],rotation?:'manual'|'interval'|'daily',every?:number,fade?:number,zoom?:number,zoomSeconds?:number,
  mode:Mode,dim:number,tileOpacity:number,
  image?:PhotoSource,folder?:PhotoSource,fit:'cover'|'contain'|'fill',interval:number,shuffle:boolean,
  rain:Pattern,embers:Pattern,stars:Pattern,
  rings:{colors:string[],size:number,speed:number},
  ascii:{colors:string[],speed:number,shape:string,cellSize:number,density:number,characters:string,clickEffect:string,mouseInteraction:boolean},
  heat:{colors:string[],speed:number,echoSpeed?:number,source:string,spacing:number,spread:number,heat:number,pressOnly:boolean,noise:number,echoNoise:number,clickWave?:boolean},
  liquid:{colors:string[],autoSpeed:number,mouseForce:number,cursorSize:number,persistence:number,pressOnly:boolean,clickBurst?:boolean},
  snow:{enabled:boolean,foreground:number,color:string,variant:string,speed:number,wind:number,density:number,flakeSize:number,pixelSize:number,glow:number,accumulate:boolean,mouseInteraction:boolean}
}

export function wallpaperDefaults():Wallpaper {
  return {
    mode:'solid',dim:0,tileOpacity:80,fit:'cover',interval:60,shuffle:false,
    rain:{colors:['#0099ff'],speed:1,count:12,angle:0},
    rings:{colors:['#000000','#222222','#333333'],size:80,speed:0},
    embers:{colors:['#ffaa00','#ff0000'],speed:1,count:12,angle:-45},
    stars:{colors:['#ff8c11','#ff7700','#ff9009'],speed:1,count:12,angle:-45,original:true},
    ascii:{colors:['#1e3fd8','#f6f8ff','#a5d8ff','#38bdf8'],speed:1,shape:'horizon',cellSize:18,density:0.8,characters:' =+xX0S8#@',clickEffect:'wave',mouseInteraction:true},
    heat:{colors:['#4a3a9c','#8eb2ea','#6e8c3c','#d6f2ef','#f2d48c'],speed:1,source:'bottom',spacing:1,spread:1,heat:1,pressOnly:false,clickWave:true,...heatNoiseDefaults},
    liquid:{colors:['#5227ff','#ff9ffc','#b497cf'],autoSpeed:0.5,mouseForce:20,cursorSize:100,persistence:0.75,pressOnly:false,clickBurst:true},
    snow:{enabled:false,foreground:50,color:'#ffffff',variant:'snowflake',speed:1,wind:0.25,density:0.5,flakeSize:1,pixelSize:3,glow:0.8,accumulate:false,mouseInteraction:true}
  }
}
