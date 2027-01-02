import videoClip from './keepalive.mp4?no-inline'

// Ten seconds of 8-bit mono PCM silence. A fresh local URL for each play
// lets Silk finish and restart the clip even when internet access drops.
function silence(){
  const samples=80000
  const bytes=new Uint8Array(44+samples)
  const view=new DataView(bytes.buffer)
  const tag=(at:number,value:string)=>bytes.set(new TextEncoder().encode(value),at)
  tag(0,'RIFF')
  view.setUint32(4,36+samples,true)
  tag(8,'WAVEfmt ')
  view.setUint32(16,16,true)
  view.setUint16(20,1,true)
  view.setUint16(22,1,true)
  view.setUint32(24,8000,true)
  view.setUint32(28,8000,true)
  view.setUint16(32,1,true)
  view.setUint16(34,8,true)
  tag(36,'data')
  view.setUint32(40,samples,true)
  bytes.fill(128,44)
  return new Blob([bytes],{type:'audio/wav'})
}

export function keepSilkOpen() {
  const video = document.createElement('video')
  video.className = 'silk-keepalive-video'
  video.setAttribute('aria-hidden', 'true')
  video.width = 2
  video.height = 2
  video.autoplay = true
  video.defaultMuted = true
  video.muted = true
  video.loop = true
  video.playsInline = true
  video.src = videoClip
  document.body.append(video)

  const audio = document.createElement('audio')
  audio.hidden = true
  document.body.append(audio)
  const clip=silence()
  let audioURL=''

  function monitor(media:HTMLMediaElement){
    let last=-1,stalled=0,blocked=false
    function ensure(gesture=false,checkProgress=false){
      if(document.hidden || (blocked&&!gesture))return
      if(checkProgress){
        stalled=media.currentTime===last?stalled+1:0
        last=media.currentTime
      }
      const reset=media.error||media.ended||stalled>=2||!media.src
      if(!reset&&!media.paused)return
      if(reset){
        stalled=0
        last=-1
        if(media===audio){
          if(audioURL)URL.revokeObjectURL(audioURL)
          audioURL=URL.createObjectURL(clip)
          audio.src=audioURL
        }else media.load()
      }
      blocked=false
      void media.play().catch(error=>{
        if(error.name==='NotAllowedError')blocked=true
      })
    }
    media.addEventListener('ended',()=>ensure())
    return ensure
  }
  const checkVideo=monitor(video),checkAudio=monitor(audio)
  function resume(){
    checkVideo()
    checkAudio()
  }
  document.addEventListener('click',()=>{
    checkVideo(true)
    checkAudio(true)
  },true)
  document.addEventListener('visibilitychange',resume)
  window.addEventListener('pageshow',resume)
  window.addEventListener('focus',resume)
  window.addEventListener('online',resume)
  window.addEventListener('deck-playback',resume)
  // Playback can pause without an ended event when media focus changes.
  setInterval(()=>{
    checkVideo(false,true)
    checkAudio(false,true)
  },4000)
  resume()
}
